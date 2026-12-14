package slug

import (
	"regexp"
	"testing"
)

func TestGenerate(t *testing.T) {
	re := regexp.MustCompile(`^[A-Za-z0-9]+$`)
	seen := map[string]bool{}
	for i := 0; i < 200; i++ {
		s, err := Generate(12)
		if err != nil {
			t.Fatal(err)
		}
		if len(s) != 12 || !re.MatchString(s) {
			t.Fatalf("slug tidak valid: %q", s)
		}
		if seen[s] {
			t.Fatalf("slug duplikat: %q", s)
		}
		seen[s] = true
	}
	if empty, err := Generate(0); err != nil || empty != "" {
		t.Fatalf("Generate(0): got %q err=%v", empty, err)
	}
	// Pastikan karakter base62 mencakup digit, huruf besar, dan huruf kecil tanpa bias ekstrim.
	big, err := Generate(620)
	if err != nil || len(big) != 620 || !re.MatchString(big) {
		t.Fatalf("Generate(620) gagal: len=%d err=%v", len(big), err)
	}
	var hasDigit, hasUpper, hasLower bool
	for _, r := range big {
		switch {
		case r >= '0' && r <= '9':
			hasDigit = true
		case r >= 'A' && r <= 'Z':
			hasUpper = true
		case r >= 'a' && r <= 'z':
			hasLower = true
		}
	}
	if !hasDigit || !hasUpper || !hasLower {
		t.Fatalf("karakter base62 tidak merata: digit=%v upper=%v lower=%v", hasDigit, hasUpper, hasLower)
	}
}
