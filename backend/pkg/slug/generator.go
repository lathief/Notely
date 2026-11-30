package slug

import (
	"crypto/rand"
	"encoding/base64"
	"strings"
)

// Generate menghasilkan string acak URL-safe sepanjang n karakter
func Generate(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	encoded := base64.URLEncoding.EncodeToString(b)
	encoded = strings.NewReplacer("-", "x", "_", "y", "=", "").Replace(encoded)
	if len(encoded) > n {
		return encoded[:n], nil
	}
	return encoded, nil
}
