package web_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/luviaGroup/go-boilerplate/internal/web"
)

const token = "test-token-0123456789abcdef"

type info struct {
	Name string `json:"name"`
}

func newHandler(t *testing.T, mutate ...func(*web.Config)) (http.Handler, *web.Hub) {
	t.Helper()
	hub := web.NewHub()
	t.Cleanup(hub.Close)
	cfg := web.Config{
		Name:    "Demo",
		Version: "1.2.3",
		Token:   token,
		Assets: fstest.MapFS{
			"index.html":    {Data: []byte("<html>app</html>")},
			"assets/app.js": {Data: []byte("console.log(1)")},
		},
		Methods: web.Methods{
			"system.Info": web.Func0(func() info { return info{Name: "Demo"} }),
			"echo.Twice":  web.Func1E(func(n int) (int, error) { return n * 2, nil }),
			"echo.Fail":   web.Func0E(func() (int, error) { return 0, errors.New("boom") }),
		},
		Events: hub,
	}
	for _, m := range mutate {
		m(&cfg)
	}
	return web.New(cfg), hub
}

func do(h http.Handler, r *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func rpc(body string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8088/api/rpc", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	return r
}

func bearer(r *http.Request) *http.Request {
	r.Header.Set("Authorization", "Bearer "+token)
	return r
}

func login(t *testing.T, h http.Handler) *http.Cookie {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8088/api/auth/login", strings.NewReader(url.Values{"token": {token}}.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := do(h, r)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("login status = %d, body %q", w.Code, w.Body.String())
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("login set %d cookies, want 1", len(cookies))
	}
	return cookies[0]
}

// --- health -----------------------------------------------------------------

func TestHealthIsPublicAndReportsVersion(t *testing.T) {
	h, _ := newHandler(t)

	w := do(h, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8088/health", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	var got struct{ Status, Version string }
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got.Status != "ok" || got.Version != "1.2.3" {
		t.Fatalf("body = %q (%v)", w.Body.String(), err)
	}
}

// --- authentication -----------------------------------------------------------

func TestRPCRequiresAToken(t *testing.T) {
	h, _ := newHandler(t)

	w := do(h, rpc(`{"method":"system.Info","args":[]}`))

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
}

func TestRPCRejectsAWrongToken(t *testing.T) {
	h, _ := newHandler(t)
	r := rpc(`{"method":"system.Info","args":[]}`)
	r.Header.Set("Authorization", "Bearer nope")

	if w := do(h, r); w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
}

func TestBearerTokenAuthorizesRPC(t *testing.T) {
	h, _ := newHandler(t)

	w := do(h, bearer(rpc(`{"method":"system.Info","args":[]}`)))

	if w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != `{"name":"Demo"}` {
		t.Fatalf("status = %d, body %q", w.Code, w.Body.String())
	}
}

func TestLoginIssuesAHardenedSessionCookie(t *testing.T) {
	h, _ := newHandler(t)

	c := login(t, h)

	if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Path != "/" {
		t.Fatalf("cookie = %+v, want HttpOnly, SameSite=Strict, Path=/", c)
	}
	if c.Value == "" || strings.Contains(c.Value, token) {
		t.Fatal("the cookie must not carry the raw token")
	}
}

func TestLoginCookieIsSecureBehindHTTPS(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "http://app.example.com/api/auth/login", strings.NewReader("token="+token))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("X-Forwarded-Proto", "https")
	h, _ := newHandler(t, func(c *web.Config) { c.AllowAnyHost = true })

	cookies := do(h, r).Result().Cookies()

	if len(cookies) != 1 || !cookies[0].Secure {
		t.Fatalf("cookies = %+v, want one Secure cookie", cookies)
	}
}

func TestLoginRejectsAWrongToken(t *testing.T) {
	h, _ := newHandler(t)
	r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8088/api/auth/login", strings.NewReader("token=wrong"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	w := do(h, r)

	if w.Code != http.StatusUnauthorized || len(w.Result().Cookies()) != 0 {
		t.Fatalf("status = %d, cookies %v", w.Code, w.Result().Cookies())
	}
}

