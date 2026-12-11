// Package web serves the app to a browser, for headless use on a server or
// VPS (same idea as kora-os' daemon / Web Cockpit). It ships the same UI
// bundle as the desktop app: the frontend calls Go through POST /api/rpc
// instead of Wails bindings and receives events over SSE at /api/events.
//
// It never imports Wails, so the server binary is pure Go (CGO_ENABLED=0)
// and runs on a box without a display, WebKit or GTK.
package web

import (
	"bytes"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"strings"
	"time"
)

// startTime stamps the embedded index.html for conditional requests.
var startTime = time.Now()

// Config wires the handler.
type Config struct {
	Name, Version string
	// Token is the access token (see NewToken). Required.
	Token string
	// AllowAnyHost turns off the loopback Host check. Set it only when the
	// server is deliberately reachable from other machines.
	AllowAnyHost bool
	// PublicHosts are extra Host names accepted by a loopback-bound server,
	// e.g. the domain a TLS reverse proxy on the same box forwards.
	PublicHosts []string
	// Assets is the built UI (dist/client).
	Assets  fs.FS
	Methods Methods
	Events  *Hub
}

// New returns the HTTP handler: /health, /login, /api/* and the SPA.
func New(cfg Config) http.Handler {
	a := newAuth(cfg.Token)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "version": cfg.Version})
	})
	// The Wails runtime (bundled for the desktop app) always loads this hook.
	mux.HandleFunc("GET /wails/custom.js", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=86400")
	})
	mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		renderLogin(w, cfg.Name, http.StatusOK, "")
	})
	mux.HandleFunc("POST /api/auth/login", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxLoginBody)
		if !a.validToken(strings.TrimSpace(r.PostFormValue("token"))) {
			renderLogin(w, cfg.Name, http.StatusUnauthorized, "Wrong access token.")
			return
		}
		a.setSession(w, r)
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})
	mux.HandleFunc("POST /api/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		clearSession(w, r)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	})
	mux.HandleFunc("/api/rpc", a.require(cfg.Methods.serve))
	mux.HandleFunc("/api/events", a.require(cfg.Events.serve))
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})
	mux.Handle("/", spa(cfg.Assets, a))

	return guard(cfg, mux)
}

// guard applies to every request: security headers, the loopback Host check
// and the same-origin policy.
func guard(cfg Config, next http.Handler) http.Handler {
	public := make(map[string]bool, len(cfg.PublicHosts))
	for _, h := range cfg.PublicHosts {
		public[strings.ToLower(h)] = true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "frame-ancestors 'none'; base-uri 'self'; form-action 'self'; object-src 'none'")
		if !cfg.AllowAnyHost && !loopbackHost(r) && !public[strings.ToLower(hostname(r))] {
			writeError(w, http.StatusForbidden, "host not allowed")
			return
		}
		if !sameOrigin(r) {
			writeError(w, http.StatusForbidden, "cross-site request")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// spa serves built files publicly (they hold no secrets) and every other
// path as index.html for client-side routing, which needs a session.
func spa(assets fs.FS, a auth) http.Handler {
	files := http.FileServerFS(assets)
	index, err := fs.ReadFile(assets, "index.html")
	if err != nil {
		slog.Warn("UI not built: run `make build-server` (pnpm build) first", "error", err)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if path.Ext(name) != "" && name != "index.html" {
			if strings.HasPrefix(name, "assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			files.ServeHTTP(w, r)
			return
		}
		if !a.authorized(r) {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if index == nil {
			writeError(w, http.StatusServiceUnavailable, "UI not built")
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		http.ServeContent(w, r, "index.html", startTime, bytes.NewReader(index))
	})
}

var loginPage = template.Must(template.New("login").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Sign in · {{.Name}}</title>
<style>
:root{color-scheme:light dark;font-family:system-ui,sans-serif}
body{margin:0;min-height:100vh;display:grid;place-items:center;background:Canvas;color:CanvasText}
form{width:min(360px,calc(100% - 32px));display:grid;gap:12px}
h1{font-size:20px;margin:0}p{margin:0;opacity:.7;font-size:14px}
input,button{font:inherit;padding:10px 12px;border-radius:8px;border:1px solid #8886}
button{background:#0ea5e9;color:#fff;border:0;cursor:pointer}
.err{color:#e11d48;opacity:1}
</style></head>
<body><form method="post" action="/api/auth/login">
<h1>{{.Name}}</h1>
<p>Paste the access token printed by the server (or from its token file).</p>
{{if .Error}}<p class="err" role="alert">{{.Error}}</p>{{end}}
<input name="token" type="password" autocomplete="current-password" aria-label="Access token" placeholder="Access token" required autofocus>
<button type="submit">Sign in</button>
</form></body></html>`))

func renderLogin(w http.ResponseWriter, name string, status int, errMsg string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
	w.WriteHeader(status)
	if err := loginPage.Execute(w, struct{ Name, Error string }{name, errMsg}); err != nil {
		slog.Warn("render login page", "error", err)
	}
}
