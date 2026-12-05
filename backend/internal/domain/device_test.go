package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeTag(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"kerja", "kerja", false},
		{"  Kerja  ", "kerja", false},
		{"#Penting", "penting", false},
		{"Rapat  Mingguan", "rapat-mingguan", false},
		{"proyek_2026", "proyek_2026", false},
		{"Ünïcode", "ünïcode", false},
		{"日本語", "日本語", false},
		{strings.Repeat("a", 32), strings.Repeat("a", 32), false},
		{strings.Repeat("é", 32), strings.Repeat("é", 32), false}, // 32 karakter, 64 byte
		{"", "", true},
		{"   ", "", true},
		{"#", "", true},
		{strings.Repeat("a", 33), "", true},
		{"a,b", "", true},
		{"a/b", "", true},
		{"<script>", "", true},
		{"a;DROP", "", true},
		{"emoji😀", "", true},
	}
	for _, c := range cases {
		got, err := NormalizeTag(c.in)
		if c.wantErr {
			if !errors.Is(err, ErrInvalidTag) {
				t.Errorf("%q: want ErrInvalidTag, got %q, %v", c.in, got, err)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("%q: got %q, %v; want %q", c.in, got, err, c.want)
		}
	}
}

func TestSearchTerms(t *testing.T) {
	cases := []struct {
		in      string
		want    []string
		wantErr bool
	}{
		{"rapat", []string{"rapat"}, false},
		{"  rapat   mingguan ", []string{"rapat", "mingguan"}, false},
		{`+rapat -"mingguan" (tim)* @x ~y`, []string{"rapat", "mingguan", "tim"}, false}, // operator jadi pemisah, istilah 1 huruf dibuang
		{"c++ dan go", []string{"dan", "go"}, false},
		{"snake_case-kata", []string{"snake", "case", "kata"}, false},
		{"日本語 テスト", []string{"日本語", "テスト"}, false},
		{"a b c d e f g", nil, true},
		{"", nil, true},
		{"   ", nil, true},
		{`"'%_`, nil, true},
		{"a", nil, true},
		{"satu dua tiga empat lima enam tujuh", []string{"satu", "dua", "tiga", "empat", "lima"}, false},
	}
	for _, c := range cases {
		got, err := SearchTerms(c.in)
		if c.wantErr {
			if !errors.Is(err, ErrQueryTooShort) {
				t.Errorf("%q: want ErrQueryTooShort, got %v, %v", c.in, got, err)
			}
			continue
		}
		if err != nil || strings.Join(got, "|") != strings.Join(c.want, "|") {
			t.Errorf("%q: got %v, %v; want %v", c.in, got, err, c.want)
		}
	}
	long, err := SearchTerms(strings.Repeat("a", 200))
	if err != nil || len([]rune(long[0])) != MaxTermRunes {
		t.Errorf("istilah panjang harus dipotong ke %d karakter: %v, %v", MaxTermRunes, long, err)
	}
}

func TestNormalizeDeviceID(t *testing.T) {
	const valid = "123e4567-e89b-12d3-a456-426614174000"
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{valid, valid, false},
		{"123E4567-E89B-12D3-A456-426614174000", valid, false},
		{"  " + valid + "\n", valid, false},
		{"", "", true},
		{"bukan-uuid", "", true},
		{valid + "0", "", true},
		{"123e4567e89b12d3a456426614174000", "", true}, // tanpa tanda hubung
		{"123e4567-e89b-12d3-a456-42661417400g", "", true},
		{"'; DROP TABLE notes;--", "", true},
	}
	for _, c := range cases {
		got, err := NormalizeDeviceID(c.in)
		if c.wantErr {
			if !errors.Is(err, ErrInvalidDeviceID) {
				t.Errorf("%q: want ErrInvalidDeviceID, got %v", c.in, err)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("%q: got %q, %v; want %q", c.in, got, err, c.want)
		}
	}
}
