package app

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestMinimisedMainWindowIsOnlyDestroyedOnMacOS(t *testing.T) {
	// kora-os policy: on Windows/Linux the taskbar button would vanish and the
	// user would lose page state, so a minimised window is kept.
	if got := mainWindowLifecycle("darwin").DestroyWhenMinimisedAfter; got != 2*time.Minute {
		t.Errorf("darwin: %v, want 2m", got)
	}
	for _, goos := range []string{"windows", "linux"} {
		if got := mainWindowLifecycle(goos).DestroyWhenMinimisedAfter; got != 0 {
			t.Errorf("%s: %v, want 0 (never destroy minimised)", goos, got)
		}
	}
	if mainWindowLifecycle("windows").TrimMemoryAfterBlur == 0 {
		t.Error("blur trimming applies on every OS")
	}
}

func TestWebView2IsTunedForMemory(t *testing.T) {
	cfg := Config{Name: "Demo", ID: "com.example.demo", DataDir: t.TempDir()}

	win := Options(cfg, fstest.MapFS{}, NewShell(cfg)).Windows

	if win.WebviewUserDataPath != filepath.Join(cfg.DataDir, "webview2") {
		t.Errorf("WebviewUserDataPath = %q, want inside the app data dir", win.WebviewUserDataPath)
	}
	args := strings.Join(win.AdditionalBrowserArgs, " ")
	for _, want := range []string{"--renderer-process-limit=2", "--disable-background-networking", "--disable-sync"} {
		if !strings.Contains(args, want) {
			t.Errorf("AdditionalBrowserArgs missing %s: %v", want, win.AdditionalBrowserArgs)
		}
	}
}

func TestMainWindowIsFramelessWithNativeBehavioursOnWindows(t *testing.T) {
	cfg := Config{Name: "Demo"}

	win := MainWindow(cfg, "windows", true)

	if !win.Frameless {
		t.Error("Windows main window must be frameless (custom title bar + window controls)")
	}
	if !win.Windows.DisableMenu || !win.Windows.NonClientRegionSupport {
		t.Errorf("Windows options = %+v, want DisableMenu and NonClientRegionSupport", win.Windows)
	}
	if win.Windows.Theme != application.Dark {
		t.Errorf("Theme = %v, want Dark to match the app theme", win.Windows.Theme)
	}
	if mac := MainWindow(cfg, "darwin", true); mac.Frameless {
		t.Error("macOS keeps its native traffic lights (hidden-inset title bar)")
	}
}

func TestMainWindowBackgroundMatchesTheTheme(t *testing.T) {
	dark := MainWindow(Config{}, "windows", true).BackgroundColour
	light := MainWindow(Config{}, "windows", false).BackgroundColour

	if dark == light || dark.Red > 32 || light.Red < 224 {
		t.Fatalf("dark=%+v light=%+v: background must follow the theme to avoid a flash", dark, light)
	}
	if !slices.Contains([]application.Theme{application.Light}, MainWindow(Config{}, "windows", false).Windows.Theme) {
		t.Error("light theme expected for light background")
	}
}
