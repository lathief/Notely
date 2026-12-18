package wstoken

import (
	"errors"
	"strings"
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

	h1, h2 := "$2a$10$hashpertama", "$2a$10$hashkedua"
	vTok := s.SignForVersion("note-1", PasswordVersion(&h1))
	if !s.VerifyForVersion(vTok, "note-1", PasswordVersion(&h1)) {
		t.Fatal("token versi password yang cocok harus lolos")
	}
	if s.VerifyForVersion(vTok, "note-1", PasswordVersion(&h2)) {
		t.Fatal("token lama harus langsung batal setelah password berubah")
	}
	if s.VerifyForVersion(vTok, "note-1", "") {
		t.Fatal("token lama harus batal bila password dihapus")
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

func TestNewSignerFromEnvFailClosed(t *testing.T) {
	validSecret := strings.Repeat("a", MinSecretBytes)

	tests := []struct {
		name    string
		appEnv  string
		secret  string
		wantErr bool
	}{
		{"prod kosong", "production", "", true},
		{"prod terlalu pendek", "production", "pendek-sekali", true},
		{"prod nilai default", "production", InsecureDefaultSecret, true},
		{"staging kosong", "staging", "", true},
		{"prod valid 32 byte", "production", validSecret, false},
		{"dev kosong pakai acak", "development", "", false},
		{"env kosong pakai acak", "", "", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("APP_ENV", tc.appEnv)
			t.Setenv("WS_TOKEN_SECRET", tc.secret)
			s, err := NewSignerFromEnv(time.Minute)
			if tc.wantErr {
				if !errors.Is(err, ErrInsecureSecret) {
					t.Fatalf("want ErrInsecureSecret, got err=%v signer=%v", err, s)
				}
				return
			}
			if err != nil || s == nil {
				t.Fatalf("unexpected error: err=%v signer=%v", err, s)
			}
		})
	}
}
