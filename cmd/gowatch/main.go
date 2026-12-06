package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	_ "modernc.org/sqlite"
)

type Monitor struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Target   string `json:"target"`
	Type     string `json:"type"`
	Interval int    `json:"interval_seconds"`
	Timeout  int    `json:"timeout_seconds"`
	Enabled  bool   `json:"enabled"`
	Status   string `json:"status"`
	Created  string `json:"created_at"`
}
type Result struct {
	ID         int64  `json:"id"`
	MonitorID  int64  `json:"monitor_id"`
	CheckedAt  string `json:"checked_at"`
	OK         bool   `json:"ok"`
	LatencyMS  int64  `json:"latency_ms"`
	StatusCode int    `json:"status_code,omitempty"`
	Error      string `json:"error,omitempty"`
}
type App struct {
	db            *sql.DB
	log           *slog.Logger
	jobs          chan int64
	ctx           context.Context
	cancel        context.CancelFunc
	active        sync.Map
	loginMu       sync.Mutex
	loginAttempts map[string]loginAttempt
	wg            sync.WaitGroup
	resolver      func(context.Context, string) ([]netip.Addr, error)
}

func (a *App) resolve(ctx context.Context, host string) ([]netip.Addr, error) {
	if a.resolver != nil {
		return a.resolver(ctx, host)
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		return a.authorizeIPs([]netip.Addr{ip})
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil || len(ips) == 0 {
		return nil, errors.New("DNS lookup failed")
	}
	return a.authorizeIPs(ips)
}

func (a *App) authorizeIPs(ips []netip.Addr) ([]netip.Addr, error) {
	for _, ip := range ips {
		ip = ip.Unmap()
		// Never permit link-local (including cloud metadata), loopback, multicast,
		// or unspecified destinations—even when an administrator enables a CIDR.
		if !ip.IsValid() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
			return nil, errors.New("sensitive destination blocked")
		}
		if publicIP(ip) {
			continue
		}
		allowed := false
		for _, raw := range strings.Split(env("GOWATCH_ALLOWED_CIDRS", ""), ",") {
			prefix, err := netip.ParsePrefix(strings.TrimSpace(raw))
			if err == nil && prefix.Contains(ip.Unmap()) {
				allowed = true
				break
			}
		}
		if !allowed {
			return nil, errors.New("private destination blocked")
		}
	}
	return ips, nil
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	path := env("GOWATCH_DATABASE_PATH", "./data/gowatch.db")
	if err := os.MkdirAll(filepathDir(path), 0700); err != nil {
		logger.Error("database directory", "error", err)
		os.Exit(1)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		logger.Error("open database", "error", err)
		os.Exit(1)
	}
	db.SetMaxOpenConns(1)
	if _, err = db.Exec(`PRAGMA foreign_keys=ON; PRAGMA journal_mode=WAL; CREATE TABLE IF NOT EXISTS administrators(id INTEGER PRIMARY KEY, username TEXT NOT NULL UNIQUE, password_hash TEXT NOT NULL); CREATE TABLE IF NOT EXISTS sessions(id INTEGER PRIMARY KEY, token_hash TEXT NOT NULL UNIQUE, csrf_hash TEXT NOT NULL, expires_at INTEGER NOT NULL); CREATE TABLE IF NOT EXISTS monitors(id INTEGER PRIMARY KEY, name TEXT NOT NULL, target TEXT NOT NULL, type TEXT NOT NULL CHECK(type IN ('http','tcp')), interval_seconds INTEGER NOT NULL, timeout_seconds INTEGER NOT NULL, enabled INTEGER NOT NULL DEFAULT 1, status TEXT NOT NULL DEFAULT 'PENDING', created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP); CREATE TABLE IF NOT EXISTS checks(id INTEGER PRIMARY KEY, monitor_id INTEGER NOT NULL REFERENCES monitors(id) ON DELETE CASCADE, checked_at TEXT NOT NULL, ok INTEGER NOT NULL, latency_ms INTEGER NOT NULL, status_code INTEGER NOT NULL DEFAULT 0, error TEXT NOT NULL DEFAULT ''); CREATE INDEX IF NOT EXISTS checks_monitor_time ON checks(monitor_id,checked_at DESC);`); err != nil {
		logger.Error("initialize schema", "error", err)
		os.Exit(1)
	}
	ctx, cancel := context.WithCancel(context.Background())
	a := &App{db: db, log: logger, jobs: make(chan int64, 100), ctx: ctx, cancel: cancel}
	a.workers(5)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/auth/status", a.authStatus)
	mux.HandleFunc("POST /api/v1/auth/setup", a.setupAdmin)
	mux.HandleFunc("POST /api/v1/auth/login", a.login)
	mux.HandleFunc("POST /api/v1/auth/logout", a.logout)
	mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "web/static/login.html") })
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { jsonOut(w, 200, map[string]string{"status": "ok"}) })
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if db.PingContext(r.Context()) != nil {
			jsonOut(w, 503, map[string]string{"status": "not_ready"})
			return
		}
		jsonOut(w, 200, map[string]string{"status": "ready"})
	})
	mux.HandleFunc("GET /api/v1/monitors", a.list)
	mux.HandleFunc("POST /api/v1/monitors", a.create)
	mux.HandleFunc("GET /api/v1/monitors/{id}", a.get)
	mux.HandleFunc("PUT /api/v1/monitors/{id}", a.update)
	mux.HandleFunc("DELETE /api/v1/monitors/{id}", a.delete)
	mux.HandleFunc("POST /api/v1/monitors/{id}/pause", a.pause)
	mux.HandleFunc("POST /api/v1/monitors/{id}/resume", a.resume)
	mux.HandleFunc("POST /api/v1/monitors/{id}/check", a.manual)
	mux.HandleFunc("GET /api/v1/monitors/{id}/checks", a.checks)
	mux.HandleFunc("GET /api/v1/monitors/{id}/metrics", a.metrics)
	mux.HandleFunc("GET /api/v1/dashboard", a.dashboard)
	mux.HandleFunc("GET /openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "docs/openapi.yaml")
	})
	mux.Handle("/", http.FileServer(http.Dir("web/static")))
	addr := env("GOWATCH_ADDR", "127.0.0.1:8080")
	if err := validateLoopbackBind(addr); err != nil {
		logger.Error("refusing listen address outside loopback", "error", err)
		os.Exit(1)
	}
	srv := &http.Server{Addr: addr, Handler: secureHeaders(a.authGate(mux)), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 20}
	go a.scheduler()
	go func() {
		logger.Info("GoWatch listening", "addr", srv.Addr)
		if e := srv.ListenAndServe(); e != nil && !errors.Is(e, http.ErrServerClosed) {
			logger.Error("http server", "error", e)
			cancel()
		}
	}()
	stop := make(chan os.Signal, 1)
	signalNotify(stop)
	<-stop
	cancel()
	shut, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shut)
	a.wg.Wait()
	_ = db.Close()
}
func (a *App) workers(n int) {
	for i := 0; i < n; i++ {
		a.wg.Add(1)
		go func() {
			defer a.wg.Done()
			for {
				select {
				case <-a.ctx.Done():
					return
				case id := <-a.jobs:
					a.run(id)
				}
			}
		}()
	}
}
func (a *App) scheduler() {
	// Re-enqueue every due monitor on a slower cadence; ordering by last check avoids
	// starving larger installations when the bounded job queue is full.
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-a.ctx.Done():
			return
		case <-t.C:
			rows, e := a.db.QueryContext(a.ctx, `SELECT m.id FROM monitors m WHERE m.enabled=1 AND (m.status='PENDING' OR NOT EXISTS (SELECT 1 FROM checks c WHERE c.monitor_id=m.id AND julianday(c.checked_at)>julianday('now', '-' || m.interval_seconds || ' seconds'))) ORDER BY COALESCE((SELECT MAX(c.checked_at) FROM checks c WHERE c.monitor_id=m.id),'') ASC LIMIT 100`)
			if e != nil {
				continue
			}
			var ids []int64
			for rows.Next() {
				var id int64
				_ = rows.Scan(&id)
				ids = append(ids, id)
			}
			rows.Close()
			for _, id := range ids {
				if !a.enqueue(id) {
					a.log.Warn("scheduler queue full or check already active", "monitor_id", id)
				}
			}
		}
	}
}
func (a *App) enqueue(id int64) bool {
	if _, loaded := a.active.LoadOrStore(id, true); loaded {
		return false
	}
	select {
	case a.jobs <- id:
		return true
	default:
		a.active.Delete(id)
		return false
	}
}

