package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	httpd "notely/internal/delivery/http"
	"notely/internal/domain"
	"notely/internal/testutil"
	"notely/internal/usecase"
)

const otherDevice = "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"

type listResp struct {
	Items  []domain.DeviceNoteItem `json:"items"`
	Total  int                     `json:"total"`
	Limit  int                     `json:"limit"`
	Offset int                     `json:"offset"`
}

func decodeList(t *testing.T, resp *http.Response) listResp {
	t.Helper()
	var out listResp
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

// seed membuat n catatan yang dibuka testDevice dengan urutan waktu buka yang pasti (indeks 0 = terbaru).
func seed(t *testing.T, e *env, n int) []*domain.Note {
	t.Helper()
	var out []*domain.Note
	base := time.Now().Add(-time.Hour)
	for i := 0; i < n; i++ {
		note, err := e.uc.CreateNote(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		_, _ = e.uc.SaveContent(t.Context(), note.ID, fmt.Sprintf("Catatan %d", i), "isi", 1)
		_ = e.devices.Touch(t.Context(), testDevice, note.ID, domain.AccessModeEdit)
		entry := e.devices.Entries[testDevice+"|"+note.ID]
		entry.LastOpenedAt = base.Add(time.Duration(n-i) * time.Minute)
		e.devices.Entries[testDevice+"|"+note.ID] = entry
		out = append(out, note)
	}
	return out
}

func TestDeviceEndpointsRequireValidDeviceID(t *testing.T) {
	e := newEnv(t, httpd.Options{})
	for _, device := range []string{"", "bukan-uuid"} {
		for _, req := range [][2]string{{"GET", "/api/v1/devices/me/notes"}, {"DELETE", "/api/v1/devices/me/notes/x"}} {
			if got := doAs(t, e.app, device, req[0], req[1], "").StatusCode; got != 400 {
				t.Errorf("%s %s device=%q: status %d, want 400", req[0], req[1], device, got)
			}
		}
	}
}

func TestListNotesIsScopedToDeviceAndOrdered(t *testing.T) {
	e := newEnv(t, httpd.Options{})
	notes := seed(t, e, 3)
	_ = e.devices.Touch(t.Context(), otherDevice, e.note.ID, domain.AccessModeEdit) // catatan milik perangkat lain

	page := decodeList(t, doAs(t, e.app, testDevice, "GET", "/api/v1/devices/me/notes", ""))
	if page.Total != 3 || len(page.Items) != 3 {
		t.Fatalf("total=%d items=%d, want 3", page.Total, len(page.Items))
	}
	for i, item := range page.Items {
		if item.NoteID != notes[i].ID {
			t.Errorf("urutan #%d: %s, want %s (terbaru dibuka lebih dulu)", i, item.NoteID, notes[i].ID)
		}
		if item.Role != domain.AccessModeEdit || item.Slug != notes[i].EditSlug {
			t.Errorf("#%d: role=%s slug=%s, want EDIT dengan edit_slug", i, item.Role, item.Slug)
		}
	}
	if page.Limit != domain.DefaultPageSize || page.Offset != 0 {
		t.Errorf("limit=%d offset=%d", page.Limit, page.Offset)
	}

	other := decodeList(t, doAs(t, e.app, otherDevice, "GET", "/api/v1/devices/me/notes", ""))
	if other.Total != 1 || other.Items[0].NoteID != e.note.ID {
		t.Fatalf("perangkat lain hanya boleh melihat miliknya: %+v", other)
	}
}

func TestListNotesViewRoleUsesViewSlug(t *testing.T) {
	e := newEnv(t, httpd.Options{})
	doAs(t, e.app, testDevice, "GET", "/api/v1/notes/"+e.note.ViewSlug, "")

	page := decodeList(t, doAs(t, e.app, testDevice, "GET", "/api/v1/devices/me/notes", ""))
	if len(page.Items) != 1 || page.Items[0].Role != domain.AccessModeView || page.Items[0].Slug != e.note.ViewSlug {
		t.Fatalf("role VIEW harus memakai view_slug: %+v", page.Items)
	}
}

func TestListNotesHidesExpiredAndFlagsProtected(t *testing.T) {
	e := newEnv(t, httpd.Options{})
	notes := seed(t, e, 2)

	past := time.Now().Add(-time.Minute)
	e.notes.Notes[notes[0].ID].ExpiresAt = &past
	pw := "rahasia"
	if err := e.uc.UpdateSettings(t.Context(), notes[1].EditSlug, &pw, nil); err != nil {
		t.Fatal(err)
	}

	page := decodeList(t, doAs(t, e.app, testDevice, "GET", "/api/v1/devices/me/notes", ""))
	if page.Total != 1 || page.Items[0].NoteID != notes[1].ID || !page.Items[0].IsProtected {
		t.Fatalf("kedaluwarsa harus disembunyikan dan berpassword ditandai: %+v", page)
	}
}

func TestListNotesPagination(t *testing.T) {
	e := newEnv(t, httpd.Options{})
	notes := seed(t, e, 5)

	page := decodeList(t, doAs(t, e.app, testDevice, "GET", "/api/v1/devices/me/notes?limit=2&offset=2", ""))
	if page.Total != 5 || len(page.Items) != 2 || page.Items[0].NoteID != notes[2].ID || page.Limit != 2 || page.Offset != 2 {
		t.Fatalf("halaman salah: %+v", page)
	}

	// batas halaman dijaga, nilai negatif dinormalkan
	page = decodeList(t, doAs(t, e.app, testDevice, "GET", "/api/v1/devices/me/notes?limit=100000&offset=-5", ""))
	if page.Limit != domain.MaxPageSize || page.Offset != 0 {
		t.Fatalf("limit=%d offset=%d, want %d dan 0", page.Limit, page.Offset, domain.MaxPageSize)
	}
	page = decodeList(t, doAs(t, e.app, testDevice, "GET", "/api/v1/devices/me/notes?offset=99", ""))
	if len(page.Items) != 0 || page.Total != 5 {
		t.Fatalf("offset di luar jangkauan: %+v", page)
	}
}

func TestListNotesEmptyIsJSONArray(t *testing.T) {
	e := newEnv(t, httpd.Options{})
	resp := doAs(t, e.app, testDevice, "GET", "/api/v1/devices/me/notes", "")
	var raw map[string]json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		t.Fatal(err)
	}
	if string(raw["items"]) != "[]" {
		t.Fatalf("items = %s, want [] (bukan null)", raw["items"])
	}
}

func TestRemoveNoteFromList(t *testing.T) {
	e := newEnv(t, httpd.Options{})
	notes := seed(t, e, 1)
	path := "/api/v1/devices/me/notes/" + notes[0].ID

	// perangkat lain tidak bisa melepas relasi milik perangkat ini
	if got := doAs(t, e.app, otherDevice, "DELETE", path, "").StatusCode; got != 404 {
		t.Fatalf("perangkat lain: status %d, want 404", got)
	}
	if got := doAs(t, e.app, testDevice, "DELETE", path, "").StatusCode; got != 204 {
		t.Fatalf("status %d, want 204", got)
	}
	if got := doAs(t, e.app, testDevice, "DELETE", path, "").StatusCode; got != 404 {
		t.Fatalf("hapus ulang: status %d, want 404", got)
	}
	// catatannya sendiri tetap ada
	if e.notes.ByID(notes[0].ID) == nil {
		t.Fatal("catatan tidak boleh terhapus")
	}
}

func TestDeviceUsecaseErrorsAreGeneric(t *testing.T) {
	// repository yang gagal tidak boleh membocorkan pesan error ke klien
	notes := testutil.NewMemRepo()
	failing := &failingDeviceRepo{}
	uc := usecase.NewNoteUsecase(notes)
	app := httpd.NewApp(uc, usecase.NewDeviceUsecase(failing), nil, httpd.Options{})

	resp := doAs(t, app, testDevice, "GET", "/api/v1/devices/me/notes", "")
	var body struct{ Error string }
	_ = json.NewDecoder(resp.Body).Decode(&body)
	if resp.StatusCode != 500 || body.Error != "Terjadi kesalahan pada server" {
		t.Fatalf("status %d body %q", resp.StatusCode, body.Error)
	}
}
