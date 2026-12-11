package app_test

import (
	"path/filepath"
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/luviaGroup/go-boilerplate/internal/app"
	"github.com/luviaGroup/go-boilerplate/internal/desktop"
	"github.com/luviaGroup/go-boilerplate/internal/settings"
	"github.com/luviaGroup/go-boilerplate/internal/shortcuts"
	"github.com/luviaGroup/go-boilerplate/internal/startup"
	"github.com/luviaGroup/go-boilerplate/internal/system"
)

func TestOptionsBindsFrontendServices(t *testing.T) {
	cfg := app.Config{Name: "Demo", Version: "0.1.0", DataDir: t.TempDir()}

	opts := app.Options(cfg, fstest.MapFS{}, app.NewShell(cfg))

	if opts.Name != "Demo" {
		t.Fatalf("Name = %q, want %q", opts.Name, "Demo")
	}
	var gotSystem, gotSettings, gotDesktop, gotStartup, gotShortcuts bool
	for _, svc := range opts.Services {
		switch svc.Instance().(type) {
		case *system.Service:
			gotSystem = true
		case *settings.Service:
			gotSettings = true
		case *desktop.Service:
			gotDesktop = true
		case *startup.Service:
			gotStartup = true
		case *shortcuts.UI:
			gotShortcuts = true
		}
	}
	if !gotSystem || !gotSettings || !gotDesktop || !gotStartup || !gotShortcuts {
		t.Fatalf("services bound: system=%v settings=%v desktop=%v startup=%v, want all", gotSystem, gotSettings, gotDesktop, gotStartup)
	}
}

func TestSettingsPathLivesInDataDir(t *testing.T) {
	cfg := app.Config{DataDir: "/data/demo"}

	if got, want := cfg.SettingsPath(), filepath.Join("/data/demo", "settings.json"); got != want {
		t.Fatalf("SettingsPath() = %q, want %q", got, want)
	}
}

func TestOptionsKeepTheAppAliveInTheTray(t *testing.T) {
	cfg := app.Config{Name: "Demo", DataDir: t.TempDir()}

	opts := app.Options(cfg, fstest.MapFS{}, app.NewShell(cfg))

	if opts.Mac.ApplicationShouldTerminateAfterLastWindowClosed {
		t.Error("macOS: closing the last window must not quit (app lives in the tray)")
	}
	if !opts.Windows.DisableQuitOnLastWindowClosed || !opts.Linux.DisableQuitOnLastWindowClosed {
		t.Error("Windows/Linux: closing the last window must not quit")
	}
}

func TestOptionsAllowASingleInstanceKeyedOnTheAppID(t *testing.T) {
	cfg := app.Config{Name: "Demo", ID: "com.example.demo", DataDir: t.TempDir()}

	opts := app.Options(cfg, fstest.MapFS{}, app.NewShell(cfg))

	if opts.SingleInstance == nil || opts.SingleInstance.UniqueID != "com.example.demo" {
		t.Fatalf("SingleInstance = %+v, want UniqueID com.example.demo", opts.SingleInstance)
	}
	if opts.SingleInstance.OnSecondInstanceLaunch == nil {
		t.Fatal("a second launch must surface the running app")
	}
}

func TestLaunchedAtLogin(t *testing.T) {
	if !app.LaunchedAtLogin([]string{"/app", app.AutostartFlag}) {
		t.Error("autostart flag must be detected")
	}
	if app.LaunchedAtLogin([]string{"/app"}) || app.LaunchedAtLogin([]string{"/app", "--autostartx"}) {
		t.Error("only the exact flag counts")
	}
}

// Every exported method of a bound service is callable from JS. Internal
// lifecycle methods must never be reachable from the webview.
func TestOnlyUIMethodsAreExposedToJS(t *testing.T) {
	cfg := app.Config{Name: "Demo", ID: "com.example.demo", DataDir: t.TempDir()}
	internalOnly := map[string]bool{"Run": true, "Clicked": true, "Start": true, "Attach": true}

	for _, svc := range app.Options(cfg, fstest.MapFS{}, app.NewShell(cfg)).Services {
		typ := reflect.TypeOf(svc.Instance())
		for i := range typ.NumMethod() {
			if name := typ.Method(i).Name; internalOnly[name] {
				t.Errorf("%s.%s is callable from JS", typ, name)
			}
		}
	}
}
