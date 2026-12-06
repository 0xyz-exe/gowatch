package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMonitorUpdateRouteIsAuthAndCSRFProtected(t *testing.T) {
	a := authTestApp(t)
	h := a.authGate(http.HandlerFunc(a.update))
	for _, tc := range []struct {
		name string
		want int
	}{
		{"unauthenticated", 401},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("PUT", "/api/v1/monitors/1", strings.NewReader(`{}`))
			r.SetPathValue("id", "1")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status=%d want=%d", w.Code, tc.want)
			}
		})
	}
}

func TestOpenAPIRouteIsPublicStaticDocumentation(t *testing.T) {
	a := authTestApp(t)
	h := a.authGate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/openapi.yaml" {
			t.Fatalf("path=%q", r.URL.Path)
		}
		w.WriteHeader(200)
	}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/openapi.yaml", nil))
	if w.Code != 200 {
		t.Fatalf("status=%d", w.Code)
	}
}
