package headless_test

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/luviaGroup/go-boilerplate/internal/headless"
)

const token = "headless-test-token-0123456789abcdef"

func start(t *testing.T, opts headless.Options) (base string, stop func() error) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if opts.DataDir == "" {
		opts.DataDir = t.TempDir()
	}
	if opts.Assets == nil {
		opts.Assets = fstest.MapFS{"index.html": {Data: []byte("<html></html>")}}
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- headless.Serve(ctx, ln, opts) }()
	stop = sync.OnceValue(func() error {
		cancel()
		select {
		case err := <-done:
			return err
		case <-time.After(5 * time.Second):
			return errors.New("Serve did not return after cancel")
		}
	})
	t.Cleanup(func() { _ = stop() })
	base = "http://" + ln.Addr().String()
	waitHealthy(t, base)
	return base, stop
}

func waitHealthy(t *testing.T, base string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if res, err := http.Get(base + "/health"); err == nil {
			res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("server never became healthy")
}

func call(t *testing.T, base, tok, body string) (int, string) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, base+"/api/rpc", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+tok)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, strings.TrimSpace(string(b))
}

func TestServeExposesTheBrowserSafeServices(t *testing.T) {
	base, _ := start(t, headless.Options{Name: "Demo", Version: "1.0.0", Token: token})

	code, body := call(t, base, token, `{"method":"system.Info","args":[]}`)
	if code != http.StatusOK || !strings.Contains(body, `"name":"Demo"`) || !strings.Contains(body, `"os":"`+runtime.GOOS+`"`) {
		t.Fatalf("system.Info = %d %s", code, body)
	}

	code, body = call(t, base, token, `{"method":"settings.Update","args":[{"theme":"dark","hideDockIcon":false}]}`)
	if code != http.StatusOK {
		t.Fatalf("settings.Update = %d %s", code, body)
	}
	if code, body = call(t, base, token, `{"method":"settings.Get","args":[]}`); !strings.Contains(body, `"theme":"dark"`) {
		t.Fatalf("settings.Get = %d %s, want the saved theme", code, body)
	}
}

func TestServeDoesNotExposeDesktopOnlyServices(t *testing.T) {
	base, _ := start(t, headless.Options{Token: token})

	for _, m := range []string{"startup.SetLaunchAtLogin", "shortcuts.Set", "desktop.OpenMain", "notify.Notify"} {
		if code, _ := call(t, base, token, `{"method":"`+m+`","args":[]}`); code != http.StatusNotFound {
			t.Errorf("%s = %d, want 404", m, code)
		}
	}
}

func TestSettingsChangesReachEventStreams(t *testing.T) {
	base, _ := start(t, headless.Options{Token: token})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/events", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	lines := bufio.NewScanner(res.Body)
	for lines.Scan() && lines.Text() != "event: ready" {
	}

	call(t, base, token, `{"method":"settings.Update","args":[{"theme":"light","hideDockIcon":false}]}`)

	for lines.Scan() {
		if lines.Text() == "event: settings:changed" {
			return
		}
	}
	t.Fatalf("no settings:changed event (%v)", lines.Err())
}

func TestServeShutsDownWithOpenEventStreams(t *testing.T) {
	base, stop := start(t, headless.Options{Token: token})
	req, _ := http.NewRequest(http.MethodGet, base+"/api/events", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	if err := stop(); err != nil {
		t.Fatal(err)
	}
}

func TestGeneratedTokenIsWrittenToAPrivateFile(t *testing.T) {
	dir := t.TempDir()
	base, _ := start(t, headless.Options{DataDir: dir})

	path := filepath.Join(dir, headless.TokenFile)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
			t.Fatalf("token file mode = %v, want 0600", fi.Mode().Perm())
		}
	}
	if code, _ := call(t, base, strings.TrimSpace(string(data)), `{"method":"system.Info","args":[]}`); code != http.StatusOK {
		t.Fatalf("the token from the file is rejected: %d", code)
	}
}

func TestAProvidedTokenIsNotWrittenToDisk(t *testing.T) {
	dir := t.TempDir()
	start(t, headless.Options{DataDir: dir, Token: token})

	if _, err := os.Stat(filepath.Join(dir, headless.TokenFile)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("token file stat err = %v, want not-exist", err)
	}
}

func TestRunRefusesAPublicAddressWithoutOptIn(t *testing.T) {
	err := headless.Run(context.Background(), headless.Options{Addr: "0.0.0.0:0", Token: token, DataDir: t.TempDir()})

	if !errors.Is(err, headless.ErrPublicAddr) {
		t.Fatalf("Run() error = %v, want ErrPublicAddr", err)
	}
}

func TestRunRefusesAShortToken(t *testing.T) {
	err := headless.Run(context.Background(), headless.Options{Addr: "127.0.0.1:0", Token: "short", DataDir: t.TempDir()})

	if !errors.Is(err, headless.ErrWeakToken) {
		t.Fatalf("Run() error = %v, want ErrWeakToken", err)
	}
}

func TestIsLoopback(t *testing.T) {
	for addr, want := range map[string]bool{
		"127.0.0.1:8088": true,
		"localhost:8088": true,
		"[::1]:8088":     true,
		":8088":          false, // all interfaces
		"0.0.0.0:8088":   false,
		"10.0.0.5:8088":  false,
	} {
		if got := headless.IsLoopback(addr); got != want {
			t.Errorf("IsLoopback(%q) = %v, want %v", addr, got, want)
		}
	}
}

func TestAGeneratedTokenSurvivesRestarts(t *testing.T) {
	dir := t.TempDir()
	_, stop := start(t, headless.Options{DataDir: dir})
	first, _ := os.ReadFile(filepath.Join(dir, headless.TokenFile))
	if err := stop(); err != nil {
		t.Fatal(err)
	}

	start(t, headless.Options{DataDir: dir})

	if again, _ := os.ReadFile(filepath.Join(dir, headless.TokenFile)); string(again) != string(first) {
		t.Fatal("restarting must reuse the token so signed-in browsers stay signed in")
	}
}
