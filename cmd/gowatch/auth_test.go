package main

import (
	"context"
	"crypto/tls"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func authTestApp(t *testing.T) *App {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`CREATE TABLE administrators(id INTEGER PRIMARY KEY,username TEXT UNIQUE,password_hash TEXT); CREATE TABLE sessions(id INTEGER PRIMARY KEY,token_hash TEXT UNIQUE,csrf_hash TEXT NOT NULL,expires_at INTEGER NOT NULL);`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return &App{db: db}
}

func TestAdminSetupOnceAndLoginSession(t *testing.T) {
	a := authTestApp(t)
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{"username":"operator","password":"a long secure password"}`))
	req = req.WithContext(context.Background())
	w := httptest.NewRecorder()
	a.setupAdmin(w, req)
	if w.Code != 200 {
		t.Fatalf("setup status=%d body=%s", w.Code, w.Body.String())
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 2 || cookies[0].Name != "gowatch_session" || !cookies[0].HttpOnly || cookies[1].Name != "gowatch_csrf" {
		t.Fatalf("unexpected session cookies: %#v", cookies)
	}
	sessionReq := httptest.NewRequest("GET", "/", nil).WithContext(context.Background())
	sessionReq.AddCookie(cookies[0])
	if !a.validSession(sessionReq) {
		t.Fatal("issued session was not valid")
	}
	var storedToken string
	if err := a.db.QueryRow("SELECT token_hash FROM sessions").Scan(&storedToken); err != nil || storedToken == cookies[0].Value {
		t.Fatal("raw session token was stored")
	}
	if _, err := a.db.Exec("UPDATE sessions SET expires_at=?", time.Now().Add(-time.Minute).Unix()); err != nil {
		t.Fatal(err)
	}
	if a.validSession(sessionReq) {
		t.Fatal("expired session remained valid")
	}
	if _, err := a.db.Exec("UPDATE sessions SET expires_at=?", time.Now().Add(time.Hour).Unix()); err != nil {
		t.Fatal(err)
	}
	logout := httptest.NewRecorder()
	a.logout(logout, sessionReq)
	if a.validSession(sessionReq) {
		t.Fatal("logout did not revoke session")
	}
	if len(logout.Result().Cookies()) != 2 || logout.Code != http.StatusNoContent {
		t.Fatal("logout did not clear cookies")
	}
	setupResponse := httptest.NewRecorder()
	a.authStatus(setupResponse, httptest.NewRequest("GET", "/", nil))
	if !strings.Contains(setupResponse.Body.String(), `"setup_required":false`) {
		t.Fatalf("unexpected auth status: %s", setupResponse.Body.String())
	}
	_ = context.Background
	req2 := httptest.NewRequest("POST", "/", strings.NewReader(`{"username":"operator","password":"a long secure password"}`))
	w2 := httptest.NewRecorder()
	a.setupAdmin(w2, req2)
	if w2.Code != 409 {
		t.Fatalf("second setup status=%d", w2.Code)
	}
	login := httptest.NewRequest("POST", "/", strings.NewReader(`{"username":"operator","password":"a long secure password"}`))
	wl := httptest.NewRecorder()
	a.login(wl, login)
	if wl.Code != 200 {
		t.Fatalf("login status=%d", wl.Code)
	}
	bad := httptest.NewRequest("POST", "/", strings.NewReader(`{"username":"operator","password":"wrong password"}`))
	wb := httptest.NewRecorder()
	a.login(wb, bad)
	if wb.Code != 401 {
		t.Fatalf("invalid login status=%d", wb.Code)
	}
}

func TestSameOriginRejectsDNSRebindingAndAcceptsExplicitLoopback(t *testing.T) {
	for _, tc := range []struct {
		name, host, origin string
		tls, want          bool
	}{
		{"IPv4 loopback", "127.0.0.1:8080", "http://127.0.0.1:8080", false, true},
		{"IPv6 loopback", "[::1]:8080", "http://[::1]:8080", false, true},
		{"HTTPS request", "127.0.0.1:8080", "https://127.0.0.1:8080", true, true},
		{"DNS rebinding host", "attacker.example:8080", "http://attacker.example:8080", false, false},
		{"wildcard bind host", "0.0.0.0:8080", "http://0.0.0.0:8080", false, false},
		{"mismatched origin", "127.0.0.1:8080", "http://attacker.example:8080", false, false},
		{"scheme mismatch", "127.0.0.1:8080", "https://127.0.0.1:8080", false, false},
		{"missing port", "127.0.0.1", "http://127.0.0.1", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "http://"+tc.host+"/", nil)
			if tc.tls {
				r.TLS = &tls.ConnectionState{}
			}
			r.Host = tc.host
			r.Header.Set("Origin", tc.origin)
			if got := sameOrigin(r); got != tc.want {
				t.Fatalf("sameOrigin(host=%q, origin=%q)=%v want %v", tc.host, tc.origin, got, tc.want)
			}
		})
	}
}

func TestAuthMalformedSetupAndLoginInputs(t *testing.T) {
	a := authTestApp(t)
	for _, body := range []string{"not-json", `{"username":"x","password":"short"}`, `{"username":" operator","password":"long enough password"}`, `{"username":"operator","password":"long enough password","extra":true}`} {
		r := httptest.NewRequest(http.MethodPost, "/api/v1/auth/setup", strings.NewReader(body))
		w := httptest.NewRecorder()
		a.setupAdmin(w, r)
		if w.Code != http.StatusBadRequest {
			t.Errorf("setup body %q: status=%d body=%s", body, w.Code, w.Body.String())
		}
	}
	for _, body := range []string{"not-json", strings.Repeat("x", 73), `{"username":"operator","password":"long enough password","unknown":true}`} {
		r := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(body))
		w := httptest.NewRecorder()
		a.login(w, r)
		if w.Code != http.StatusBadRequest {
			t.Errorf("login body %q: status=%d body=%s", body, w.Code, w.Body.String())
		}
	}
	status := httptest.NewRecorder()
	a.authStatus(status, httptest.NewRequest(http.MethodGet, "/api/v1/auth/status", nil))
	if status.Code != http.StatusOK || !strings.Contains(status.Body.String(), `"setup_required":true`) {
		t.Fatalf("initial auth status=%d body=%s", status.Code, status.Body.String())
	}
}

func TestLoginRateLimit(t *testing.T) {
	a := authTestApp(t)
	for i := 0; i < 5; i++ {
		if !a.allowLogin("127.0.0.1:1234", false) {
			t.Fatalf("attempt %d prematurely limited", i+1)
		}
	}
	if a.allowLogin("127.0.0.1:1234", false) {
		t.Fatal("sixth attempt was not limited")
	}
	if !a.allowLogin("127.0.0.2:1234", false) {
		t.Fatal("rate limit was not isolated by client IP")
	}
	if !a.allowLogin("127.0.0.1:1234", true) || !a.allowLogin("127.0.0.1:1234", false) {
		t.Fatal("successful authentication did not reset counter")
	}
}

func TestAuthGateRejectsMissingSessionAndCSRF(t *testing.T) {
	a := authTestApp(t)
	called := false
	h := a.authGate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true; w.WriteHeader(204) }))
	unauth := httptest.NewRecorder()
	h.ServeHTTP(unauth, httptest.NewRequest("POST", "/api/v1/monitors", nil))
	if unauth.Code != 401 || called {
		t.Fatalf("unauth status=%d called=%v", unauth.Code, called)
	}
	csrf := "csrf-example"
	session := "session-example"
	if _, err := a.db.Exec("INSERT INTO administrators(username,password_hash) VALUES('admin','unused'); INSERT INTO sessions(token_hash,csrf_hash,expires_at) VALUES(?,?,?)", tokenHash(session), tokenHash(csrf), time.Now().Add(time.Hour).Unix()); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/api/v1/monitors", nil)
	req.Host = "127.0.0.1:8080"
	req.Header.Set("Origin", "http://127.0.0.1:8080")
	req.AddCookie(&http.Cookie{Name: "gowatch_session", Value: session})
	req.AddCookie(&http.Cookie{Name: "gowatch_csrf", Value: csrf})
	blocked := httptest.NewRecorder()
	h.ServeHTTP(blocked, req)
	if blocked.Code != 403 || called {
		t.Fatalf("missing csrf status=%d called=%v", blocked.Code, called)
	}
	req.Header.Set("X-CSRF-Token", csrf)
	req.Header.Set("Origin", "https://evil.example")
	foreign := httptest.NewRecorder()
	h.ServeHTTP(foreign, req)
	if foreign.Code != 403 || called {
		t.Fatalf("foreign origin status=%d called=%v", foreign.Code, called)
	}
	req.Header.Set("Origin", "http://127.0.0.1:8080")
	valid := httptest.NewRecorder()
	h.ServeHTTP(valid, req)
	if valid.Code != 204 || !called {
		t.Fatalf("valid request status=%d called=%v", valid.Code, called)
	}
}
