package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"testing"
	"time"

	"database/sql"
)

func TestLoopbackBindRequired(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:8080", "[::1]:8080"} {
		if err := validateLoopbackBind(addr); err != nil {
			t.Errorf("loopback bind %q rejected: %v", addr, err)
		}
	}
	for _, addr := range []string{"0.0.0.0:8080", "192.168.1.2:8080", "localhost:8080", "bad"} {
		if err := validateLoopbackBind(addr); err == nil {
			t.Errorf("unsafe bind %q accepted", addr)
		}
	}
}

func TestPublicIPPolicy(t *testing.T) {
	cases := []struct {
		ip   string
		want bool
	}{
		{"8.8.8.8", true}, {"2001:4860:4860::8888", true},
		{"127.0.0.1", false}, {"10.1.2.3", false}, {"169.254.169.254", false},
		{"::1", false}, {"::ffff:127.0.0.1", false}, {"224.0.0.1", false}, {"0.0.0.0", false},
	}
	for _, tc := range cases {
		t.Run(tc.ip, func(t *testing.T) {
			got := publicIP(netip.MustParseAddr(tc.ip))
			if got != tc.want {
				t.Fatalf("publicIP(%s)=%v want %v", tc.ip, got, tc.want)
			}
		})
	}
}

func TestResolvePublicBlocksLiteralPrivateAddresses(t *testing.T) {
	for _, host := range []string{"127.0.0.1", "169.254.169.254", "::1"} {
		if _, err := resolvePublic(context.Background(), host); err == nil {
			t.Errorf("resolvePublic(%q) unexpectedly allowed", host)
		}
	}
}

