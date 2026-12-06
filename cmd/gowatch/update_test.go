package main

import (
	"context"
	"errors"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

func TestUpdateMonitorValidatesAndPersists(t *testing.T) {
	a := monitorTestApp(t)
	a.resolver = func(_ context.Context, host string) ([]netip.Addr, error) {
		if host == "127.0.0.1" {
			return nil, errors.New("private destination blocked")
		}
		return []netip.Addr{netip.MustParseAddr("8.8.8.8")}, nil
	}
	for _, tc := range []struct {
		id, body string
		want     int
	}{
		{"invalid", `{"name":"Changed","target":"https://example.org","type":"http"}`, 400},
		{"1", `{"name":"Changed","target":"http://127.0.0.1","type":"http"}`, 400},
		{"1", `{"name":"Changed","target":"https://user:pass@example.org","type":"http"}`, 400},
		{"1", `{"name":"Changed","target":"example.org:8080","type":"tcp"}`, 200},
		{"99", `{"name":"Changed","target":"example.org:8080","type":"tcp"}`, 404},
	} {
		t.Run(tc.id+"/"+tc.body, func(t *testing.T) {
			r := httptest.NewRequest("PUT", "/api/v1/monitors/"+tc.id, strings.NewReader(tc.body))
			r.SetPathValue("id", tc.id)
			w := httptest.NewRecorder()
			a.update(w, r)
			if w.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", w.Code, tc.want, w.Body.String())
			}
		})
	}
	var name, target, status string
	if err := a.db.QueryRow("SELECT name,target,status FROM monitors WHERE id=1").Scan(&name, &target, &status); err != nil {
		t.Fatal(err)
	}
	if name != "Changed" || target != "example.org:8080" || status != "PENDING" {
		t.Fatalf("persisted name=%q target=%q status=%q", name, target, status)
	}
}
