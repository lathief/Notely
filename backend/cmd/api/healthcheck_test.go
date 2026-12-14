package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestRunHealthcheck(t *testing.T) {
	okSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer okSrv.Close()

	u, err := url.Parse(okSrv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if code := runHealthcheck(u.Port()); code != 0 {
		t.Fatalf("server sehat harus mengembalikan exit 0, got %d", code)
	}

	failSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer failSrv.Close()

	fu, _ := url.Parse(failSrv.URL)
	if code := runHealthcheck(fu.Port()); code == 0 {
		t.Fatal("server 503 harus mengembalikan exit != 0")
	}
}
