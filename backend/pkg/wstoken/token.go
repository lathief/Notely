package wstoken

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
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

// PasswordVersion menurunkan sidik jari pendek (12 hex SHA-256) dari hash password catatan
// agar ws_token otomatis tidak berlaku bila password diubah atau dihapus, tanpa membocorkan hash bcrypt.
func PasswordVersion(passwordHash *string) string {
	if passwordHash == nil || *passwordHash == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(*passwordHash))
	return hex.EncodeToString(sum[:6])
}

func (s *Signer) Sign(noteID string) string {
	return s.SignForVersion(noteID, "")
}

func (s *Signer) SignForVersion(noteID, pwVersion string) string {
	payload := fmt.Sprintf("%s:%s:%d:%d", noteID, pwVersion, time.Now().Add(s.ttl).Unix(), time.Now().UnixNano())
	encoded := base64.RawURLEncoding.EncodeToString([]byte(payload))
	return encoded + "." + s.mac(encoded)
}

func (s *Signer) Verify(token, noteID string) bool {
	return s.VerifyForVersion(token, noteID, "")
}

func (s *Signer) VerifyForVersion(token, noteID, pwVersion string) bool {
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
	if len(parts) != 4 || parts[0] != noteID || parts[1] != pwVersion {
		return false
	}
	exp, err := strconv.ParseInt(parts[2], 10, 64)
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