func TestSessionCookieAuthorizesRPC(t *testing.T) {
	h, _ := newHandler(t)
	c := login(t, h)
	r := rpc(`{"method":"system.Info","args":[]}`)
	r.AddCookie(c)

	if w := do(h, r); w.Code != http.StatusOK {
		t.Fatalf("status = %d, body %q", w.Code, w.Body.String())
	}
}

func TestLogoutExpiresTheCookie(t *testing.T) {
	h, _ := newHandler(t)
	c := login(t, h)
	r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8088/api/auth/logout", nil)
	r.AddCookie(c)

	w := do(h, r)

	cookies := w.Result().Cookies()
	if len(cookies) != 1 || cookies[0].MaxAge >= 0 {
		t.Fatalf("status = %d, cookies %+v, want an expired cookie", w.Code, cookies)
	}
}

// --- pages ------------------------------------------------------------------

func TestPagesWithoutASessionRedirectToLogin(t *testing.T) {
	h, _ := newHandler(t)

	w := do(h, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8088/settings", nil))

	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/login" {
		t.Fatalf("status = %d, location %q", w.Code, w.Header().Get("Location"))
	}
}

func TestLoginPageIsAFormWithoutSecrets(t *testing.T) {
	h, _ := newHandler(t)

	w := do(h, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8088/login", nil))

	body := w.Body.String()
	if w.Code != http.StatusOK || !strings.Contains(body, `action="/api/auth/login"`) || !strings.Contains(body, "Demo") {
		t.Fatalf("status = %d, body %q", w.Code, body)
	}
	if strings.Contains(body, token) {
		t.Fatal("the login page must not leak the token")
	}
}

func TestBuiltAssetsArePublicAndCachedForever(t *testing.T) {
	h, _ := newHandler(t)

	w := do(h, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8088/assets/app.js", nil))

	if w.Code != http.StatusOK || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("status = %d, cache-control %q", w.Code, w.Header().Get("Cache-Control"))
	}
}

func TestSignedInPagesFallBackToTheSPA(t *testing.T) {
	h, _ := newHandler(t)
	c := login(t, h)
	r := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8088/settings", nil)
	r.AddCookie(c)

	w := do(h, r)

	if w.Code != http.StatusOK || w.Body.String() != "<html>app</html>" {
		t.Fatalf("status = %d, body %q", w.Code, w.Body.String())
	}
	if w.Header().Get("Cache-Control") != "no-cache" {
		t.Fatalf("index cache-control = %q, want no-cache", w.Header().Get("Cache-Control"))
	}
}

func TestMissingFilesWithAnExtensionAre404(t *testing.T) {
	h, _ := newHandler(t)
	c := login(t, h)
	r := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8088/nope.js", nil)
	r.AddCookie(c)

	if w := do(h, r); w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

func TestResponsesCarrySecurityHeaders(t *testing.T) {
	h, _ := newHandler(t)

	w := do(h, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8088/login", nil))

	for k, want := range map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "no-referrer",
	} {
		if got := w.Header().Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Errorf("CSP = %q", w.Header().Get("Content-Security-Policy"))
	}
}

// --- request guards -----------------------------------------------------------

func TestLoopbackServerRejectsForeignHosts(t *testing.T) {
	h, _ := newHandler(t)
	r := bearer(rpc(`{"method":"system.Info","args":[]}`))
	r.Host = "attacker.example:8088" // DNS rebinding

	if w := do(h, r); w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", w.Code)
	}
}

func TestRemoteServerAcceptsAnyHost(t *testing.T) {
	h, _ := newHandler(t, func(c *web.Config) { c.AllowAnyHost = true })
	r := bearer(rpc(`{"method":"system.Info","args":[]}`))
	r.Host = "app.example.com"

	if w := do(h, r); w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
}

func TestCrossSiteRequestsAreRejectedEvenWithACookie(t *testing.T) {
	h, _ := newHandler(t)
	c := login(t, h)
	for name, set := range map[string]func(*http.Request){
		"foreign origin":   func(r *http.Request) { r.Header.Set("Origin", "http://attacker.example") },
		"sec-fetch-site":   func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") },
		"other local port": func(r *http.Request) { r.Header.Set("Origin", "http://127.0.0.1:9999") },
	} {
		t.Run(name, func(t *testing.T) {
			r := rpc(`{"method":"system.Info","args":[]}`)
			r.AddCookie(c)
			set(r)

			if w := do(h, r); w.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want 403", w.Code)
			}
		})
	}
}

