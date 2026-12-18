package ws_test

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"notely/internal/delivery/ws"
	"notely/internal/domain"
	"notely/internal/testutil"
	"notely/internal/usecase"
)

// flakyRepo membungkus MemRepo untuk menyuntikkan kegagalan DB sementara pada UpdateContent.
type flakyRepo struct {
	*testutil.MemRepo
	mu            sync.Mutex
	failRemaining int
	failErr       error
}

func (f *flakyRepo) UpdateContent(ctx context.Context, id, title, content string, expectedVersion uint) (uint, error) {
	f.mu.Lock()
	if f.failRemaining > 0 {
		f.failRemaining--
		err := f.failErr
		f.mu.Unlock()
		return 0, err
	}
	f.mu.Unlock()
	return f.MemRepo.UpdateContent(ctx, id, title, content, expectedVersion)
}

func fastHubConfig() ws.HubConfig {
	return ws.HubConfig{
		DebounceDelay:   25 * time.Millisecond,
		RetryBaseDelay:  15 * time.Millisecond,
		MaxFlushRetries: 4,
		FlushTimeout:    time.Second,
	}
}

func waitUntil(t *testing.T, timeout time.Duration, cond func() bool, msg string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal(msg)
}

func TestRoom_RebaseOnVersionConflict_PreservesWSEdits(t *testing.T) {
	repo := testutil.NewMemRepo()
	uc := usecase.NewNoteUsecase(repo)
	note, err := uc.CreateNote(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	hub := ws.NewHubWithConfig(uc, fastHubConfig())
	room := hub.GetOrCreateRoom(note)
	client := &ws.Client{AccessMode: domain.AccessModeEdit, Send: make(chan []byte, 32)}
	room.Register(client)

	// Simulasikan penulisan langsung ke DB (version 1 -> 2) di luar room.
	if _, err := uc.SaveContent(context.Background(), note.ID, "via-db", "DB-OLD", 1); err != nil {
		t.Fatal(err)
	}

	// Ketikan dari WS harus me-rebase ke versi terbaru dan tersimpan utuh.
	room.HandleUpdate(client, "ws-title", "WS-EDIT-IMPORTANT", "sender-1")
	if err := room.FlushToDB(); err != nil {
		t.Fatalf("flush setelah rebase harus berhasil, got %v", err)
	}
	room.Unregister(client)

	got := repo.ByID(note.ID)
	if got.Content != "WS-EDIT-IMPORTANT" || got.Title != "ws-title" || got.Version != 3 {
		t.Fatalf("ketikan WS hilang atau versi salah: %+v", got)
	}
}

func TestRoom_UnregisterFlushFailure_RetriesWithBackoffAndPersists(t *testing.T) {
	base := testutil.NewMemRepo()
	repo := &flakyRepo{
		MemRepo:       base,
		failRemaining: 2,
		failErr:       errors.New("temporary db outage"),
	}
	uc := usecase.NewNoteUsecase(repo)
	note, err := uc.CreateNote(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	hub := ws.NewHubWithConfig(uc, fastHubConfig())
	room := hub.GetOrCreateRoom(note)
	client := &ws.Client{AccessMode: domain.AccessModeEdit, Send: make(chan []byte, 32)}
	room.Register(client)

	room.HandleUpdate(client, "important", "MUST-NOT-BE-LOST", "sender-1")
	// Klien terakhir keluar saat DB sedang gagal 2x: room tidak boleh langsung dihapus.
	room.Unregister(client)

	if !hub.HasRoom(note.ID) {
		t.Fatal("room tidak boleh dihapus dari hub saat flush akhir gagal")
	}

	// Setelah retry backoff berhasil pada percobaan ke-3, data tersimpan dan room dieviksi.
	waitUntil(t, time.Second, func() bool {
		got := base.ByID(note.ID)
		return got != nil && got.Content == "MUST-NOT-BE-LOST" && !hub.HasRoom(note.ID)
	}, "retry backoff gagal menyimpan data atau tidak mengevict room setelah sukses")
}

func TestRoom_ExternalHTTPSave_SyncsVersionAndBroadcasts(t *testing.T) {
	repo := testutil.NewMemRepo()
	uc := usecase.NewNoteUsecase(repo)
	note, err := uc.CreateNote(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	hub := ws.NewHubWithConfig(uc, fastHubConfig())
	room := hub.GetOrCreateRoom(note)
	client := &ws.Client{AccessMode: domain.AccessModeEdit, Send: make(chan []byte, 32)}
	room.Register(client)
	// Kuras INIT_STATE & PRESENCE_UPDATE
	for len(client.Send) > 0 {
		<-client.Send
	}

	ver, err := hub.SessionService().SaveFromHTTP(context.Background(), note.ID, "HTTP Title", "HTTP Body", 1)
	if err != nil || ver != 2 {
		t.Fatalf("SaveFromHTTP: ver=%d err=%v", ver, err)
	}

	var gotBroadcast, gotSaved bool
	deadline := time.After(time.Second)
	for !(gotBroadcast && gotSaved) {
		select {
		case raw := <-client.Send:
			var msg ws.WSMessage
			_ = json.Unmarshal(raw, &msg)
			if msg.Type == "CONTENT_BROADCAST" && msg.Payload["content"] == "HTTP Body" {
				gotBroadcast = true
			}
			if msg.Type == "SYNC_SAVED" {
				gotSaved = true
			}
		case <-deadline:
			t.Fatalf("klien WS tidak menerima broadcast/saved dari HTTP PUT: broadcast=%v saved=%v", gotBroadcast, gotSaved)
		}
	}

	// Ketikan WS berikutnya langsung memakai versi 2 -> 3 tanpa konflik.
	room.HandleUpdate(client, "After HTTP", "Merged Body", "sender-2")
	if err := room.FlushToDB(); err != nil {
		t.Fatalf("flush berikutnya gagal: %v", err)
	}
	room.Unregister(client)

	got := repo.ByID(note.ID)
	if got.Content != "Merged Body" || got.Version != 3 {
		t.Fatalf("state akhir tidak sesuai: %+v", got)
	}
}

func TestRoom_ReadOnlyClientIgnored(t *testing.T) {
	repo := testutil.NewMemRepo()
	uc := usecase.NewNoteUsecase(repo)
	note, _ := uc.CreateNote(context.Background())

	hub := ws.NewHubWithConfig(uc, fastHubConfig())
	room := hub.GetOrCreateRoom(note)
	viewer := &ws.Client{AccessMode: domain.AccessModeView, Send: make(chan []byte, 16)}
	room.Register(viewer)
	room.HandleUpdate(viewer, "hack", "hacked", "v1")
	if room.IsDirty() {
		t.Fatal("klien VIEW tidak boleh mengubah state room")
	}
	room.Unregister(viewer)
}

func TestHub_ShutdownFlushesDirtyRoomsAndStopsTimers(t *testing.T) {
	repo := testutil.NewMemRepo()
	uc := usecase.NewNoteUsecase(repo)
	note, err := uc.CreateNote(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	// Debounce panjang (10 detik) agar tidak sempat ter-flush sebelum Shutdown dipanggil.
	hub := ws.NewHubWithConfig(uc, ws.HubConfig{
		DebounceDelay:   10 * time.Second,
		RetryBaseDelay:  15 * time.Millisecond,
		MaxFlushRetries: 3,
		FlushTimeout:    time.Second,
	})
	room := hub.GetOrCreateRoom(note)
	client := &ws.Client{AccessMode: domain.AccessModeEdit, Send: make(chan []byte, 32)}
	room.Register(client)

	room.HandleUpdate(client, "Before SIGTERM", "UNFLUSHED-EDIT", "s1")
	if !room.IsDirty() {
		t.Fatal("room harus dirty sebelum shutdown")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := hub.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown gagal: %v", err)
	}

	got := repo.ByID(note.ID)
	if got.Content != "UNFLUSHED-EDIT" || got.Title != "Before SIGTERM" {
		t.Fatalf("Shutdown gagal mem-flush ketikan tertunda: %+v", got)
	}
	if room.IsDirty() {
		t.Fatal("room seharusnya sudah bersih setelah shutdown flush")
	}
}

func TestRoom_ExpiryTimerMarksExpiredAndEvicts(t *testing.T) {
	repo := testutil.NewMemRepo()
	uc := usecase.NewNoteUsecase(repo)
	note, err := uc.CreateNote(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	hub := ws.NewHubWithConfig(uc, fastHubConfig())
	room := hub.GetOrCreateRoom(note)
	exp := time.Now().Add(40 * time.Millisecond)
	hub.OnSettingsChanged(note.ID, false, &exp)

	waitUntil(t, time.Second, func() bool {
		return room.IsExpired() && !hub.HasRoom(note.ID)
	}, "timer kedaluwarsa tidak menandai room expired atau tidak mengevict room kosong")
}