func TestSafeDialRejectsInvalidAndBlockedDestination(t *testing.T) {
	resolver := func(_ context.Context, host string) ([]netip.Addr, error) {
		if host == "blocked.example" {
			return nil, errors.New("blocked")
		}
		return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
	}
	for _, addr := range []string{"malformed", "blocked.example:443"} {
		if conn, err := safeDialWithResolver(context.Background(), addr, resolver); err == nil {
			conn.Close()
			t.Errorf("safeDial accepted %q", addr)
		}
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	port := strings.TrimPrefix(listener.Addr().String(), "127.0.0.1:")
	conn, err := safeDialWithResolver(context.Background(), "allowed.example:"+port, resolver)
	if err != nil {
		t.Fatalf("safeDial rejected controlled local fixture: %v", err)
	}
	conn.Close()
}

func TestHTTPCheckerUsesControlledFixture(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	defer server.Close()
	addr := strings.TrimPrefix(server.URL, "http://")
	resolver := func(_ context.Context, host string) ([]netip.Addr, error) {
		if host != "127.0.0.1" {
			return nil, errors.New("unexpected host")
		}
		return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
	}
	code, message, ok := checkHTTPWithResolver(context.Background(), server.URL, resolver)
	if !ok || code != http.StatusNoContent || message != "" {
		t.Fatalf("checkHTTP(%s) = %d %q %v", addr, code, message, ok)
	}
}

func TestCreateMonitorValidationAndPersistence(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(`CREATE TABLE monitors(id INTEGER PRIMARY KEY,name TEXT,target TEXT,type TEXT,interval_seconds INTEGER,timeout_seconds INTEGER,enabled INTEGER DEFAULT 1,status TEXT DEFAULT 'PENDING',created_at TEXT DEFAULT CURRENT_TIMESTAMP);`); err != nil {
		t.Fatal(err)
	}
	a := &App{db: db, resolver: func(_ context.Context, host string) ([]netip.Addr, error) {
		ip := netip.MustParseAddr("203.0.113.7")
		if host == "127.0.0.1" {
			return nil, errors.New("private destination blocked")
		}
		return []netip.Addr{ip}, nil
	}}
	for _, body := range []string{
		`{"name":"bad","target":"http://127.0.0.1","type":"http"}`,
		`{"name":"bad","target":"https://user:secret@example.org","type":"http"}`,
		`{"name":"bad","target":"file:///etc/passwd","type":"http"}`,
		`{"name":"bad","target":"example.org","type":"tcp","extra":true}`,
	} {
		r := httptest.NewRequest("POST", "/api/v1/monitors", strings.NewReader(body))
		w := httptest.NewRecorder()
		a.create(w, r)
		if w.Code < 400 {
			t.Errorf("accepted invalid request %s: status %d", body, w.Code)
		}
	}
	r := httptest.NewRequest("POST", "/api/v1/monitors", strings.NewReader(`{"name":"Docs","target":"https://example.org","type":"http"}`))
	w := httptest.NewRecorder()
	a.create(w, r)
	if w.Code != 201 {
		t.Fatalf("valid create status=%d body=%s", w.Code, w.Body.String())
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM monitors").Scan(&count); err != nil || count != 1 {
		t.Fatalf("persisted monitor count=%d err=%v", count, err)
	}
}

func monitorTestApp(t *testing.T) *App {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`CREATE TABLE monitors(id INTEGER PRIMARY KEY,name TEXT NOT NULL,target TEXT NOT NULL,type TEXT NOT NULL,interval_seconds INTEGER NOT NULL,timeout_seconds INTEGER NOT NULL,enabled INTEGER NOT NULL DEFAULT 1,status TEXT NOT NULL DEFAULT 'PENDING',created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP); CREATE TABLE checks(id INTEGER PRIMARY KEY,monitor_id INTEGER NOT NULL,checked_at TEXT NOT NULL,ok INTEGER NOT NULL,latency_ms INTEGER NOT NULL,status_code INTEGER NOT NULL DEFAULT 0,error TEXT NOT NULL DEFAULT ''); INSERT INTO monitors(id,name,target,type,interval_seconds,timeout_seconds,enabled,status) VALUES(1,'Alpha','example.org','tcp',60,5,1,'UP'),(2,'Beta','example.net','http',120,5,0,'PAUSED'); INSERT INTO checks(id,monitor_id,checked_at,ok,latency_ms,status_code,error) VALUES(1,1,'2026-12-01T00:00:00Z',1,8,204,'');`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return &App{db: db}
}

func TestMonitorReadDeleteAndDashboardHandlers(t *testing.T) {
	a := monitorTestApp(t)
	for _, tc := range []struct {
		name         string
		handler      func(http.ResponseWriter, *http.Request)
		method, path string
		want         int
	}{
		{"list", a.list, "GET", "/api/v1/monitors", 200},
		{"get", a.get, "GET", "/api/v1/monitors/1", 200},
		{"get bad ID", a.get, "GET", "/api/v1/monitors/nope", 400},
		{"get missing", a.get, "GET", "/api/v1/monitors/3", 404},
		{"checks", a.checks, "GET", "/api/v1/monitors/1/checks", 200},
		{"dashboard", a.dashboard, "GET", "/api/v1/dashboard", 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, tc.path, nil)
			if tc.name != "list" && tc.name != "dashboard" {
				r.SetPathValue("id", strings.TrimSuffix(strings.TrimPrefix(tc.path, "/api/v1/monitors/"), "/checks"))
			}
			w := httptest.NewRecorder()
			tc.handler(w, r)
			if w.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", w.Code, tc.want, w.Body.String())
			}
			if tc.name == "list" && (!strings.Contains(w.Body.String(), `"name":"Alpha"`) || !strings.Contains(w.Body.String(), `"enabled":false`)) {
				t.Fatalf("unexpected list: %s", w.Body.String())
			}
			if tc.name == "checks" && (!strings.Contains(w.Body.String(), `"ok":true`) || !strings.Contains(w.Body.String(), `"latency_ms":8`)) {
				t.Fatalf("unexpected checks: %s", w.Body.String())
			}
			if tc.name == "dashboard" && (!strings.Contains(w.Body.String(), `"total":2`) || !strings.Contains(w.Body.String(), `"up":1`)) {
				t.Fatalf("unexpected dashboard: %s", w.Body.String())
			}
		})
	}
	for _, tc := range []struct {
		id   string
		want int
	}{{"bad", 400}, {"3", 404}, {"1", 204}} {
		r := httptest.NewRequest("DELETE", "/", nil)
		r.SetPathValue("id", tc.id)
		w := httptest.NewRecorder()
		a.delete(w, r)
		if w.Code != tc.want {
			t.Errorf("delete id=%s status=%d want=%d", tc.id, w.Code, tc.want)
		}
	}
	var remaining int
	if err := a.db.QueryRow("SELECT COUNT(*) FROM monitors WHERE id=1").Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("delete not persisted: count=%d err=%v", remaining, err)
	}
}

