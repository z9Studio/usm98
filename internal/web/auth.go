package web

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net"
	"net/http"
	"net/url"
	"strings"
)

const (
	sessionCookie = "app_session"
	maxLoginBody  = 4 << 10
)

// NewToken returns a random 256-bit access token (hex).
func NewToken() string {
	return rand.Text() + rand.Text() // 2 × 128 bits of crypto/rand, base32
}

// auth checks the access token. Scripts send it as "Authorization: Bearer";
// browsers sign in once and then carry an HttpOnly session cookie derived
// from it, so the raw token never sits in the cookie jar.
type auth struct {
	token   []byte
	session string
}

func newAuth(token string) auth {
	mac := hmac.New(sha256.New, []byte(token))
	mac.Write([]byte("session-v1"))
	return auth{token: []byte(token), session: hex.EncodeToString(mac.Sum(nil))}
}

func (a auth) validToken(presented string) bool {
	return len(a.token) > 0 && subtle.ConstantTimeCompare([]byte(presented), a.token) == 1
}

func (a auth) authorized(r *http.Request) bool {
	if len(a.token) == 0 {
		return false // misconfigured: never fall back to a guessable session
	}
	if scheme, tok, ok := strings.Cut(r.Header.Get("Authorization"), " "); ok && strings.EqualFold(scheme, "Bearer") {
		return a.validToken(strings.TrimSpace(tok))
	}
	c, err := r.Cookie(sessionCookie)
	return err == nil && subtle.ConstantTimeCompare([]byte(c.Value), []byte(a.session)) == 1
}

func (a auth) require(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !a.authorized(r) {
			w.Header().Set("WWW-Authenticate", `Bearer realm="app"`)
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next(w, r)
	}
}

// Secure is set whenever the request came over HTTPS; on plain-HTTP loopback
// (local use, `make serve`) a Secure cookie would never be sent back.
func (a auth) setSession(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // G124: Secure is per-request, see above
		Name: sessionCookie, Value: a.session, Path: "/",
		HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: isHTTPS(r),
	})
}

func clearSession(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // G124: Secure is per-request, see setSession
		Name: sessionCookie, Path: "/", MaxAge: -1,
		HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: isHTTPS(r),
	})
}

// isHTTPS is true on TLS or behind a TLS-terminating proxy. A spoofed header
// only makes the cookie stricter, never weaker.
func isHTTPS(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

// loopbackHost defends a 127.0.0.1-bound server against DNS rebinding: a page
// on attacker.example re-pointed at 127.0.0.1 still sends its own Host.
func loopbackHost(r *http.Request) bool {
	switch strings.ToLower(hostname(r)) {
	case "127.0.0.1", "localhost", "::1":
		return true
	}
	return false
}

// hostname is the request's Host without port or IPv6 brackets.
func hostname(r *http.Request) string {
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return strings.Trim(host, "[]")
}

// sameOrigin rejects browser requests made by other sites (CSRF), including
// other ports on the same machine, which count as "same-site".
func sameOrigin(r *http.Request) bool {
	switch strings.ToLower(r.Header.Get("Sec-Fetch-Site")) {
	case "", "same-origin", "none":
	default:
		return false
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true // not a cross-origin browser request (curl, same-origin GET)
	}
	u, err := url.Parse(origin)
	return err == nil && strings.EqualFold(u.Host, r.Host)
}
