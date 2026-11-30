package wstoken

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Signer membuat token akses WebSocket berumur pendek untuk catatan berpassword.
// Token hanya dikirim ke server melalui query string setelah password terverifikasi.
type Signer struct {
	secret []byte
	ttl    time.Duration
}

func NewSigner(ttl time.Duration) *Signer {
	secret := []byte(os.Getenv("WS_TOKEN_SECRET"))
	if len(secret) == 0 {
		secret = make([]byte, 32)
		if _, err := rand.Read(secret); err != nil {
			panic("wstoken: gagal membuat secret: " + err.Error())
		}
	}
	return &Signer{secret: secret, ttl: ttl}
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
