package testutil

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"notely/internal/domain"
)

type DeviceEntry struct {
	Role         domain.AccessMode
	LastOpenedAt time.Time
}

// MemDeviceRepo adalah DeviceNoteRepository di memori dengan semantik yang sama seperti implementasi MySQL.
type MemDeviceRepo struct {
	mu      sync.Mutex
	Entries map[string]DeviceEntry // key: deviceID + "|" + noteID
	Tags    map[string]map[string]bool
	Notes   *MemRepo
}

func NewMemDeviceRepo(notes *MemRepo) *MemDeviceRepo {
	return &MemDeviceRepo{Entries: map[string]DeviceEntry{}, Tags: map[string]map[string]bool{}, Notes: notes}
}

func (r *MemDeviceRepo) sortedTags(k string) []string {
	tags := []string{}
	for t := range r.Tags[k] {
		tags = append(tags, t)
	}
	sort.Strings(tags)
	return tags
}

func (r *MemDeviceRepo) NoteTags(_ context.Context, deviceID, noteID string) ([]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.sortedTags(key(deviceID, noteID)), nil
}

func (r *MemDeviceRepo) AddTag(_ context.Context, deviceID, noteID, tag string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := key(deviceID, noteID)
	if _, ok := r.Entries[k]; !ok {
		return domain.ErrNotInList
	}
	if r.Tags[k] == nil {
		r.Tags[k] = map[string]bool{}
	}
	r.Tags[k][tag] = true
	return nil
}

func (r *MemDeviceRepo) RemoveTag(_ context.Context, deviceID, noteID, tag string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := key(deviceID, noteID)
	if _, ok := r.Entries[k]; !ok {
		return domain.ErrNotInList
	}
	delete(r.Tags[k], tag)
	return nil
}

func (r *MemDeviceRepo) ListTags(_ context.Context, deviceID string) ([]domain.TagCount, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	counts := map[string]int{}
	for k, tags := range r.Tags {
		dev, noteID, _ := strings.Cut(k, "|")
		if n := r.Notes.ByID(noteID); dev != deviceID || n == nil || n.IsExpired() {
			continue
		}
		for t := range tags {
			counts[t]++
		}
	}
	out := []domain.TagCount{}
	for t, c := range counts {
		out = append(out, domain.TagCount{Tag: t, Count: c})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Tag < out[j].Tag
	})
	return out, nil
}

func key(deviceID, noteID string) string { return deviceID + "|" + noteID }

func (r *MemDeviceRepo) Touch(_ context.Context, deviceID, noteID string, role domain.AccessMode) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	e := r.Entries[key(deviceID, noteID)]
	if e.Role != domain.AccessModeEdit {
		e.Role = role
	}
	e.LastOpenedAt = time.Now()
	r.Entries[key(deviceID, noteID)] = e
	return nil
}

func (r *MemDeviceRepo) List(_ context.Context, deviceID string, f domain.ListFilter) ([]domain.DeviceNoteItem, int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var all []domain.DeviceNoteItem
	for k, e := range r.Entries {
		dev, noteID, _ := strings.Cut(k, "|")
		if dev != deviceID {
			continue
		}
		n := r.Notes.ByID(noteID)
		if n == nil || n.IsExpired() {
			continue
		}
		slug := n.ViewSlug
		if e.Role == domain.AccessModeEdit {
			slug = n.EditSlug
		}
		tags := r.sortedTags(k)
		if f.Tag != "" && !r.Tags[k][f.Tag] {
			continue
		}
		protected := n.PasswordHash != nil && *n.PasswordHash != ""
		var snippet *string
		if len(f.Terms) > 0 {
			// meniru MySQL: catatan berpassword hanya dicocokkan lewat judul dan tanpa cuplikan
			haystack := strings.ToLower(n.Title)
			if !protected {
				haystack += "\n" + strings.ToLower(n.Content)
			}
			matched := true
			for _, term := range f.Terms {
				matched = matched && strings.Contains(haystack, strings.ToLower(term))
			}
			if !matched {
				continue
			}
			if !protected {
				runes := []rune(n.Content)
				pos := strings.Index(strings.ToLower(n.Content), strings.ToLower(f.Terms[0]))
				start := 0
				if pos > 0 {
					start = max(len([]rune(n.Content[:pos]))-60, 0)
				}
				s := string(runes[start:min(start+160, len(runes))])
				snippet = &s
			}
		}
		all = append(all, domain.DeviceNoteItem{
			Tags:   tags,
			NoteID: n.ID, Slug: slug, Role: e.Role, Title: n.Title,
			IsProtected: protected, Snippet: snippet,
			ExpiresAt: n.ExpiresAt, LastEditedAt: n.LastEditedAt, LastOpenedAt: e.LastOpenedAt,
		})
	}
	sort.Slice(all, func(i, j int) bool {
		if !all[i].LastOpenedAt.Equal(all[j].LastOpenedAt) {
			return all[i].LastOpenedAt.After(all[j].LastOpenedAt)
		}
		return all[i].NoteID < all[j].NoteID
	})
	total := len(all)
	lo := min(f.Offset, total)
	hi := min(lo+f.Limit, total)
	return append([]domain.DeviceNoteItem{}, all[lo:hi]...), total, nil
}

func (r *MemDeviceRepo) Remove(_ context.Context, deviceID, noteID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.Entries[key(deviceID, noteID)]; !ok {
		return domain.ErrNotInList
	}
	delete(r.Entries, key(deviceID, noteID))
	delete(r.Tags, key(deviceID, noteID)) // meniru ON DELETE CASCADE
	return nil
}

// Get dipakai test untuk memeriksa isi relasi.
func (r *MemDeviceRepo) Get(deviceID, noteID string) (DeviceEntry, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e, ok := r.Entries[key(deviceID, noteID)]
	return e, ok
}
