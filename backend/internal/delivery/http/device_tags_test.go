package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	httpd "notely/internal/delivery/http"
	"notely/internal/domain"
)

func tagsURL(noteID string) string { return "/api/v1/devices/me/notes/" + noteID + "/tags" }

func addTag(t *testing.T, e *env, device, noteID, tag string) *http.Response {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"tag": tag})
	return doAs(t, e.app, device, "POST", tagsURL(noteID), string(body))
}

func TestAddAndRemoveTag(t *testing.T) {
	e := newEnv(t, httpd.Options{})
	notes := seed(t, e, 1)
	id := notes[0].ID

	resp := addTag(t, e, testDevice, id, "#Rapat Penting")
	var out struct{ Tag string }
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if resp.StatusCode != 200 || out.Tag != "rapat-penting" {
		t.Fatalf("status %d tag %q, want 200 rapat-penting", resp.StatusCode, out.Tag)
	}
	if got := addTag(t, e, testDevice, id, "rapat penting").StatusCode; got != 200 {
		t.Fatalf("menambah ulang harus idempoten, status %d", got)
	}

	page := decodeList(t, doAs(t, e.app, testDevice, "GET", "/api/v1/devices/me/notes", ""))
	if len(page.Items[0].Tags) != 1 || page.Items[0].Tags[0] != "rapat-penting" {
		t.Fatalf("tags = %v", page.Items[0].Tags)
	}

	del := "/api/v1/devices/me/notes/" + id + "/tags/Rapat-Penting"
	if got := doAs(t, e.app, testDevice, "DELETE", del, "").StatusCode; got != 204 {
		t.Fatalf("status %d, want 204", got)
	}
	if got := doAs(t, e.app, testDevice, "DELETE", del, "").StatusCode; got != 204 {
		t.Fatalf("hapus ulang harus idempoten, status %d", got)
	}
	page = decodeList(t, doAs(t, e.app, testDevice, "GET", "/api/v1/devices/me/notes", ""))
	if len(page.Items[0].Tags) != 0 {
		t.Fatalf("tags = %v, want kosong", page.Items[0].Tags)
	}
}

func TestTagValidationAndOwnership(t *testing.T) {
	e := newEnv(t, httpd.Options{})
	id := seed(t, e, 1)[0].ID

	for _, bad := range []string{"", "   ", "a,b", "<script>", "terlalu-panjang-terlalu-panjang-terlalu"} {
		if got := addTag(t, e, testDevice, id, bad).StatusCode; got != 400 {
			t.Errorf("tag %q: status %d, want 400", bad, got)
		}
	}
	if got := doAs(t, e.app, testDevice, "POST", tagsURL(id), "bukan json").StatusCode; got != 400 {
		t.Errorf("body rusak: status %d, want 400", got)
	}
	if got := doAs(t, e.app, testDevice, "DELETE", "/api/v1/devices/me/notes/"+id+"/tags/a,b", "").StatusCode; got != 400 {
		t.Errorf("hapus tag tidak valid: status %d, want 400", got)
	}

	// catatan milik perangkat lain atau yang tidak ada
	if got := addTag(t, e, otherDevice, id, "x1").StatusCode; got != 404 {
		t.Errorf("perangkat lain: status %d, want 404", got)
	}
	if got := addTag(t, e, testDevice, "tidak-ada", "x1").StatusCode; got != 404 {
		t.Errorf("catatan tidak ada: status %d, want 404", got)
	}
}

func TestTagLimitPerNote(t *testing.T) {
	e := newEnv(t, httpd.Options{})
	id := seed(t, e, 1)[0].ID
	for i := 0; i < domain.MaxTagsPerNote; i++ {
		if got := addTag(t, e, testDevice, id, fmt.Sprintf("tag%d", i)).StatusCode; got != 200 {
			t.Fatalf("tag %d: status %d", i, got)
		}
	}
	if got := addTag(t, e, testDevice, id, "lebih").StatusCode; got != 409 {
		t.Fatalf("status %d, want 409", got)
	}
}

func TestFilterByTagAndListTags(t *testing.T) {
	e := newEnv(t, httpd.Options{})
	notes := seed(t, e, 3)
	addTag(t, e, testDevice, notes[0].ID, "kerja")
	addTag(t, e, testDevice, notes[1].ID, "kerja")
	addTag(t, e, testDevice, notes[1].ID, "pribadi")

	page := decodeList(t, doAs(t, e.app, testDevice, "GET", "/api/v1/devices/me/notes?tag=KERJA", ""))
	if page.Total != 2 || len(page.Items) != 2 {
		t.Fatalf("filter kerja: %+v", page)
	}
	page = decodeList(t, doAs(t, e.app, testDevice, "GET", "/api/v1/devices/me/notes?tag=pribadi", ""))
	if page.Total != 1 || page.Items[0].NoteID != notes[1].ID {
		t.Fatalf("filter pribadi: %+v", page)
	}
	if got := doAs(t, e.app, testDevice, "GET", "/api/v1/devices/me/notes?tag=a,b", "").StatusCode; got != 400 {
		t.Fatalf("filter tag tidak valid: status %d, want 400", got)
	}

	resp := doAs(t, e.app, testDevice, "GET", "/api/v1/devices/me/tags", "")
	var out struct{ Tags []domain.TagCount }
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	want := []domain.TagCount{{Tag: "kerja", Count: 2}, {Tag: "pribadi", Count: 1}}
	if len(out.Tags) != 2 || out.Tags[0] != want[0] || out.Tags[1] != want[1] {
		t.Fatalf("tags = %+v, want %+v", out.Tags, want)
	}

	// tag milik perangkat lain tidak terlihat
	resp = doAs(t, e.app, otherDevice, "GET", "/api/v1/devices/me/tags", "")
	out.Tags = nil
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if len(out.Tags) != 0 {
		t.Fatalf("perangkat lain melihat tag: %+v", out.Tags)
	}
}

func TestRemovingNoteFromListDropsItsTags(t *testing.T) {
	e := newEnv(t, httpd.Options{})
	id := seed(t, e, 1)[0].ID
	addTag(t, e, testDevice, id, "kerja")

	doAs(t, e.app, testDevice, "DELETE", "/api/v1/devices/me/notes/"+id, "")
	resp := doAs(t, e.app, testDevice, "GET", "/api/v1/devices/me/tags", "")
	var out struct{ Tags []domain.TagCount }
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if len(out.Tags) != 0 {
		t.Fatalf("tag harus ikut terhapus: %+v", out.Tags)
	}
}
