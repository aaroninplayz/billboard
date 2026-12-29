package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	adminCookieName = "tb_admin_session"
	coordCookieName = "tb_coord_session"
	csrfCookieName  = "tb_csrf"

	RolePublic    = "public"
	RoleOrganizer = "organizer"
	RoleAdmin     = "admin"
)

func deriveAESKey(secret string) []byte {
	sum := sha256.Sum256([]byte("tb-pii-v1:" + secret))
	return sum[:]
}

// EncryptPII encrypts sensitive applicant fields at rest using AES-256-GCM.
func EncryptPII(plaintext, secret string) string {
	if plaintext == "" || secret == "" {
		return plaintext
	}
	block, err := aes.NewCipher(deriveAESKey(secret))
	if err != nil {
		return plaintext
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return plaintext
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return plaintext
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return "enc:v1:" + base64.StdEncoding.EncodeToString(sealed)
}

// DecryptPII decrypts AES-256-GCM encrypted applicant fields (passing through legacy plaintext).
func DecryptPII(stored, secret string) string {
	const prefix = "enc:v1:"
	if !strings.HasPrefix(stored, prefix) || secret == "" {
		return stored
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(stored, prefix))
	if err != nil {
		return stored
	}
	block, err := aes.NewCipher(deriveAESKey(secret))
	if err != nil {
		return stored
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return stored
	}
	ns := gcm.NonceSize()
	if len(raw) < ns {
		return stored
	}
	plain, err := gcm.Open(nil, raw[:ns], raw[ns:], nil)
	if err != nil {
		return stored
	}
	return string(plain)
}

// ResolveRole determines the caller's RBAC role for the current request.
func ResolveRole(r *http.Request, secret string) string {
	if VerifyAdminSession(r, secret) {
		return RoleAdmin
	}
	if _, ok := VerifyCoordinatorSession(r, secret); ok {
		return RoleOrganizer
	}
	if r != nil && (strings.HasPrefix(r.URL.Path, "/manage/") || strings.HasPrefix(r.URL.Path, "/organizer/")) {
		return RoleOrganizer
	}
	return RolePublic
}

// HashToken returns the SHA-256 hex digest of a raw secret token for safe DB storage.
func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// HashPassword hashes a coordinator password using bcrypt.
func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// VerifyPasswordHash compares a plaintext password against a stored bcrypt hash.
func VerifyPasswordHash(password, hash string) bool {
	if password == "" || hash == "" {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// SignCoordinatorSession creates an HMAC-signed coordinator session cookie value.
func SignCoordinatorSession(email, secret string, ttl time.Duration) string {
	email = strings.ToLower(strings.TrimSpace(email))
	exp := time.Now().Add(ttl).UTC().Format(time.RFC3339)
	payload := "coord|" + email + "|" + exp
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	sig := hex.EncodeToString(mac.Sum(nil))
	return base64.RawURLEncoding.EncodeToString([]byte(email)) + "|" + exp + "|" + sig
}

// VerifyCoordinatorSession checks whether the request has a valid, unexpired coordinator cookie.
func VerifyCoordinatorSession(r *http.Request, secret string) (string, bool) {
	if r == nil {
		return "", false
	}
	c, err := r.Cookie(coordCookieName)
	if err != nil || c.Value == "" {
		return "", false
	}
	parts := strings.SplitN(c.Value, "|", 3)
	if len(parts) != 3 {
		return "", false
	}
	emailBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", false
	}
	email := strings.ToLower(strings.TrimSpace(string(emailBytes)))
	exp, err := time.Parse(time.RFC3339, parts[1])
	if err != nil || time.Now().After(exp) {
		return "", false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("coord|" + email + "|" + parts[1]))
	expected := hex.EncodeToString(mac.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(parts[2]), []byte(expected)) != 1 {
		return "", false
	}
	return email, true
}

// SetCoordinatorCookie writes an HttpOnly coordinator session cookie (with Secure on HTTPS).
func SetCoordinatorCookie(w http.ResponseWriter, r *http.Request, email, secret string) {
	http.SetCookie(w, &http.Cookie{
		Name:     coordCookieName,
		Value:    SignCoordinatorSession(email, secret, 7*24*time.Hour),
		Path:     "/",
		HttpOnly: true,
		Secure:   isHTTPS(r),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   7 * 24 * 3600,
	})
}

// ClearCoordinatorCookie expires the coordinator session cookie.
func ClearCoordinatorCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     coordCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})
}

// NewToken returns a cryptographically random hex token of nBytes length.
func NewToken(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func isHTTPS(r *http.Request) bool {
	if r == nil {
		return false
	}
	if r.TLS != nil {
		return true
	}
	return strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

// SignAdminSession creates an HMAC-signed admin session cookie value.
func SignAdminSession(secret string, ttl time.Duration) string {
	exp := time.Now().Add(ttl).UTC().Format(time.RFC3339)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("admin|" + exp))
	sig := hex.EncodeToString(mac.Sum(nil))
	return exp + "|" + sig
}

// VerifyAdminSession checks whether the request has a valid, unexpired admin cookie.
func VerifyAdminSession(r *http.Request, secret string) bool {
	c, err := r.Cookie(adminCookieName)
	if err != nil || c.Value == "" {
		return false
	}
	parts := strings.SplitN(c.Value, "|", 2)
	if len(parts) != 2 {
		return false
	}
	exp, err := time.Parse(time.RFC3339, parts[0])
	if err != nil || time.Now().After(exp) {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("admin|" + parts[0]))
	expected := hex.EncodeToString(mac.Sum(nil))
	return subtle.ConstantTimeCompare([]byte(parts[1]), []byte(expected)) == 1
}

// SetAdminCookie writes an HttpOnly admin session cookie (with Secure on HTTPS).
func SetAdminCookie(w http.ResponseWriter, r *http.Request, secret string) {
	http.SetCookie(w, &http.Cookie{
		Name:     adminCookieName,
		Value:    SignAdminSession(secret, 12*time.Hour),
		Path:     "/",
		HttpOnly: true,
		Secure:   isHTTPS(r),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   12 * 3600,
	})
}

// ClearAdminCookie expires the admin session cookie.
func ClearAdminCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     adminCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})
}

