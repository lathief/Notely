package wstoken

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	MinSecretBytes        = 32
	InsecureDefaultSecret = "dev-only-ganti-di-produksi"
)

var ErrInsecureSecret = errors.New("WS_TOKEN_SECRET wajib diisi minimal 32 byte dan bukan nilai default pada mode non-development")

// ValidateSecret memeriksa kelayakan WS_TOKEN_SECRET. Pada mode non-development (mis. APP_ENV=production),
// secret kosong, kurang dari 32 byte, atau sama dengan nilai default contoh akan ditolak (fail-closed).
func ValidateSecret(appEnv, secret string) error {
	env := strings.ToLower(strings.TrimSpace(appEnv))
	switch env {
	case "", "dev", "development", "local", "test":
		return nil
	}
	trimmed := strings.TrimSpace(secret)
	if len(trimmed) < MinSecretBytes || trimmed == InsecureDefaultSecret {
		return ErrInsecureSecret
	}
	return nil
}

// Signer membuat token akses WebSocket berumur pendek untuk catatan berpassword.
// Token hanya dikirim ke server melalui query string setelah password terverifikasi.
type Signer struct {
	secret []byte
	ttl    time.Duration
}

func NewSignerFromEnv(ttl time.Duration) (*Signer, error) {
	return NewSignerWithConfig(ttl, os.Getenv("APP_ENV"), os.Getenv("WS_TOKEN_SECRET"))
}

func NewSignerWithConfig(ttl time.Duration, appEnv, rawSecret string) (*Signer, error) {
	if err := ValidateSecret(appEnv, rawSecret); err != nil {
		return nil, err
	}
	secret := []byte(rawSecret)
	if len(secret) == 0 {
		secret = make([]byte, MinSecretBytes)
		if _, err := rand.Read(secret); err != nil {
			return nil, fmt.Errorf("wstoken: gagal membuat secret: %w", err)
		}
	}
	return &Signer{secret: secret, ttl: ttl}, nil
}

func NewSigner(ttl time.Duration) *Signer {
	s, err := NewSignerWithConfig(ttl, "", os.Getenv("WS_TOKEN_SECRET"))
	if err != nil {
		panic(err)
	}
	return s
}

func (s *Signer) Sign(noteID string) string {
	payload := fmt.Sprintf("%s:%d:%d", noteID, time.Now().Add(s.ttl).Unix(), time.Now().UnixNano())
	encoded := base64.RawURLEncoding.EncodeToString([]byte(payload))
	return encoded + "." + s.mac(encoded)
}

func (s *Signer) Verify(token, noteID string) bool {
	encoded, sig, ok := strings.Cut(token, ".")
	if !ok || encoded == "" || sig == "" {
		return false
	}
	if !hmac.Equal([]byte(sig), []byte(s.mac(encoded))) {
		return false
	}

	raw, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return false
	}
	parts := strings.Split(string(raw), ":")
	if len(parts) != 3 || parts[0] != noteID {
		return false
	}
	exp, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return false
	}
	return true
}

func (s *Signer) mac(payload string) string {
	h := hmac.New(sha256.New, s.secret)
	h.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}
