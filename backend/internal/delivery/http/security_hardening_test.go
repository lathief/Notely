package http_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	httpd "notely/internal/delivery/http"

	"github.com/fasthttp/websocket"
)

func TestSplitReadWriteRateLimits(t *testing.T) {
	app, note := newAppOpts(t, httpd.Options{
		APIReadLimitPerMinute:  5,
		APIWriteLimitPerMinute: 2,
	})

	// 2 write request diizinkan, ke-3 harus 429 tanpa memblokir read (GET).
	for i := 1; i <= 2; i++ {
		if got := do(t, app, "PATCH", "/api/v1/notes/"+note.EditSlug+"/settings", `{}`).StatusCode; got != 200 {
			t.Fatalf("write %d: status %d, want 200", i, got)
		}
	}
	if got := do(t, app, "PATCH", "/api/v1/notes/"+note.EditSlug+"/settings", `{}`).StatusCode; got != 429 {
		t.Fatalf("write ke-3: status %d, want 429", got)
	}
	if got := do(t, app, "GET", "/api/v1/notes/"+note.EditSlug, "").StatusCode; got != 200 {
		t.Fatalf("read tidak boleh ikut terblokir oleh bucket write: status %d", got)
	}
}

func TestVerifyExponentialLockoutPerSlug(t *testing.T) {
	app, note := newAppOpts(t, httpd.Options{
		APILimitPerMinute:      100,
		VerifyLockoutThreshold: 3,
		VerifyLockoutBase:      50 * time.Millisecond,
	})
	if got := do(t, app, "PATCH", "/api/v1/notes/"+note.EditSlug+"/settings", `{"password":"kuncirahasia"}`).StatusCode; got != 200 {
		t.Fatalf("set password gagal: %d", got)
	}

	for i := 1; i <= 3; i++ {
		if got := do(t, app, "POST", "/api/v1/notes/"+note.ViewSlug+"/verify", `{"password":"salah"}`).StatusCode; got != 401 {
			t.Fatalf("gagal ke-%d: status %d, want 401", i, got)
		}
	}

	// Percobaan ke-4 saat lockout aktif harus ditolak 429 dengan Retry-After meski batas IP 10/menit belum habis.
	resp := do(t, app, "POST", "/api/v1/notes/"+note.ViewSlug+"/verify", `{"password":"kuncirahasia"}`)
	if resp.StatusCode != 429 || resp.Header.Get("Retry-After") == "" {
		t.Fatalf("saat lockout harus 429 + Retry-After: status=%d retry=%q", resp.StatusCode, resp.Header.Get("Retry-After"))
	}

	// Setelah durasi lockout lewat, password benar harus diterima dan me-reset lockout.
	time.Sleep(70 * time.Millisecond)
	if got := do(t, app, "POST", "/api/v1/notes/"+note.ViewSlug+"/verify", `{"password":"kuncirahasia"}`).StatusCode; got != 200 {
		t.Fatalf("setelah lockout lewat harus 200, got %d", got)
	}
}

