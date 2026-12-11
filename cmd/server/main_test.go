package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// The server must run on a VPS with no display: no Wails, no cgo.
func TestServerBinaryIsPureGo(t *testing.T) {
	cmd := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}} {{if .CgoFiles}}CGO{{end}}", ".")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS=linux")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, out)
	}
	for line := range strings.Lines(string(out)) {
		if strings.Contains(line, "wailsapp") || strings.Contains(line, "internal/desktop") || strings.Contains(line, "internal/app ") {
			t.Errorf("desktop dependency in the server: %s", strings.TrimSpace(line))
		}
	}
}

func TestConfigFromFlagsAndEnv(t *testing.T) {
	t.Setenv("APP_ADDR", "0.0.0.0:9000")
	t.Setenv("APP_ALLOW_REMOTE", "1")
	t.Setenv("APP_TOKEN", "from-env")
	t.Setenv("APP_DATA_DIR", "/srv/app")
	t.Setenv("APP_PUBLIC_HOST", "app.example.com, www.example.com")

	opts, err := parseOptions([]string{"-addr", "127.0.0.1:7000"})
	if err != nil {
		t.Fatal(err)
	}

	if opts.Addr != "127.0.0.1:7000" { // flags beat env
		t.Errorf("Addr = %q", opts.Addr)
	}
	if !opts.AllowRemote || opts.Token != "from-env" || opts.DataDir != "/srv/app" {
		t.Errorf("opts = %+v", opts)
	}
	if len(opts.PublicHosts) != 2 || opts.PublicHosts[0] != "app.example.com" || opts.PublicHosts[1] != "www.example.com" {
		t.Errorf("PublicHosts = %q", opts.PublicHosts)
	}
}

func TestDefaultsAreLoopbackOnly(t *testing.T) {
	for _, k := range []string{"APP_ADDR", "APP_ALLOW_REMOTE", "APP_TOKEN", "APP_DATA_DIR", "APP_PUBLIC_HOST"} {
		t.Setenv(k, "")
	}

	opts, err := parseOptions(nil)
	if err != nil {
		t.Fatal(err)
	}

	if opts.Addr != "127.0.0.1:8088" || opts.AllowRemote || opts.DataDir == "" || len(opts.PublicHosts) != 0 {
		t.Errorf("opts = %+v", opts)
	}
}