func (a *App) run(id int64) {
	defer a.active.Delete(id)
	var m Monitor
	var enabled int
	if e := a.db.QueryRowContext(a.ctx, "SELECT id,name,target,type,interval_seconds,timeout_seconds,enabled,status,created_at FROM monitors WHERE id=?", id).Scan(&m.ID, &m.Name, &m.Target, &m.Type, &m.Interval, &m.Timeout, &enabled, &m.Status, &m.Created); e != nil || enabled == 0 {
		return
	}
	start := time.Now()
	ctx, cancel := context.WithTimeout(a.ctx, time.Duration(m.Timeout)*time.Second)
	defer cancel()
	res := Result{MonitorID: id, CheckedAt: time.Now().UTC().Format(time.RFC3339), OK: true}
	if m.Type == "tcp" {
		c, e := safeDialWithResolver(ctx, m.Target, a.resolve)
		if e != nil {
			res.OK = false
			res.Error = "destination unavailable"
		} else {
			_ = c.Close()
		}
	} else {
		res.StatusCode, res.Error, res.OK = checkHTTPWithResolver(ctx, m.Target, a.resolve)
	}
	res.LatencyMS = time.Since(start).Milliseconds()
	ok := 1
	if !res.OK {
		ok = 0
	}
	_, e := a.db.ExecContext(a.ctx, "INSERT INTO checks(monitor_id,checked_at,ok,latency_ms,status_code,error) VALUES(?,?,?,?,?,?)", id, res.CheckedAt, ok, res.LatencyMS, res.StatusCode, res.Error)
	if e != nil {
		a.log.Error("persist check", "monitor_id", id, "error", e)
		return
	}
	state := "UP"
	if !res.OK {
		state = "DOWN"
	}
	// Do not overwrite PAUSED if the operator pauses the monitor during an in-flight check.
	_, _ = a.db.ExecContext(a.ctx, "UPDATE monitors SET status=? WHERE id=? AND enabled=1", state, id)
}
func checkHTTP(ctx context.Context, target string) (int, string, bool) {
	return checkHTTPWithResolver(ctx, target, resolvePublic)
}