// CheckPassword compares a candidate password in constant time.
func CheckPassword(provided, expected string) bool {
	return subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) == 1
}

// EnsureCSRFCookie returns an existing CSRF token or mints a new one.
func EnsureCSRFCookie(w http.ResponseWriter, r *http.Request) string {
	if c, err := r.Cookie(csrfCookieName); err == nil && len(c.Value) >= 32 {
		return c.Value
	}
	tok := NewToken(24)
	http.SetCookie(w, &http.Cookie{
		Name:     csrfCookieName,
		Value:    tok,
		Path:     "/",
		HttpOnly: true,
		Secure:   isHTTPS(r),
		SameSite: http.SameSiteLaxMode,
	})
	return tok
}

// ValidateCSRF checks the submitted form field (or X-CSRF-Token header) against the cookie,
// and verifies the Origin header matches Host when present.
func ValidateCSRF(r *http.Request) bool {
	if origin := r.Header.Get("Origin"); origin != "" && r.Host != "" {
		if u, err := url.Parse(origin); err == nil && u.Host != "" {
			if !strings.EqualFold(u.Host, r.Host) {
				return false
			}
		}
	}
	c, err := r.Cookie(csrfCookieName)
	if err != nil || c.Value == "" {
		return false
	}
	submitted := r.FormValue("csrf_token")
	if submitted == "" {
		submitted = r.Header.Get("X-CSRF-Token")
	}
	return subtle.ConstantTimeCompare([]byte(c.Value), []byte(submitted)) == 1
}

func clientIP(r *http.Request) string {
	for _, hdr := range []string{"X-Vercel-Forwarded-For", "X-Forwarded-For", "X-Real-IP"} {
		if val := strings.TrimSpace(r.Header.Get(hdr)); val != "" {
			if idx := strings.IndexByte(val, ','); idx != -1 {
				val = strings.TrimSpace(val[:idx])
			}
			if val != "" {
				return val
			}
		}
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

func hashIP(ip string) string {
	sum := sha256.Sum256([]byte("tb_rl|" + ip))
	return hex.EncodeToString(sum[:16])
}

// RateLimiter implements per-IP rate limiting backed by PostgreSQL/SQLite (when configured)
// with an in-memory fallback for zero-dependency resilience.
type RateLimiter struct {
	mu      sync.Mutex
	buckets map[string][]time.Time
	db      *sql.DB
	isPG    bool
	limit   int
	window  time.Duration
}

// NewRateLimiter creates an in-memory RateLimiter allowing limit requests per window per IP.
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		buckets: make(map[string][]time.Time),
		limit:   limit,
		window:  window,
	}
}

// NewDBRateLimiter creates a RateLimiter persisted in PostgreSQL/SQLite across serverless cold starts.
func NewDBRateLimiter(conn *sql.DB, isPG bool, limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		buckets: make(map[string][]time.Time),
		db:      conn,
		isPG:    isPG,
		limit:   limit,
		window:  window,
	}
}

// Allow returns true if the client IP is within the rate limit.
func (rl *RateLimiter) Allow(r *http.Request) bool {
	ip := clientIP(r)
	now := time.Now().UTC()
	cutoff := now.Add(-rl.window)

	if rl.db != nil {
		key := hashIP(ip)
		q := `
			INSERT INTO rate_limits (key_hash, window_start, hits)
			VALUES (?, ?, 1)
			ON CONFLICT (key_hash) DO UPDATE SET
				hits = CASE
					WHEN rate_limits.window_start <= ? THEN 1
					ELSE rate_limits.hits + 1
				END,
				window_start = CASE
					WHEN rate_limits.window_start <= ? THEN ?
					ELSE rate_limits.window_start
				END
			RETURNING hits
		`
		if rl.isPG {
			q = `
				INSERT INTO rate_limits (key_hash, window_start, hits)
				VALUES ($1, $2, 1)
				ON CONFLICT (key_hash) DO UPDATE SET
					hits = CASE
						WHEN rate_limits.window_start <= $3 THEN 1
						ELSE rate_limits.hits + 1
					END,
					window_start = CASE
						WHEN rate_limits.window_start <= $4 THEN $5
						ELSE rate_limits.window_start
					END
				RETURNING hits
			`
		}
		var hits int
		if err := rl.db.QueryRowContext(r.Context(), q, key, now, cutoff, cutoff, now).Scan(&hits); err == nil {
			return hits <= rl.limit
		}
	}

	rl.mu.Lock()
	defer rl.mu.Unlock()

	var kept []time.Time
	for _, ts := range rl.buckets[ip] {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	if len(kept) >= rl.limit {
		rl.buckets[ip] = kept
		return false
	}
	rl.buckets[ip] = append(kept, now)
	return true
}
