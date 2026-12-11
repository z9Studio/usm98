package logger

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRotatingFileAppendsUntilTheLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logs", "app.log")
	w, err := openRotating(path, 20)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()

	w.Write([]byte("0123456789\n")) // 11 bytes
	w.Write([]byte("abc\n"))        // 15 bytes, still under 20

	data, _ := os.ReadFile(path)
	if string(data) != "0123456789\nabc\n" {
		t.Fatalf("app.log = %q", data)
	}
	if _, err := os.Stat(path + ".1"); !os.IsNotExist(err) {
		t.Fatal("rotated too early")
	}
}

func TestRotatingFileKeepsOneBackup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	w, err := openRotating(path, 20)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()

	w.Write([]byte("first-line-123456\n")) // 18 bytes
	w.Write([]byte("second-line-12345\n")) // would exceed 20 → rotate
	w.Write([]byte("third-line-123456\n")) // rotate again; only one backup kept

	cur, _ := os.ReadFile(path)
	old, _ := os.ReadFile(path + ".1")
	if string(cur) != "third-line-123456\n" || string(old) != "second-line-12345\n" {
		t.Fatalf("app.log=%q app.log.1=%q", cur, old)
	}
}

func TestRotatingFileContinuesAnExistingLog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	os.WriteFile(path, []byte(strings.Repeat("x", 15)), 0o600)

	w, err := openRotating(path, 20)
	if err != nil {
		t.Fatal(err)
	}
	w.Write([]byte("yyyyyyyy\n")) // 15+9 > 20 → rotate first
	w.Close()

	if old, _ := os.ReadFile(path + ".1"); len(old) != 15 {
		t.Fatalf("existing content should be rotated out, backup=%q", old)
	}
}

func TestLogFilesArePrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions")
	}
	path := filepath.Join(t.TempDir(), "app.log")
	w, _ := openRotating(path, 1024)
	w.Write([]byte("x\n"))
	w.Close()

	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("perm = %o, want 600", info.Mode().Perm())
	}
}