func checkHTTPWithResolver(ctx context.Context, target string, resolver func(context.Context, string) ([]netip.Addr, error)) (int, string, bool) {
	u, e := url.Parse(target)
	if e != nil || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return 0, "invalid destination", false
	}
	client := http.Client{Timeout: 10 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return validateRedirect(ctx, req, via, resolver)
	}, Transport: &http.Transport{DialContext: func(c context.Context, network, addr string) (net.Conn, error) {
		host, _, e := net.SplitHostPort(addr)
		if e != nil {
			return nil, e
		}
		ips, e := resolver(c, host)
		if e != nil {
			return nil, e
		}
		return (&net.Dialer{}).DialContext(c, network, net.JoinHostPort(ips[0].String(), port(addr)))
	}}}
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if e != nil {
		return 0, "invalid request", false
	}
	resp, e := client.Do(req)
	if e != nil {
		return 0, "request failed", false
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	return resp.StatusCode, "", resp.StatusCode >= 200 && resp.StatusCode < 400
}
func resolvePublic(ctx context.Context, host string) ([]netip.Addr, error) {
	if ip, e := netip.ParseAddr(host); e == nil {
		if !publicIP(ip) {
			return nil, errors.New("private destination blocked")
		}
		return []netip.Addr{ip}, nil
	}
	ips, e := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if e != nil || len(ips) == 0 {
		return nil, errors.New("DNS lookup failed")
	}
	for _, ip := range ips {
		if !publicIP(ip) {
			return nil, errors.New("private destination blocked")
		}
	}
	return ips, nil
}
func publicIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsValid() || !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return false
	}
	for _, raw := range []string{"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "192.88.99.0/24", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4", "2001:db8::/32", "2001::/23", "2001:20::/28", "2002::/16", "3fff::/20"} {
		if prefix, err := netip.ParsePrefix(raw); err == nil && prefix.Contains(ip) {
			return false
		}
	}
	return true
}
func safeDial(ctx context.Context, addr string) (net.Conn, error) {
	return safeDialWithResolver(ctx, addr, resolvePublic)
}

