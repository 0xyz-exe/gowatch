package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const sessionLifetime = 12 * time.Hour

type authStatus struct {
	SetupRequired bool `json:"setup_required"`
}

type loginAttempt struct {
	Count int
	Reset time.Time
}

func (a *App) allowLogin(remote string, success bool) bool {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}
	a.loginMu.Lock()
	defer a.loginMu.Unlock()
	if a.loginAttempts == nil {
		a.loginAttempts = make(map[string]loginAttempt)
	}
	now := time.Now()
	attempt := a.loginAttempts[host]
	if success {
		delete(a.loginAttempts, host)
		return true
	}
	if now.After(attempt.Reset) {
		attempt = loginAttempt{Reset: now.Add(15 * time.Minute)}
	}
	if attempt.Count >= 5 {
		a.loginAttempts[host] = attempt
		return false
	}
	attempt.Count++
	a.loginAttempts[host] = attempt
	return true
}

func (a *App) authStatus(w http.ResponseWriter, r *http.Request) {
	var count int
	if err := a.db.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM administrators").Scan(&count); err != nil {
		jsonOut(w, 500, map[string]string{"error": "database error"})
		return
	}
	jsonOut(w, 200, authStatus{SetupRequired: count == 0})
}

func (a *App) setupAdmin(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if decode(w, r, &input) != nil || !validCredentials(input.Username, input.Password) {
		jsonOut(w, 400, map[string]string{"error": "username must be 3-64 characters; password must be 12-72 bytes"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		jsonOut(w, 500, map[string]string{"error": "password hashing failed"})
		return
	}
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		jsonOut(w, 500, map[string]string{"error": "database error"})
		return
	}
	defer tx.Rollback()
	var count int
	if err = tx.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM administrators").Scan(&count); err != nil || count != 0 {
		jsonOut(w, 409, map[string]string{"error": "administrator is already configured"})
		return
	}
	if _, err = tx.ExecContext(r.Context(), "INSERT INTO administrators(username,password_hash) VALUES(?,?)", input.Username, string(hash)); err != nil {
		jsonOut(w, 409, map[string]string{"error": "administrator setup failed"})
		return
	}
	if err = tx.Commit(); err != nil {
		jsonOut(w, 500, map[string]string{"error": "database error"})
		return
	}
	a.issueSession(w, r)
}

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	if !a.allowLogin(r.RemoteAddr, false) {
		w.Header().Set("Retry-After", "900")
		jsonOut(w, 429, map[string]string{"error": "too many login attempts; wait 15 minutes"})
		return
	}
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if decode(w, r, &input) != nil || len(input.Username) > 64 || len(input.Password) > 72 {
		jsonOut(w, 400, map[string]string{"error": "invalid credentials"})
		return
	}
	var hash string
	if err := a.db.QueryRowContext(r.Context(), "SELECT password_hash FROM administrators WHERE username=?", input.Username).Scan(&hash); err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(input.Password)) != nil {
		jsonOut(w, 401, map[string]string{"error": "invalid credentials"})
		return
	}
	a.allowLogin(r.RemoteAddr, true)
	a.issueSession(w, r)
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("gowatch_session"); err == nil {
		_, _ = a.db.ExecContext(r.Context(), "DELETE FROM sessions WHERE token_hash=?", tokenHash(cookie.Value))
	}
	clearCookie(w, "gowatch_session", true)
	clearCookie(w, "gowatch_csrf", false)
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) issueSession(w http.ResponseWriter, r *http.Request) {
	session, err := randomToken()
	if err != nil {
		jsonOut(w, 500, map[string]string{"error": "session creation failed"})
		return
	}
	csrf, err := randomToken()
	if err != nil {
		jsonOut(w, 500, map[string]string{"error": "session creation failed"})
		return
	}
	expires := time.Now().UTC().Add(sessionLifetime)
	if _, err := a.db.ExecContext(r.Context(), "INSERT INTO sessions(token_hash,csrf_hash,expires_at) VALUES(?,?,?)", tokenHash(session), tokenHash(csrf), expires.Unix()); err != nil {
		jsonOut(w, 500, map[string]string{"error": "session creation failed"})
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "gowatch_session", Value: session, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, Expires: expires, MaxAge: int(sessionLifetime.Seconds())})
	http.SetCookie(w, &http.Cookie{Name: "gowatch_csrf", Value: csrf, Path: "/", SameSite: http.SameSiteStrictMode, Expires: expires, MaxAge: int(sessionLifetime.Seconds())})
	jsonOut(w, 200, map[string]string{"status": "authenticated"})
}

func (a *App) authGate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path == "/healthz" || path == "/readyz" || path == "/openapi.yaml" || path == "/style.css" || path == "/app.js" || path == "/login" || path == "/login.html" || path == "/login.js" || strings.HasPrefix(path, "/api/v1/auth/") {
			if isMutation(r.Method) && strings.HasPrefix(path, "/api/v1/auth/") && !sameOrigin(r) {
				jsonOut(w, 403, map[string]string{"error": "same-origin request required"})
				return
			}
			next.ServeHTTP(w, r)
			return
		}
		if !a.validSession(r) {
			if path == "/" || path == "/index.html" {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}
			if strings.HasPrefix(path, "/api/") {
				jsonOut(w, 401, map[string]string{"error": "authentication required"})
				return
			}
			http.NotFound(w, r)
			return
		}
		if isMutation(r.Method) {
			if !sameOrigin(r) {
				jsonOut(w, 403, map[string]string{"error": "same-origin request required"})
				return
			}
			session, _ := r.Cookie("gowatch_session")
			csrf, err := r.Cookie("gowatch_csrf")
			var expected string
			if err != nil || r.Header.Get("X-CSRF-Token") == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-Token")), []byte(csrf.Value)) != 1 || a.db.QueryRowContext(r.Context(), "SELECT csrf_hash FROM sessions WHERE token_hash=? AND expires_at>?", tokenHash(session.Value), time.Now().Unix()).Scan(&expected) != nil || expected != tokenHash(csrf.Value) {
				jsonOut(w, 403, map[string]string{"error": "CSRF validation failed"})
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (a *App) validSession(r *http.Request) bool {
	cookie, err := r.Cookie("gowatch_session")
	if err != nil || cookie.Value == "" {
		return false
	}
	var exists int
	return a.db.QueryRowContext(r.Context(), "SELECT 1 FROM sessions WHERE token_hash=? AND expires_at>?", tokenHash(cookie.Value), time.Now().Unix()).Scan(&exists) == nil
}

func sameOrigin(r *http.Request) bool {
	host, port, err := net.SplitHostPort(r.Host)
	if err != nil || port == "" {
		return false
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || !ip.IsLoopback() {
		return false
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return r.Header.Get("Origin") == scheme+"://"+r.Host
}
func isMutation(method string) bool {
	return method != http.MethodGet && method != http.MethodHead && method != http.MethodOptions
}
func validCredentials(username, password string) bool {
	return len(username) >= 3 && len(username) <= 64 && strings.TrimSpace(username) == username && len(password) >= 12 && len(password) <= 72
}
func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
func clearCookie(w http.ResponseWriter, name string, httpOnly bool) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: "", Path: "/", HttpOnly: httpOnly, SameSite: http.SameSiteStrictMode, MaxAge: -1, Expires: time.Unix(1, 0)})
}
