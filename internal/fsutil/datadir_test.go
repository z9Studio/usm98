package fsutil_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/luviaGroup/go-boilerplate/internal/fsutil"
)

func TestDataDirUsesUserConfigDir(t *testing.T) {
	base, err := os.UserConfigDir()
	if err != nil {
		t.Skip("no user config dir on this machine")
	}

	if got, want := fsutil.UserDataDir("com.example.demo"), filepath.Join(base, "com.example.demo"); got != want {
		t.Fatalf("UserDataDir() = %q, want %q", got, want)
	}
}

func TestDataDirFallsBackWhenConfigDirIsUnavailable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("UserConfigDir reads %AppData% on Windows")
	}
	t.Setenv("HOME", "")
	t.Setenv("XDG_CONFIG_HOME", "")

	got := fsutil.UserDataDir("com.example.demo")

	if want := filepath.Join(os.TempDir(), "com.example.demo"); got != want {
		t.Fatalf("UserDataDir() = %q, want fallback %q", got, want)
	}
}