func TestSameOriginRequestsPass(t *testing.T) {
	h, _ := newHandler(t)
	c := login(t, h)
	r := rpc(`{"method":"system.Info","args":[]}`)
	r.AddCookie(c)
	r.Header.Set("Origin", "http://127.0.0.1:8088")
	r.Header.Set("Sec-Fetch-Site", "same-origin")

	if w := do(h, r); w.Code != http.StatusOK {
		t.Fatalf("status = %d, body %q", w.Code, w.Body.String())
	}
}

func TestLoginRejectsCrossSiteForms(t *testing.T) {
	h, _ := newHandler(t)
	r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8088/api/auth/login", strings.NewReader("token="+token))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Origin", "http://attacker.example")

	if w := do(h, r); w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", w.Code)
	}
}

// --- rpc --------------------------------------------------------------------

func TestRPCPassesArgumentsAndReturnsJSON(t *testing.T) {
	h, _ := newHandler(t)

	w := do(h, bearer(rpc(`{"method":"echo.Twice","args":[21]}`)))

	if w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != "42" {
		t.Fatalf("status = %d, body %q", w.Code, w.Body.String())
	}
}

func TestRPCErrors(t *testing.T) {
	h, _ := newHandler(t)
	for name, tc := range map[string]struct {
		body string
		want int
	}{
		"unknown method":   {`{"method":"os.Exec","args":[]}`, http.StatusNotFound},
		"missing argument": {`{"method":"echo.Twice","args":[]}`, http.StatusBadRequest},
		"extra argument":   {`{"method":"system.Info","args":[1]}`, http.StatusBadRequest},
		"wrong type":       {`{"method":"echo.Twice","args":["x"]}`, http.StatusBadRequest},
		"invalid JSON":     {`{`, http.StatusBadRequest},
		"method failed":    {`{"method":"echo.Fail","args":[]}`, http.StatusInternalServerError},
	} {
		t.Run(name, func(t *testing.T) {
			w := do(h, bearer(rpc(tc.body)))

			if w.Code != tc.want {
				t.Fatalf("status = %d, want %d (body %q)", w.Code, tc.want, w.Body.String())
			}
			var e struct{ Error string }
			if err := json.Unmarshal(w.Body.Bytes(), &e); err != nil || e.Error == "" {
				t.Fatalf("body = %q, want {\"error\": ...}", w.Body.String())
			}
		})
	}
}

func TestRPCOnlyAcceptsPOST(t *testing.T) {
	h, _ := newHandler(t)
	r := bearer(httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8088/api/rpc", nil))

	if w := do(h, r); w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", w.Code)
	}
}

func TestRPCRejectsOversizedBodies(t *testing.T) {
	h, _ := newHandler(t)
	big := `{"method":"echo.Twice","args":["` + strings.Repeat("x", 2<<20) + `"]}`

	if w := do(h, bearer(rpc(big))); w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", w.Code)
	}
}

// --- events -------------------------------------------------------------------