func TestWebSocketSubprotocolAuthAndPasswordChangeRevocation(t *testing.T) {
	app, note := newApp(t)
	if got := do(t, app, "PATCH", "/api/v1/notes/"+note.EditSlug+"/settings", `{"password":"passwordlama"}`).StatusCode; got != 200 {
		t.Fatalf("set password gagal: %d", got)
	}

	resp := do(t, app, "POST", "/api/v1/notes/"+note.EditSlug+"/verify", `{"password":"passwordlama"}`)
	var verified struct {
		WSToken string `json:"ws_token"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&verified) != nil || verified.WSToken == "" {
		t.Fatalf("verify gagal: status=%d token=%q", resp.StatusCode, verified.WSToken)
	}

	addr := startServer(t, app)
	dialer := websocket.Dialer{Subprotocols: []string{"notely", "notely-token." + verified.WSToken}}
	conn, _, err := dialer.Dial("ws://"+addr+"/ws/notes/"+note.EditSlug, http.Header{"Origin": {"http://" + addr}})
	if err != nil {
		t.Fatalf("dial dengan Sec-WebSocket-Protocol gagal: %v", err)
	}
	defer func() { _ = conn.Close() }()

	if _, _, err := conn.ReadMessage(); err != nil { // INIT_STATE
		t.Fatalf("gagal membaca INIT_STATE: %v", err)
	}

	// Ganti password: sesi WS aktif harus diputus dan token lama tidak bisa dipakai reconnect.
	if got := do(t, app, "PATCH", "/api/v1/notes/"+note.EditSlug+"/settings", `{"password":"passwordbaru"}`).StatusCode; got != 200 {
		t.Fatalf("ganti password gagal: %d", got)
	}

	_ = conn.SetReadDeadline(time.Now().Add(time.Second))
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}

	// Reconnect dengan token lama harus ditutup server (1008).
	staleConn, _, err := dialer.Dial("ws://"+addr+"/ws/notes/"+note.EditSlug, http.Header{"Origin": {"http://" + addr}})
	if err != nil {
		t.Fatalf("dial ulang gagal di handshake: %v", err)
	}
	defer func() { _ = staleConn.Close() }()
	_ = staleConn.SetReadDeadline(time.Now().Add(time.Second))
	if _, _, err := staleConn.ReadMessage(); err == nil {
		t.Fatal("token lama seharusnya ditolak setelah password diganti")
	}

	// Token baru via pesan AUTH pertama (tanpa query string / subprotocol) harus berhasil.
	resp2 := do(t, app, "POST", "/api/v1/notes/"+note.EditSlug+"/verify", `{"password":"passwordbaru"}`)
	var verified2 struct {
		WSToken string `json:"ws_token"`
	}
	if resp2.StatusCode != 200 || json.NewDecoder(resp2.Body).Decode(&verified2) != nil {
		t.Fatalf("verify baru gagal: %d", resp2.StatusCode)
	}
	authConn, _, err := dial(t, addr, note.EditSlug, "http://"+addr)
	if err != nil {
		t.Fatalf("dial AUTH gagal: %v", err)
	}
	defer func() { _ = authConn.Close() }()
	authPayload, _ := json.Marshal(map[string]any{"type": "AUTH", "payload": map[string]any{"token": verified2.WSToken}})
	if err := authConn.WriteMessage(websocket.TextMessage, authPayload); err != nil {
		t.Fatal(err)
	}
	_ = authConn.SetReadDeadline(time.Now().Add(time.Second))
	if _, _, err := authConn.ReadMessage(); err != nil {
		t.Fatalf("autentikasi pesan AUTH pertama gagal: %v", err)
	}
}

func TestWebSocketDoSGuards_RateLimitAndConnLimits(t *testing.T) {
	app, note := newAppOpts(t, httpd.Options{
		MaxWSConnsPerIP:   2,
		MaxWSConnsPerRoom: 2,
		WSMsgRatePerSec:   2,
		WSMsgBurst:        2,
	})
	addr := startServer(t, app)

	c1, _, err := dial(t, addr, note.EditSlug, "http://"+addr)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c1.Close() }()
	_, _, _ = c1.ReadMessage() // INIT_STATE

	c2, _, err := dial(t, addr, note.EditSlug, "http://"+addr)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c2.Close() }()
	_, _, _ = c2.ReadMessage() // INIT_STATE

	// Koneksi ke-3 dari IP yang sama harus ditutup segera (melebihi MaxWSConnsPerIP=2).
	c3, _, err := dial(t, addr, note.EditSlug, "http://"+addr)
	if err == nil {
		defer func() { _ = c3.Close() }()
		_ = c3.SetReadDeadline(time.Now().Add(time.Second))
		if _, _, readErr := c3.ReadMessage(); readErr == nil {
			t.Fatal("koneksi WS ke-3 melebihi MaxWSConnsPerIP seharusnya ditutup")
		}
	}

	// Flood pesan pada c1 melebihi burst=2 harus memutus koneksi dengan close frame.
	floodMsg, _ := json.Marshal(map[string]any{
		"type":    "CONTENT_UPDATE",
		"payload": map[string]any{"title": "t", "content": "x", "sender_id": "s"},
	})
	for i := 0; i < 6; i++ {
		_ = c1.WriteMessage(websocket.TextMessage, floodMsg)
	}
	_ = c1.SetReadDeadline(time.Now().Add(time.Second))
	closed := false
	for i := 0; i < 10; i++ {
		if _, _, err := c1.ReadMessage(); err != nil {
			closed = true
			break
		}
	}
	if !closed {
		t.Fatal("flood pesan WS seharusnya memutus koneksi karena melebihi token bucket")
	}
}
