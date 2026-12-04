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
}