func TestSchedulerLogsWhenQueueIsFull(t *testing.T) {
	a := monitorTestApp(t)
	a.jobs = make(chan int64, 1)
	a.jobs <- 99
	a.ctx, a.cancel = context.WithCancel(context.Background())
	defer a.cancel()
	var logs strings.Builder
	a.log = slog.New(slog.NewJSONHandler(&logs, nil))
	done := make(chan struct{})
	go func() { a.scheduler(); close(done) }()
	select {
	case <-time.After(5*time.Second + time.Second):
	case <-done:
		t.Fatal("scheduler stopped before first tick")
	}
	a.cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("scheduler did not stop after cancellation")
	}
	if !strings.Contains(logs.String(), "scheduler queue full") {
		t.Fatalf("expected queue saturation warning, got %s", logs.String())
	}
}

func TestSecureHeaders(t *testing.T) {
	h := secureHeaders(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	for key, want := range map[string]string{"X-Content-Type-Options": "nosniff", "X-Frame-Options": "DENY", "Referrer-Policy": "no-referrer"} {
		if got := w.Header().Get(key); got != want {
			t.Errorf("%s=%q want=%q", key, got, want)
		}
	}
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "default-src 'self'") {
		t.Errorf("CSP missing restrictive default: %q", w.Header().Get("Content-Security-Policy"))
	}
}

func TestPauseResumeReturnNotFoundAndRejectInvalidIDs(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE monitors(id INTEGER PRIMARY KEY,enabled INTEGER,status TEXT); INSERT INTO monitors VALUES(1,1,'UP');`); err != nil {
		t.Fatal(err)
	}
	a := &App{db: db}
	for _, action := range []func(http.ResponseWriter, *http.Request){a.pause, a.resume} {
		for _, tc := range []struct {
			id   string
			want int
		}{{"bad", 400}, {"42", 404}, {"1", 200}} {
			r := httptest.NewRequest("POST", "/", nil)
			r.SetPathValue("id", tc.id)
			w := httptest.NewRecorder()
			action(w, r)
			if w.Code != tc.want {
				t.Errorf("id %q status=%d want %d", tc.id, w.Code, tc.want)
			}
		}
	}
}

func TestManualCheckRejectsMissingPausedAndInvalidMonitor(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE monitors(id INTEGER PRIMARY KEY,enabled INTEGER); INSERT INTO monitors VALUES(1,1); INSERT INTO monitors VALUES(2,0);`); err != nil {
		t.Fatal(err)
	}
	a := &App{db: db, jobs: make(chan int64, 1)}
	for _, tc := range []struct {
		id   string
		want int
	}{{"bad", 400}, {"3", 404}, {"2", 409}, {"1", 202}} {
		r := httptest.NewRequest("POST", "/", nil)
		r.SetPathValue("id", tc.id)
		w := httptest.NewRecorder()
		a.manual(w, r)
		if w.Code != tc.want {
			t.Errorf("id %q status=%d want %d", tc.id, w.Code, tc.want)
		}
	}
}

