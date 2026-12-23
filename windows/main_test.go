package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLocalOnly(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	for host, want := range map[string]int{listenAddr: 200, "pirate.example:18923": 403, "": 403} {
		r := httptest.NewRequest("POST", "/api/connect", nil)
		r.Host = host
		w := httptest.NewRecorder()
		localOnly(ok).ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("Host %q : %d au lieu de %d", host, w.Code, want)
		}
	}
}