func TestEventsRequireAuth(t *testing.T) {
	h, _ := newHandler(t)

	w := do(h, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8088/api/events", nil))

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
}

func TestEventsStreamPublishedEvents(t *testing.T) {
	h, hub := newHandler(t, func(c *web.Config) { c.AllowAnyHost = true })
	srv := httptest.NewServer(h)
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/api/events", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK || res.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("status = %d, type %q", res.StatusCode, res.Header.Get("Content-Type"))
	}

	lines := bufio.NewScanner(res.Body)
	waitFor := func(want string) {
		t.Helper()
		for lines.Scan() {
			if lines.Text() == want {
				return
			}
		}
		t.Fatalf("stream ended before %q (%v)", want, lines.Err())
	}
	waitFor("event: ready")
	hub.Publish("settings:changed", map[string]string{"theme": "dark"})
	waitFor("event: settings:changed")
	if !lines.Scan() || lines.Text() != `data: {"theme":"dark"}` {
		t.Fatalf("data line = %q", lines.Text())
	}
}

func TestHubDropsEventsForSlowSubscribersWithoutBlocking(t *testing.T) {
	hub := web.NewHub()
	defer hub.Close()
	ch, cancel, err := hub.Subscribe()
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()

	done := make(chan struct{})
	go func() {
		for range 1000 {
			hub.Publish("tick", 1)
		}
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Publish blocked on a subscriber that is not reading")
	}
	if len(ch) == 0 {
		t.Fatal("subscriber should still have buffered events")
	}
}

func TestHubCloseEndsSubscriptions(t *testing.T) {
	hub := web.NewHub()
	ch, cancel, _ := hub.Subscribe()
	defer cancel()

	hub.Close()

	if _, open := <-ch; open {
		t.Fatal("channel must be closed after Close")
	}
	if _, _, err := hub.Subscribe(); err == nil {
		t.Fatal("Subscribe after Close must fail")
	}
	hub.Publish("x", 1) // must not panic
}

func TestHubLimitsSubscribers(t *testing.T) {
	hub := web.NewHub()
	defer hub.Close()
	for range web.MaxSubscribers {
		if _, _, err := hub.Subscribe(); err != nil {
			t.Fatal(err)
		}
	}

	if _, _, err := hub.Subscribe(); err == nil {
		t.Fatal("expected an error past MaxSubscribers")
	}
}

func TestAnEmptyTokenAuthorizesNothing(t *testing.T) {
	h, _ := newHandler(t, func(c *web.Config) { c.Token = "" })
	r := rpc(`{"method":"system.Info","args":[]}`)
	r.Header.Set("Authorization", "Bearer ")
	forged := rpc(`{"method":"system.Info","args":[]}`)
	forged.AddCookie(&http.Cookie{Name: "app_session", Value: "x"})

	for _, req := range []*http.Request{r, forged} {
		if w := do(h, req); w.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", w.Code)
		}
	}
}

func TestNewTokenIsLongAndRandom(t *testing.T) {
	a, b := web.NewToken(), web.NewToken()
	if len(a) < 43 || a == b { // ≥ 256 bits in base32
		t.Fatalf("tokens %q, %q", a, b)
	}
}

func TestLoopbackServerBehindAProxyAcceptsItsPublicHost(t *testing.T) {
	h, _ := newHandler(t, func(c *web.Config) { c.PublicHosts = []string{"app.example.com"} })
	ok := bearer(rpc(`{"method":"system.Info","args":[]}`))
	ok.Host = "app.example.com"
	ok.Header.Set("Origin", "https://app.example.com")
	other := bearer(rpc(`{"method":"system.Info","args":[]}`))
	other.Host = "attacker.example"

	if w := do(h, ok); w.Code != http.StatusOK {
		t.Fatalf("public host: status = %d, body %q", w.Code, w.Body.String())
	}
	if w := do(h, other); w.Code != http.StatusForbidden {
		t.Fatalf("other host: status = %d, want 403", w.Code)
	}
}

// The Wails runtime in the shared bundle always loads /wails/custom.js.
func TestWailsCustomScriptIsAnEmptyScript(t *testing.T) {
	h, _ := newHandler(t)

	w := do(h, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8088/wails/custom.js", nil))

	if w.Code != http.StatusOK || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/javascript") || w.Body.Len() != 0 {
		t.Fatalf("status = %d, type %q, body %q", w.Code, w.Header().Get("Content-Type"), w.Body.String())
	}
}
