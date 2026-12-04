package http_test

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	httpd "notely/internal/delivery/http"
	"notely/internal/delivery/ws"
	"notely/internal/domain"
	"notely/internal/testutil"
	"notely/internal/usecase"

	"github.com/fasthttp/websocket"
	"github.com/gofiber/fiber/v2"
)

func newApp(t *testing.T) (*fiber.App, *domain.Note) {
	t.Helper()
	uc := usecase.NewNoteUsecase(testutil.NewMemRepo())
	note, err := uc.CreateNote(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return httpd.NewApp(uc, ws.NewHub(uc), httpd.Options{}), note
}

func do(t *testing.T, app *fiber.App, method, path, body string) *http.Response {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestCreateNoteRateLimit(t *testing.T) {
	app, _ := newApp(t)
	for i := 1; i <= 10; i++ {
		if got := do(t, app, "POST", "/api/v1/notes", "").StatusCode; got != 201 {
			t.Fatalf("request %d: status %d, want 201", i, got)
		}
	}
	resp := do(t, app, "POST", "/api/v1/notes", "")
	if resp.StatusCode != 429 || resp.Header.Get("Retry-After") == "" {
		t.Fatalf("status %d retry-after %q, want 429 dengan Retry-After", resp.StatusCode, resp.Header.Get("Retry-After"))
	}
}

func TestVerifyRateLimitPerSlug(t *testing.T) {
	app, note := newApp(t)
	for i := 1; i <= 10; i++ {
		if got := do(t, app, "POST", "/api/v1/notes/"+note.EditSlug+"/verify", `{"password":"x"}`).StatusCode; got == 429 {
			t.Fatalf("request %d sudah kena limit", i)
		}
	}
	if got := do(t, app, "POST", "/api/v1/notes/"+note.EditSlug+"/verify", `{"password":"x"}`).StatusCode; got != 429 {
		t.Fatalf("status %d, want 429", got)
	}
	// slug lain tidak ikut terblokir
	if got := do(t, app, "POST", "/api/v1/notes/"+note.ViewSlug+"/verify", `{"password":"x"}`).StatusCode; got == 429 {
		t.Fatal("slug lain tidak boleh ikut dibatasi")
	}
}

func TestUpdateNoteSizeLimits(t *testing.T) {
	app, note := newApp(t)
	put := func(title, content string) int {
		b, _ := json.Marshal(map[string]any{"title": title, "content": content, "version": 1})
		return do(t, app, "PUT", "/api/v1/notes/"+note.EditSlug, string(b)).StatusCode
	}

	if got := put("ok", strings.Repeat("a", domain.MaxContentBytes+1)); got != 413 {
		t.Errorf("isi terlalu besar: status %d, want 413", got)
	}
	if got := put(strings.Repeat("j", domain.MaxTitleRunes+1), "x"); got != 413 {
		t.Errorf("judul terlalu panjang: status %d, want 413", got)
	}
	if got := put("ok", strings.Repeat("a", domain.MaxContentBytes)); got != 200 {
		t.Errorf("isi tepat di batas: status %d, want 200", got)
	}
}

func TestBodyLimit(t *testing.T) {
	app, note := newApp(t)
	addr := startServer(t, app)
	req, _ := http.NewRequest("PUT", "http://"+addr+"/api/v1/notes/"+note.EditSlug, strings.NewReader(strings.Repeat("a", 3<<20)))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return // server memutus koneksi saat klien masih mengunggah: tetap berarti ditolak
	}
	defer resp.Body.Close()
	if resp.StatusCode != 413 {
		t.Fatalf("status %d, want 413", resp.StatusCode)
	}
}

func startServer(t *testing.T, app *fiber.App) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = app.Listener(ln) }()
	t.Cleanup(func() { _ = app.Shutdown() })
	return ln.Addr().String()
}

func dial(t *testing.T, addr, slug, origin string) (*websocket.Conn, *http.Response, error) {
	t.Helper()
	h := http.Header{}
	if origin != "" {
		h.Set("Origin", origin)
	}
	return websocket.DefaultDialer.Dial("ws://"+addr+"/ws/notes/"+slug, h)
}

func TestWebSocketOriginCheck(t *testing.T) {
	app, note := newApp(t)
	addr := startServer(t, app)

	_, resp, err := dial(t, addr, note.EditSlug, "http://evil.example")
	if err == nil || resp == nil || resp.StatusCode != 403 {
		t.Fatalf("origin asing harus 403, got err=%v resp=%v", err, resp)
	}

	conn, _, err := dial(t, addr, note.EditSlug, "http://"+addr)
	if err != nil {
		t.Fatalf("origin sama harus lolos: %v", err)
	}
	conn.Close()
}

func TestWebSocketClosesOnOversizedPayload(t *testing.T) {
	cases := []struct {
		name     string
		content  string
		wantCode bool // read limit memutus TCP sebelum close frame sempat terbaca, jadi hanya diwajibkan putus
	}{
		{"isi melebihi batas aplikasi", strings.Repeat("a", domain.MaxContentBytes+1), true},
		{"pesan melebihi read limit", strings.Repeat("a", 3<<20), false},
	}
	for _, tc := range cases {
		content := tc.content
		t.Run(tc.name, func(t *testing.T) {
			app, note := newApp(t)
			addr := startServer(t, app)
			conn, _, err := dial(t, addr, note.EditSlug, "http://"+addr)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			if _, _, err := conn.ReadMessage(); err != nil { // INIT_STATE
				t.Fatal(err)
			}
			msg, _ := json.Marshal(map[string]any{
				"type":    "CONTENT_UPDATE",
				"payload": map[string]any{"title": "t", "content": content, "sender_id": "s"},
			})
			_ = conn.WriteMessage(websocket.TextMessage, msg)

			for { // lewati PRESENCE_UPDATE dst. sampai close frame
				if _, _, err := conn.ReadMessage(); err != nil {
					if tc.wantCode && !websocket.IsCloseError(err, websocket.CloseMessageTooBig) {
						t.Fatalf("want close 1009, got %v", err)
					}
					return
				}
			}
		})
	}
}
