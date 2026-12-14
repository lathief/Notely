package slug

import (
	"crypto/rand"
)

const (
	alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	// maxByte adalah kelipatan terbesar 62 yang <= 256 (62 * 4 = 248) untuk rejection sampling tanpa bias modulo.
	maxByte = 256 - (256 % len(alphabet))
)

// Generate menghasilkan string acak base62 murni (0-9A-Za-z) sepanjang n karakter menggunakan crypto/rand.
func Generate(n int) (string, error) {
	if n <= 0 {
		return "", nil
	}
	out := make([]byte, 0, n)
	buf := make([]byte, n+n/4+1)
	for len(out) < n {
		if _, err := rand.Read(buf); err != nil {
			return "", err
		}
		for _, b := range buf {
			if int(b) >= maxByte {
				continue
			}
			out = append(out, alphabet[int(b)%len(alphabet)])
			if len(out) == n {
				break
			}
		}
	}
	return string(out), nil
}