func TestInFlightCheckDoesNotOverwritePause(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`CREATE TABLE monitors(id INTEGER PRIMARY KEY,name TEXT,target TEXT,type TEXT,interval_seconds INTEGER,timeout_seconds INTEGER,enabled INTEGER DEFAULT 1,status TEXT DEFAULT 'PENDING',created_at TEXT DEFAULT CURRENT_TIMESTAMP); CREATE TABLE checks(id INTEGER PRIMARY KEY,monitor_id INTEGER,checked_at TEXT,ok INTEGER,latency_ms INTEGER,status_code INTEGER,error TEXT);`); err != nil {
		t.Fatal(err)
	}
	started, release := make(chan struct{}), make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { close(started); <-release; w.WriteHeader(http.StatusOK) }))
	defer server.Close()
	if _, err := db.Exec("INSERT INTO monitors(id,name,target,type,interval_seconds,timeout_seconds,enabled,status) VALUES(1,'test',?,'http',60,5,1,'PENDING')", server.URL); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a := &App{db: db, ctx: ctx, resolver: func(context.Context, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
	}}
	done := make(chan struct{})
	go func() { a.run(1); close(done) }()
	<-started
	if _, err := db.Exec("UPDATE monitors SET enabled=0,status='PAUSED' WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	close(release)
	<-done
	var status string
	if err := db.QueryRow("SELECT status FROM monitors WHERE id=1").Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "PAUSED" {
		t.Fatalf("in-flight check overwrote pause: status=%q", status)
	}
}

func TestHTTPCheckerRevalidatesRedirectDestination(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://metadata.invalid/latest/meta-data/", http.StatusFound)
	}))
	defer server.Close()
	resolver := func(_ context.Context, host string) ([]netip.Addr, error) {
		if host != "127.0.0.1" {
			return nil, errors.New("private destination blocked")
		}
		return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
	}
	_, _, ok := checkHTTPWithResolver(context.Background(), server.URL, resolver)
	if ok {
		t.Fatal("redirect to blocked host succeeded")
	}
}

func TestRedirectPolicy(t *testing.T) {
	resolver := func(_ context.Context, host string) ([]netip.Addr, error) {
		if host != "good.example" {
			return nil, errors.New("blocked host")
		}
		return []netip.Addr{netip.MustParseAddr("8.8.8.8")}, nil
	}
	ctx := context.Background()
	from := httptest.NewRequest("GET", "https://good.example/", nil)
	for _, tc := range []struct {
		name, target string
		via          []*http.Request
		wantErr      bool
	}{
		{"safe HTTPS", "https://good.example/path", []*http.Request{from}, false},
		{"downgrade", "http://good.example/path", []*http.Request{from}, true},
		{"blocked host", "https://bad.example/", []*http.Request{from}, true},
		{"credentials", "https://user:pass@good.example/", []*http.Request{from}, true},
		{"scheme", "file:///etc/passwd", []*http.Request{from}, true},
		{"limit", "https://good.example/", []*http.Request{from, from, from}, true},
		{"missing origin", "https://good.example/", nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u, err := url.Parse(tc.target)
			if err != nil {
				t.Fatal(err)
			}
			req := &http.Request{URL: u}
			err = validateRedirect(ctx, req, tc.via, resolver)
			if (err != nil) != tc.wantErr {
				t.Fatalf("error=%v wantErr=%v", err, tc.wantErr)
			}
		})
	}
}

func TestDecodeRejectsTrailingJSONAndOversizedBody(t *testing.T) {
	for name, body := range map[string]string{"trailing": `{"name":"a"} {"name":"b"}`, "oversized": `{"value":"` + strings.Repeat("x", 17<<10) + `"}`} {
		t.Run(name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/", strings.NewReader(body))
			w := httptest.NewRecorder()
			var got map[string]string
			if err := decode(w, r, &got); err == nil {
				t.Fatal("invalid JSON body accepted")
			}
		})
	}
}

func TestPublicIPRejectsSpecialRanges(t *testing.T) {
	for _, ip := range []string{"0.1.2.3", "100.64.0.1", "192.0.0.8", "198.18.0.1", "203.0.113.2", "240.0.0.1", "2001:db8::1"} {
		if publicIP(netip.MustParseAddr(ip)) {
			t.Errorf("special-purpose IP %s allowed", ip)
		}
	}
}
