package settings_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"github.com/luviaGroup/go-boilerplate/internal/settings"
)

func newService(t *testing.T) (*settings.Service, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "settings.json")
	return settings.NewService(path), path
}

func TestGetReturnsDefaultsWhenNothingSaved(t *testing.T) {
	svc, _ := newService(t)

	got, err := svc.Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got != settings.Defaults() {
		t.Fatalf("Get() = %+v, want defaults %+v", got, settings.Defaults())
	}
	if got.Theme != settings.ThemeSystem {
		t.Fatalf("default theme = %q, want %q", got.Theme, settings.ThemeSystem)
	}
}

func TestUpdatePersistsAcrossInstances(t *testing.T) {
	svc, path := newService(t)

	saved, err := svc.Update(settings.Settings{Theme: settings.ThemeDark})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if saved.Theme != settings.ThemeDark {
		t.Fatalf("Update() returned theme %q, want %q", saved.Theme, settings.ThemeDark)
	}

	got, err := settings.NewService(path).Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.Theme != settings.ThemeDark {
		t.Fatalf("reloaded theme = %q, want %q", got.Theme, settings.ThemeDark)
	}
}

func TestUpdateCreatesMissingDataDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "dir", "settings.json")

	if _, err := settings.NewService(path).Update(settings.Settings{Theme: settings.ThemeLight}); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
}

func TestUpdateRejectsUnknownTheme(t *testing.T) {
	svc, _ := newService(t)

	_, err := svc.Update(settings.Settings{Theme: "neon"})
	if !errors.Is(err, settings.ErrInvalidTheme) {
		t.Fatalf("Update() error = %v, want ErrInvalidTheme", err)
	}

	got, _ := svc.Get()
	if got != settings.Defaults() {
		t.Fatalf("invalid update was persisted: %+v", got)
	}
}

func TestGetFallsBackToDefaultsWhenFileIsCorrupt(t *testing.T) {
	svc, path := newService(t)
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := svc.Get()
	if err != nil {
		t.Fatalf("Get() error = %v, want nil (app must stay usable)", err)
	}
	if got != settings.Defaults() {
		t.Fatalf("Get() = %+v, want defaults", got)
	}
}

func TestGetReplacesUnknownThemeFromFileWithDefault(t *testing.T) {
	svc, path := newService(t)
	if err := os.WriteFile(path, []byte(`{"theme":"neon"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := svc.Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.Theme != settings.ThemeSystem {
		t.Fatalf("theme = %q, want %q", got.Theme, settings.ThemeSystem)
	}
}

func TestCorruptFileIsRepairedByNextUpdate(t *testing.T) {
	svc, path := newService(t)
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.Update(settings.Settings{Theme: settings.ThemeDark}); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	got, err := settings.NewService(path).Get()
	if err != nil || got.Theme != settings.ThemeDark {
		t.Fatalf("after repair Get() = %+v, %v; want dark, nil", got, err)
	}
}

func TestConcurrentUpdatesLeaveAValidFile(t *testing.T) {
	svc, path := newService(t)
	themes := []settings.Theme{settings.ThemeLight, settings.ThemeDark, settings.ThemeSystem}

	var wg sync.WaitGroup
	for i := range 30 {
		wg.Go(func() {
			if _, err := svc.Update(settings.Settings{Theme: themes[i%len(themes)]}); err != nil {
				t.Errorf("Update() error = %v", err)
			}
		})
	}
	wg.Wait()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var got settings.Settings
	if err := json.Unmarshal(data, &got); err != nil || !got.Theme.Valid() {
		t.Fatalf("file after concurrent writes = %q (err %v), want valid settings", data, err)
	}
}

func TestGetFallsBackToDefaultsWhenFileIsUnreadable(t *testing.T) {
	svc, path := newService(t)
	// A directory where the file should be: ReadFile fails with a non-NotExist error,
	// like a settings.json left owned by root after a sudo run.
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}

	got, err := svc.Get()
	if err != nil {
		t.Fatalf("Get() error = %v, want nil (app must still start)", err)
	}
	if got != settings.Defaults() {
		t.Fatalf("Get() = %+v, want defaults", got)
	}
	if _, err := svc.Update(settings.Settings{Theme: settings.ThemeDark}); err == nil {
		t.Fatal("Update() error = nil, want the write failure reported to the UI")
	}
}

func TestUpdateCreatesPrivateDataDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions")
	}
	dir := filepath.Join(t.TempDir(), "appdata")

	if _, err := settings.NewService(filepath.Join(dir, "settings.json")).Update(settings.Defaults()); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o700 {
		t.Fatalf("data dir perm = %o, want 700 (per-user app data)", perm)
	}
}

func TestUpdateNotifiesListenersWithTheSavedSettings(t *testing.T) {
	var got []settings.Settings
	path := filepath.Join(t.TempDir(), "settings.json")
	svc := settings.NewService(path, settings.WithOnChange(func(s settings.Settings) { got = append(got, s) }))

	if _, err := svc.Update(settings.Settings{Theme: settings.ThemeDark}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Update(settings.Settings{Theme: "neon"}); err == nil {
		t.Fatal("want validation error")
	}
	if _, err := svc.Get(); err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || got[0].Theme != settings.ThemeDark {
		t.Fatalf("notifications = %+v, want exactly one with dark (failed updates and reads don't notify)", got)
	}
}

func TestHideDockIconPersistsAndDefaultsToShown(t *testing.T) {
	svc, path := newService(t)
	if settings.Defaults().HideDockIcon {
		t.Fatal("the Dock icon must be shown by default")
	}

	if _, err := svc.Update(settings.Settings{Theme: settings.ThemeDark, HideDockIcon: true}); err != nil {
		t.Fatal(err)
	}

	got, _ := settings.NewService(path).Get()
	if !got.HideDockIcon || got.Theme != settings.ThemeDark {
		t.Fatalf("reloaded = %+v", got)
	}
}

func TestOldSettingsFilesStillLoad(t *testing.T) {
	svc, path := newService(t)
	if err := os.WriteFile(path, []byte(`{"theme":"light"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := svc.Get()
	if err != nil || got.Theme != settings.ThemeLight || got.HideDockIcon {
		t.Fatalf("Get() = %+v, %v", got, err)
	}
}