func safeDialWithResolver(ctx context.Context, addr string, resolver func(context.Context, string) ([]netip.Addr, error)) (net.Conn, error) {
	host, _, e := net.SplitHostPort(addr)
	if e != nil {
		return nil, e
	}
	ips, e := resolver(ctx, host)
	if e != nil || len(ips) == 0 {
		return nil, errors.New("destination unavailable")
	}
	return (&net.Dialer{}).DialContext(ctx, "tcp", net.JoinHostPort(ips[0].String(), port(addr)))
}
func validateRedirect(ctx context.Context, req *http.Request, via []*http.Request, resolver func(context.Context, string) ([]netip.Addr, error)) error {
	if len(via) == 0 || len(via) >= 3 {
		return errors.New("redirect limit")
	}
	for _, previous := range via {
		if previous.URL.Scheme == "https" && req.URL.Scheme != "https" {
			return errors.New("HTTPS downgrade redirect blocked")
		}
	}
	if req.URL.User != nil || (req.URL.Scheme != "http" && req.URL.Scheme != "https") || req.URL.Hostname() == "" {
		return errors.New("unsupported redirect destination")
	}
	if _, err := resolver(ctx, req.URL.Hostname()); err != nil {
		return err
	}
	return nil
}

func (a *App) create(w http.ResponseWriter, r *http.Request) {
	var m Monitor
	if e := decode(w, r, &m); e != nil {
		jsonOut(w, 400, map[string]string{"error": "invalid JSON"})
		return
	}
	m.Name = strings.TrimSpace(m.Name)
	m.Target = strings.TrimSpace(m.Target)
	if len(m.Name) < 1 || len(m.Name) > 80 || len(m.Target) > 2048 || (m.Type != "http" && m.Type != "tcp") {
		jsonOut(w, 400, map[string]string{"error": "name, target, or type invalid"})
		return
	}
	if m.Interval == 0 {
		m.Interval = 60
	}
	if m.Timeout == 0 {
		m.Timeout = 10
	}
	if m.Interval < 15 || m.Interval > 86400 || m.Timeout < 1 || m.Timeout > 30 {
		jsonOut(w, 400, map[string]string{"error": "interval or timeout out of range"})
		return
	}
	if m.Type == "http" {
		u, e := url.Parse(m.Target)
		if e != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
			jsonOut(w, 400, map[string]string{"error": "target must be an http(s) URL without credentials"})
			return
		}
		if _, e = a.resolve(r.Context(), u.Hostname()); e != nil {
			jsonOut(w, 400, map[string]string{"error": "target must resolve to a public address"})
			return
		}
	} else {
		host, rawPort, splitErr := net.SplitHostPort(m.Target)
		p, portErr := strconv.Atoi(rawPort)
		if splitErr != nil || host == "" || portErr != nil || p < 1 || p > 65535 {
			jsonOut(w, 400, map[string]string{"error": "TCP target must be host:port with a valid port"})
			return
		}
	}
	res, e := a.db.ExecContext(r.Context(), "INSERT INTO monitors(name,target,type,interval_seconds,timeout_seconds) VALUES(?,?,?,?,?)", m.Name, m.Target, m.Type, m.Interval, m.Timeout)
	if e != nil {
		jsonOut(w, 500, map[string]string{"error": "could not save monitor"})
		return
	}
	m.ID, _ = res.LastInsertId()
	m.Enabled = true
	m.Status = "PENDING"
	jsonOut(w, 201, m)
}
func (a *App) list(w http.ResponseWriter, r *http.Request) {
	rows, e := a.db.QueryContext(r.Context(), "SELECT id,name,target,type,interval_seconds,timeout_seconds,enabled,status,created_at FROM monitors ORDER BY id DESC LIMIT 200")
	if e != nil {
		jsonOut(w, 500, map[string]string{"error": "database error"})
		return
	}
	defer rows.Close()
	out := []Monitor{}
	for rows.Next() {
		var m Monitor
		var en int
		if rows.Scan(&m.ID, &m.Name, &m.Target, &m.Type, &m.Interval, &m.Timeout, &en, &m.Status, &m.Created) == nil {
			m.Enabled = en == 1
			out = append(out, m)
		}
	}
	jsonOut(w, 200, out)
}
func (a *App) get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		jsonOut(w, 400, map[string]string{"error": "invalid ID"})
		return
	}
	var m Monitor
	var en int
	e := a.db.QueryRowContext(r.Context(), "SELECT id,name,target,type,interval_seconds,timeout_seconds,enabled,status,created_at FROM monitors WHERE id=?", id).Scan(&m.ID, &m.Name, &m.Target, &m.Type, &m.Interval, &m.Timeout, &en, &m.Status, &m.Created)
	if e != nil {
		jsonOut(w, 404, map[string]string{"error": "monitor not found"})
		return
	}
	m.Enabled = en == 1
	jsonOut(w, 200, m)
}
func (a *App) update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		jsonOut(w, 400, map[string]string{"error": "invalid ID"})
		return
	}
	var m Monitor
	if decode(w, r, &m) != nil {
		jsonOut(w, 400, map[string]string{"error": "invalid JSON"})
		return
	}
	m.Name, m.Target = strings.TrimSpace(m.Name), strings.TrimSpace(m.Target)
	if len(m.Name) < 1 || len(m.Name) > 80 || len(m.Target) > 2048 || (m.Type != "http" && m.Type != "tcp") {
		jsonOut(w, 400, map[string]string{"error": "name, target, or type invalid"})
		return
	}
	if m.Interval == 0 {
		m.Interval = 60
	}
	if m.Timeout == 0 {
		m.Timeout = 10
	}
	if m.Interval < 15 || m.Interval > 86400 || m.Timeout < 1 || m.Timeout > 30 {
		jsonOut(w, 400, map[string]string{"error": "interval or timeout out of range"})
		return
	}
	if m.Type == "http" {
		u, parseErr := url.Parse(m.Target)
		if parseErr != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
			jsonOut(w, 400, map[string]string{"error": "target must be an http(s) URL without credentials"})
			return
		}
		if _, err = a.resolve(r.Context(), u.Hostname()); err != nil {
			jsonOut(w, 400, map[string]string{"error": "target must resolve to a public address"})
			return
		}
	} else {
		host, rawPort, splitErr := net.SplitHostPort(m.Target)
		p, portErr := strconv.Atoi(rawPort)
		if splitErr != nil || host == "" || portErr != nil || p < 1 || p > 65535 {
			jsonOut(w, 400, map[string]string{"error": "TCP target must be host:port with a valid port"})
			return
		}
	}
	res, err := a.db.ExecContext(r.Context(), "UPDATE monitors SET name=?,target=?,type=?,interval_seconds=?,timeout_seconds=?,status=CASE WHEN enabled=1 THEN 'PENDING' ELSE 'PAUSED' END WHERE id=?", m.Name, m.Target, m.Type, m.Interval, m.Timeout, id)
	if err != nil {
		jsonOut(w, 500, map[string]string{"error": "could not update monitor"})
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		jsonOut(w, 404, map[string]string{"error": "monitor not found"})
		return
	}
	var enabled int
	if err := a.db.QueryRowContext(r.Context(), "SELECT id,name,target,type,interval_seconds,timeout_seconds,enabled,status,created_at FROM monitors WHERE id=?", id).Scan(&m.ID, &m.Name, &m.Target, &m.Type, &m.Interval, &m.Timeout, &enabled, &m.Status, &m.Created); err != nil {
		jsonOut(w, 500, map[string]string{"error": "could not read updated monitor"})
		return
	}
	m.Enabled = enabled == 1
	jsonOut(w, 200, m)
}
func (a *App) delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		jsonOut(w, 400, map[string]string{"error": "invalid ID"})
		return
	}
	res, e := a.db.ExecContext(r.Context(), "DELETE FROM monitors WHERE id=?", id)
	if e != nil {
		jsonOut(w, 500, map[string]string{"error": "database error"})
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		jsonOut(w, 404, map[string]string{"error": "monitor not found"})
		return
	}
	w.WriteHeader(204)
}
func (a *App) pause(w http.ResponseWriter, r *http.Request) {
	id, parseErr := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if parseErr != nil || id < 1 {
		jsonOut(w, 400, map[string]string{"error": "invalid ID"})
		return
	}
	res, err := a.db.ExecContext(r.Context(), "UPDATE monitors SET enabled=0,status='PAUSED' WHERE id=?", id)
	if err != nil {
		jsonOut(w, 500, map[string]string{"error": "database error"})
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		jsonOut(w, 404, map[string]string{"error": "monitor not found"})
		return
	}
	jsonOut(w, 200, map[string]string{"status": "PAUSED"})
}
func (a *App) resume(w http.ResponseWriter, r *http.Request) {
	id, parseErr := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if parseErr != nil || id < 1 {
		jsonOut(w, 400, map[string]string{"error": "invalid ID"})
		return
	}
	res, err := a.db.ExecContext(r.Context(), "UPDATE monitors SET enabled=1,status='PENDING' WHERE id=?", id)
	if err != nil {
		jsonOut(w, 500, map[string]string{"error": "database error"})
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		jsonOut(w, 404, map[string]string{"error": "monitor not found"})
		return
	}
	jsonOut(w, 200, map[string]string{"status": "PENDING"})
}
func (a *App) manual(w http.ResponseWriter, r *http.Request) {
	id, e := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if e != nil || id < 1 {
		jsonOut(w, 400, map[string]string{"error": "invalid ID"})
		return
	}
	var enabled int
	if e := a.db.QueryRowContext(r.Context(), "SELECT enabled FROM monitors WHERE id=?", id).Scan(&enabled); errors.Is(e, sql.ErrNoRows) {
		jsonOut(w, 404, map[string]string{"error": "monitor not found"})
		return
	} else if e != nil {
		jsonOut(w, 500, map[string]string{"error": "database error"})
		return
	}
	if enabled == 0 {
		jsonOut(w, 409, map[string]string{"error": "monitor is paused"})
		return
	}
	if a.enqueue(id) {
		jsonOut(w, 202, map[string]string{"status": "queued"})
	} else {
		jsonOut(w, 429, map[string]string{"error": "check queue full or monitor check already active"})
	}
}
func (a *App) checks(w http.ResponseWriter, r *http.Request) {
	rows, e := a.db.QueryContext(r.Context(), "SELECT id,monitor_id,checked_at,ok,latency_ms,status_code,error FROM checks WHERE monitor_id=? ORDER BY id DESC LIMIT 100", r.PathValue("id"))
	if e != nil {
		jsonOut(w, 500, map[string]string{"error": "database error"})
		return
	}
	defer rows.Close()
	out := []Result{}
	for rows.Next() {
		var x Result
		var ok int
		if rows.Scan(&x.ID, &x.MonitorID, &x.CheckedAt, &ok, &x.LatencyMS, &x.StatusCode, &x.Error) == nil {
			x.OK = ok == 1
			out = append(out, x)
		}
	}
	jsonOut(w, 200, out)
}
func (a *App) metrics(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var exists int
	if err := a.db.QueryRowContext(r.Context(), "SELECT 1 FROM monitors WHERE id=?", id).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
		jsonOut(w, 404, map[string]string{"error": "monitor not found"})
		return
	} else if err != nil {
		jsonOut(w, 500, map[string]string{"error": "database error"})
		return
	}
	var total, successes int
	if err := a.db.QueryRowContext(r.Context(), "SELECT COUNT(*),COALESCE(SUM(ok),0) FROM checks WHERE monitor_id=? AND checked_at >= datetime('now','-30 days')", id).Scan(&total, &successes); err != nil {
		jsonOut(w, 500, map[string]string{"error": "database error"})
		return
	}
	availability := 0.0
	if total > 0 {
		availability = float64(successes) / float64(total) * 100
	}
	jsonOut(w, 200, map[string]any{"monitor_id": id, "window_days": 30, "checks": total, "successful_checks": successes, "availability_percent": availability})
}
func (a *App) dashboard(w http.ResponseWriter, r *http.Request) {
	var total, up, down int
	_ = a.db.QueryRowContext(r.Context(), "SELECT COUNT(*),COALESCE(SUM(status='UP'),0),COALESCE(SUM(status='DOWN'),0) FROM monitors").Scan(&total, &up, &down)
	jsonOut(w, 200, map[string]int{"total": total, "up": up, "down": down})
}
func decode(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return err
	}
	var extra any
	if err := d.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("request must contain exactly one JSON value")
	}
	return nil
}
func jsonOut(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; connect-src 'self'; style-src 'self'; script-src 'self'; object-src 'none'; base-uri 'none'")
		next.ServeHTTP(w, r)
	})
}
func validateLoopbackBind(addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return errors.New("invalid host:port")
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || !ip.IsLoopback() {
		return errors.New("only explicit loopback IP binds are permitted")
	}
	return nil
}
func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func port(addr string) string {
	_, p, e := net.SplitHostPort(addr)
	if e != nil {
		return "443"
	}
	return p
}
func filepathDir(p string) string {
	i := strings.LastIndexAny(p, "/\\")
	if i < 0 {
		return "."
	}
	return p[:i]
}

var signalNotify = func(ch chan os.Signal) { signal.Notify(ch, os.Interrupt, syscall.SIGTERM) }
