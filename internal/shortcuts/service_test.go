package shortcuts

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// fakeRegistrar mimics the OS: some accelerators are taken by other apps.
type fakeRegistrar struct {
	bound map[string]func()
	taken map[string]bool
}

func newRegistrar(taken ...string) *fakeRegistrar {
	r := &fakeRegistrar{bound: map[string]func(){}, taken: map[string]bool{}}
	for _, a := range taken {
		r.taken[a] = true
	}
	return r
}

func (r *fakeRegistrar) Register(accel string, fn func()) error {
	if r.taken[accel] {
		return errors.New("already registered by another application")
	}
	r.bound[accel] = fn
	return nil
}

func (r *fakeRegistrar) Unregister(accel string) error { delete(r.bound, accel); return nil }

var fired []string

func actions() []Action {
	return []Action{
		{ID: "spotlight", Default: "CmdOrCtrl+Shift+Space", Run: func() { fired = append(fired, "spotlight") }},
		{ID: "showApp", Default: "CmdOrCtrl+Shift+K", Run: func() { fired = append(fired, "showApp") }},
	}
}

func newService(t *testing.T) (*Service, *fakeRegistrar, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "shortcuts.json")
	reg := newRegistrar()
	svc := NewService(path, actions())
	svc.Start(reg)
	return svc, reg, path
}

func TestStartRegistersDefaults(t *testing.T) {
	_, reg, _ := newService(t)
	fired = nil

	reg.bound["CmdOrCtrl+Shift+Space"]()

	if len(reg.bound) != 2 || len(fired) != 1 || fired[0] != "spotlight" {
		t.Fatalf("bound=%v fired=%v", reg.bound, fired)
	}
}

func TestSetRebindsAndPersists(t *testing.T) {
	svc, reg, path := newService(t)

	if err := svc.Set("spotlight", "Alt+Space"); err != nil {
		t.Fatal(err)
	}
	if _, old := reg.bound["CmdOrCtrl+Shift+Space"]; old {
		t.Fatal("old accelerator must be released")
	}
	if _, ok := reg.bound["Alt+Space"]; !ok {
		t.Fatal("new accelerator not registered")
	}

	// A fresh start (next launch) restores the saved binding.
	reg2 := newRegistrar()
	NewService(path, actions()).Start(reg2)
	if _, ok := reg2.bound["Alt+Space"]; !ok {
		t.Fatalf("saved binding not restored: %v", reg2.bound)
	}
}

func TestFailedRegistrationKeepsTheOldBinding(t *testing.T) {
	svc, reg, _ := newService(t)
	reg.taken["Alt+Space"] = true

	err := svc.Set("spotlight", "Alt+Space")

	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
	if _, ok := reg.bound["CmdOrCtrl+Shift+Space"]; !ok {
		t.Fatal("kora bug: the old shortcut was lost after a failed rebind")
	}
	if got := svc.List()[0].Accelerator; got != "CmdOrCtrl+Shift+Space" {
		t.Fatalf("List() shows %q, want the still-active old binding", got)
	}
}

func TestSetRejectsInvalidUnknownAndConflicting(t *testing.T) {
	svc, _, _ := newService(t)

	if err := svc.Set("spotlight", "Space"); !errors.Is(err, ErrInvalidAccelerator) {
		t.Errorf("no modifier: err = %v", err)
	}
	if err := svc.Set("spotlight", "CmdOrCtrl+Shift"); !errors.Is(err, ErrInvalidAccelerator) {
		t.Errorf("no key: err = %v", err)
	}
	if err := svc.Set("nope", "Alt+X"); !errors.Is(err, ErrUnknownAction) {
		t.Errorf("unknown id: err = %v", err)
	}
	if err := svc.Set("spotlight", "CmdOrCtrl+Shift+K"); !errors.Is(err, ErrConflict) {
		t.Errorf("duplicate: err = %v", err)
	}
}

func TestResetRestoresTheDefault(t *testing.T) {
	svc, reg, _ := newService(t)
	_ = svc.Set("spotlight", "Alt+Space")

	if err := svc.Reset("spotlight"); err != nil {
		t.Fatal(err)
	}
	if _, ok := reg.bound["CmdOrCtrl+Shift+Space"]; !ok {
		t.Fatal("default not re-registered")
	}
}

func TestStartFallsBackToTheDefaultWhenTheSavedOneIsTaken(t *testing.T) {
	svc, _, path := newService(t)
	_ = svc.Set("spotlight", "Alt+Space")

	reg := newRegistrar("Alt+Space") // another app grabbed it since
	NewService(path, actions()).Start(reg)

	if _, ok := reg.bound["CmdOrCtrl+Shift+Space"]; !ok {
		t.Fatalf("expected fallback to default, bound=%v", reg.bound)
	}
}

func TestSavedFileIsPrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions")
	}
	svc, _, path := newService(t)
	_ = svc.Set("spotlight", "Alt+Space")

	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("perm = %v, err = %v; want 0600", info.Mode().Perm(), err)
	}
}
