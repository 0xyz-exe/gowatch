package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

func TestCheckHTTPWithResolver(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/redirect":
			http.Redirect(w, r, "/ok", http.StatusFound)
		case "/missing":
			w.WriteHeader(http.StatusNotFound)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer server.Close()

	resolver := func(_ context.Context, host string) ([]netip.Addr, error) {
		if host != "127.0.0.1" {
			t.Fatalf("unexpected destination host %q", host)
		}
		return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
	}

	for _, tc := range []struct {
		name       string
		path       string
		wantStatus int
		wantOK     bool
	}{
		{"success", "/ok", http.StatusNoContent, true},
		{"redirect", "/redirect", http.StatusNoContent, true},
		{"client error", "/missing", http.StatusNotFound, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, errMsg, ok := checkHTTPWithResolver(context.Background(), server.URL+tc.path, resolver)
			if status != tc.wantStatus || ok != tc.wantOK || errMsg != "" {
				t.Fatalf("got status=%d error=%q ok=%v; want status=%d ok=%v", status, errMsg, ok, tc.wantStatus, tc.wantOK)
			}
		})
	}

	for _, target := range []string{"file:///etc/passwd", "http://user:pass@example.com/", "http://"} {
		if status, errMsg, ok := checkHTTPWithResolver(context.Background(), target, resolver); status != 0 || errMsg != "invalid destination" || ok {
			t.Errorf("target %q: got status=%d error=%q ok=%v", target, status, errMsg, ok)
		}
	}
}
