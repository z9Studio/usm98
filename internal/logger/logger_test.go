package logger

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewWritesJSONToTheLogFileAndTextToStderr(t *testing.T) {
	dir := t.TempDir()
	var stderr bytes.Buffer

	log, closeFn, err := New(Options{Dir: dir, Stderr: &stderr})
	if err != nil {
		t.Fatal(err)
	}
	log.Info("app started", "version", "1.2.3")
	log.Debug("noisy detail")
	closeFn()

	data, err := os.ReadFile(filepath.Join(dir, "logs", "app.log"))
	if err != nil {
		t.Fatal(err)
	}
	var rec map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(data), &rec); err != nil {
		t.Fatalf("log line is not JSON: %q", data)
	}
	if rec["msg"] != "app started" || rec["version"] != "1.2.3" {
		t.Fatalf("record = %v", rec)
	}
	if !strings.Contains(stderr.String(), "app started") {
		t.Fatalf("stderr = %q", stderr.String())
	}
	if strings.Contains(string(data), "noisy detail") {
		t.Fatal("debug must be off unless Debug is set")
	}
}

func TestDebugLevel(t *testing.T) {
	dir := t.TempDir()
	log, closeFn, err := New(Options{Dir: dir, Debug: true})
	if err != nil {
		t.Fatal(err)
	}
	log.Debug("noisy detail")
	closeFn()

	data, _ := os.ReadFile(filepath.Join(dir, "logs", "app.log"))
	if !strings.Contains(string(data), "noisy detail") {
		t.Fatal("debug records missing with Debug: true")
	}
}

func TestAtLeastDropsRecordsBelowTheLevel(t *testing.T) {
	dir := t.TempDir()
	log, closeFn, err := New(Options{Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	quiet := AtLeast(log, slog.LevelWarn)

	quiet.Info("asset request")   // framework chatter: dropped
	quiet.Warn("webview crashed") // kept
	log.Info("app event")         // the app's own logger is unaffected
	closeFn()

	data, _ := os.ReadFile(filepath.Join(dir, "logs", "app.log"))
	got := string(data)
	if strings.Contains(got, "asset request") || !strings.Contains(got, "webview crashed") || !strings.Contains(got, "app event") {
		t.Fatalf("log =\n%s", got)
	}
}
