package wstoken

import (
	"testing"
	"time"
)

func TestSignVerify(t *testing.T) {
	t.Setenv("WS_TOKEN_SECRET", "secret-a")
	s := NewSigner(time.Minute)
	tok := s.Sign("note-1")

	if !s.Verify(tok, "note-1") {
		t.Fatal("token valid ditolak")
	}
	if s.Verify(tok, "note-2") {
		t.Fatal("token terikat ke id catatan lain")
	}
}

func TestVerifyRejects(t *testing.T) {
	t.Setenv("WS_TOKEN_SECRET", "secret-a")
	s := NewSigner(time.Minute)
	tok := s.Sign("n")

	t.Setenv("WS_TOKEN_SECRET", "secret-b")
	other := NewSigner(time.Minute)

	expired := NewSigner(-time.Second)
	cases := map[string]string{
		"kosong":             "",
		"tanpa titik":        "abc",
		"tanda tangan salah": tok[:len(tok)-2] + "xx",
		"secret berbeda":     other.Sign("n"),
		"kedaluwarsa":        expired.Sign("n"),
	}
	for name, token := range cases {
		if s.Verify(token, "n") {
			t.Errorf("%s: token seharusnya ditolak", name)
		}
	}
}
