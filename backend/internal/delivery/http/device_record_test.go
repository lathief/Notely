package http_test

import (
	"encoding/json"
	"testing"

	httpd "notely/internal/delivery/http"
	"notely/internal/domain"
)

func TestCreateNoteIsRecordedAsEdit(t *testing.T) {
	e := newEnv(t, httpd.Options{})
	resp := doAs(t, e.app, testDevice, "POST", "/api/v1/notes", "")
	var n domain.Note
	if err := json.NewDecoder(resp.Body).Decode(&n); err != nil || resp.StatusCode != 201 {
		t.Fatalf("status %d err %v", resp.StatusCode, err)
	}
	if got, ok := e.devices.Get(testDevice, n.ID); !ok || got.Role != domain.AccessModeEdit {
		t.Fatalf("catatan baru harus tercatat sebagai EDIT: %+v ok=%v", got, ok)
	}
}

func TestOpenNoteIsRecordedByRole(t *testing.T) {
	e := newEnv(t, httpd.Options{})

	if got := doAs(t, e.app, testDevice, "GET", "/api/v1/notes/"+e.note.ViewSlug, "").StatusCode; got != 200 {
		t.Fatalf("status %d", got)
	}
	if got, _ := e.devices.Get(testDevice, e.note.ID); got.Role != domain.AccessModeView {
		t.Fatalf("role = %q, want VIEW", got.Role)
	}

	doAs(t, e.app, testDevice, "GET", "/api/v1/notes/"+e.note.EditSlug, "")
	if got, _ := e.devices.Get(testDevice, e.note.ID); got.Role != domain.AccessModeEdit {
		t.Fatalf("membuka lewat edit slug harus menaikkan role ke EDIT, got %q", got.Role)
	}
}

func TestOpenNoteWithoutValidDeviceIDStillWorks(t *testing.T) {
	e := newEnv(t, httpd.Options{})
	for _, device := range []string{"", "bukan-uuid", "'; DROP TABLE notes;--"} {
		if got := doAs(t, e.app, device, "GET", "/api/v1/notes/"+e.note.EditSlug, "").StatusCode; got != 200 {
			t.Fatalf("device %q: status %d, want 200", device, got)
		}
	}
	if len(e.devices.Entries) != 0 {
		t.Fatalf("tidak boleh ada yang tercatat: %+v", e.devices.Entries)
	}
}

func TestProtectedNoteIsRecordedOnlyAfterVerify(t *testing.T) {
	e := newEnv(t, httpd.Options{})
	pw := "rahasia12"
	if err := e.uc.UpdateSettings(t.Context(), e.note.EditSlug, &pw, nil); err != nil {
		t.Fatal(err)
	}

	doAs(t, e.app, testDevice, "GET", "/api/v1/notes/"+e.note.EditSlug, "")
	if _, ok := e.devices.Get(testDevice, e.note.ID); ok {
		t.Fatal("catatan berpassword tidak boleh tercatat sebelum verifikasi")
	}

	doAs(t, e.app, testDevice, "POST", "/api/v1/notes/"+e.note.EditSlug+"/verify", `{"password":"salah"}`)
	if _, ok := e.devices.Get(testDevice, e.note.ID); ok {
		t.Fatal("password salah tidak boleh mencatat")
	}

	doAs(t, e.app, testDevice, "POST", "/api/v1/notes/"+e.note.EditSlug+"/verify", `{"password":"rahasia12"}`)
	if got, ok := e.devices.Get(testDevice, e.note.ID); !ok || got.Role != domain.AccessModeEdit {
		t.Fatalf("setelah verifikasi benar harus tercatat: %+v ok=%v", got, ok)
	}
}

func TestNotFoundNoteIsNotRecorded(t *testing.T) {
	e := newEnv(t, httpd.Options{})
	if got := doAs(t, e.app, testDevice, "GET", "/api/v1/notes/tidak-ada", "").StatusCode; got != 404 {
		t.Fatalf("status %d", got)
	}
	if len(e.devices.Entries) != 0 {
		t.Fatal("slug tak dikenal tidak boleh tercatat")
	}
}
