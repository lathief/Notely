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
	return newAppOpts(t, httpd.Options{})
}

func newAppOpts(t *testing.T, opts httpd.Options) (*fiber.App, *domain.Note) {
	t.Helper()
	e := newEnv(t, opts)
	return e.app, e.note
}

// env memberi akses ke repository fake supaya test bisa memeriksa efek samping.
type env struct {
	app     *fiber.App
	note    *domain.Note
	notes   *testutil.MemRepo
	devices *testutil.MemDeviceRepo
	uc      *usecase.NoteUsecase
}

func newEnv(t *testing.T, opts httpd.Options) *env {
	t.Helper()
	notes := testutil.NewMemRepo()
	devices := testutil.NewMemDeviceRepo(notes)
	uc := usecase.NewNoteUsecase(notes)
	note, err := uc.CreateNote(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	app := httpd.NewApp(uc, usecase.NewDeviceUsecase(devices), ws.NewHub(uc), opts)
	return &env{app: app, note: note, notes: notes, devices: devices, uc: uc}
}

const testDevice = "123e4567-e89b-12d3-a456-426614174000"

// doAs seperti do tetapi menyertakan header X-Device-ID (kosong = tanpa header).
func doAs(t *testing.T, app *fiber.App, device, method, path, body string) *http.Response {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if device != "" {
		req.Header.Set("X-Device-ID", device)
	}
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func isProtected(t *testing.T, app *fiber.App, slug string) bool {
	t.Helper()
	resp := do(t, app, "GET", "/api/v1/notes/"+slug, "")
	var n domain.Note
	if err := json.NewDecoder(resp.Body).Decode(&n); err != nil {
		t.Fatal(err)
	}
	return n.IsProtected
}

func TestSettingsKeepUnspecifiedFields(t *testing.T) {
	app, note := newApp(t)
	patch := func(slug, body string) int {
		return do(t, app, "PATCH", "/api/v1/notes/"+slug+"/settings", body).StatusCode
	}

	if got := patch(note.EditSlug, `{"password":"rahasia12","ttl_hours":24}`); got != 200 {
		t.Fatalf("set: status %d", got)
	}
	// hanya ttl: password lama harus tetap
	if got := patch(note.EditSlug, `{"ttl_hours":1}`); got != 200 || !isProtected(t, app, note.EditSlug) {
		t.Fatalf("password hilang saat hanya mengubah ttl (status %d)", got)
	}
	// password "" menghapus
	if got := patch(note.EditSlug, `{"password":""}`); got != 200 || isProtected(t, app, note.EditSlug) {
		t.Fatalf("password seharusnya terhapus (status %d)", got)
	}
}

func TestSettingsErrors(t *testing.T) {
	app, note := newApp(t)
	if got := do(t, app, "PATCH", "/api/v1/notes/"+note.ViewSlug+"/settings", `{"password":"x"}`).StatusCode; got != 403 {
		t.Errorf("slug view: status %d, want 403", got)
	}
	if got := do(t, app, "PATCH", "/api/v1/notes/tidak-ada/settings", `{}`).StatusCode; got != 404 {
		t.Errorf("slug tidak ada: status %d, want 404", got)
	}
	if got := do(t, app, "PATCH", "/api/v1/notes/"+note.EditSlug+"/settings", `{"password":"pendek"}`).StatusCode; got != 400 {
		t.Errorf("password < 8 byte: status %d, want 400", got)
	}
	longBody := `{"password":"` + strings.Repeat("a", 73) + `"}`
	if got := do(t, app, "PATCH", "/api/v1/notes/"+note.EditSlug+"/settings", longBody).StatusCode; got != 400 {
		t.Errorf("password > 72 byte: status %d, want 400", got)
	}
	if got := do(t, app, "PATCH", "/api/v1/notes/"+note.EditSlug+"/settings", `{"ttl_hours":8761}`).StatusCode; got != 400 {
		t.Errorf("ttl > 8760: status %d, want 400", got)
	}
	if got := do(t, app, "PATCH", "/api/v1/notes/"+note.EditSlug+"/settings", `{"ttl_hours":-1}`).StatusCode; got != 400 {
		t.Errorf("ttl < 0: status %d, want 400", got)
	}
}

func TestCORS(t *testing.T) {
	req := func(app *fiber.App) *http.Response {
		r := httptest.NewRequest("GET", "/health", nil)
		r.Header.Set("Origin", "https://notely.example")
		resp, err := app.Test(r, -1)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}

	app, _ := newApp(t)
	if got := req(app).Header.Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("tanpa ALLOWED_ORIGINS, header CORS harus kosong, got %q", got)
	}
	app, _ = newAppOpts(t, httpd.Options{AllowedOrigins: []string{"https://notely.example"}})
	if got := req(app).Header.Get("Access-Control-Allow-Origin"); got != "https://notely.example" {
		t.Errorf("origin terdaftar harus diizinkan, got %q", got)
	}
}

func TestCreateLimitIsConfigurable(t *testing.T) {
	app, _ := newAppOpts(t, httpd.Options{CreateLimitPerMinute: 2})
	for i := 1; i <= 2; i++ {
		if got := do(t, app, "POST", "/api/v1/notes", "").StatusCode; got != 201 {
			t.Fatalf("request %d: status %d", i, got)
		}
	}
	if got := do(t, app, "POST", "/api/v1/notes", "").StatusCode; got != 429 {
		t.Fatalf("status %d, want 429", got)
	}
}

func TestAPILimitIsConfigurable(t *testing.T) {
	app, _ := newAppOpts(t, httpd.Options{APILimitPerMinute: 3})
	for i := 1; i <= 3; i++ {
		if got := do(t, app, "GET", "/api/v1/notes/tidak-ada", "").StatusCode; got != 404 {
			t.Fatalf("request %d: status %d, want 404", i, got)
		}
	}
	if got := do(t, app, "GET", "/api/v1/notes/tidak-ada", "").StatusCode; got != 429 {
		t.Fatalf("status %d, want 429", got)
	}
}

func TestGeneralRateLimitReturnsJSON(t *testing.T) {
	app, _ := newApp(t)
	var resp *http.Response
	for i := 0; i < 61; i++ {
		resp = do(t, app, "GET", "/api/v1/notes/tidak-ada", "")
	}
	var body struct{ Error string }
	if resp.StatusCode != 429 || json.NewDecoder(resp.Body).Decode(&body) != nil || body.Error == "" {
		t.Fatalf("status %d error %q, want 429 dengan body JSON", resp.StatusCode, body.Error)
	}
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
