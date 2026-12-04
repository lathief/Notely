package http

import "testing"

func TestOriginAllowed(t *testing.T) {
	cases := []struct {
		name    string
		origin  string
		host    string
		allowed []string
		want    bool
	}{
		{"tanpa origin (klien non-browser)", "", "app.test", nil, true},
		{"origin sama host", "http://app.test:3000", "app.test:3000", nil, true},
		{"host sama, huruf beda", "http://APP.test", "app.test", nil, true},
		{"origin asing ditolak", "http://evil.example", "app.test", nil, false},
		{"port beda ditolak", "http://app.test:1", "app.test:3000", nil, false},
		{"origin ada di daftar", "https://notely.example", "api.internal", []string{"https://notely.example"}, true},
		{"daftar bukan wildcard", "http://evil.example", "api.internal", []string{"https://notely.example"}, false},
		{"wildcard", "http://apa.saja", "api.internal", []string{"*"}, true},
		{"origin tak valid", "://bad", "app.test", nil, false},
	}
	for _, c := range cases {
		if got := originAllowed(c.origin, c.host, c.allowed); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
