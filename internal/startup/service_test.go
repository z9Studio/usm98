package startup

import (
	"errors"
	"slices"
	"testing"
)

type fakeAutostart struct {
	enabled  bool
	args     []string
	failWith error
}

func (f *fakeAutostart) Enable(args []string) error {
	if f.failWith != nil {
		return f.failWith
	}
	f.enabled, f.args = true, args
	return nil
}
func (f *fakeAutostart) Disable() error           { f.enabled = false; return f.failWith }
func (f *fakeAutostart) IsEnabled() (bool, error) { return f.enabled, nil }

func TestEnableRegistersTheLoginItemWithTheAutostartFlag(t *testing.T) {
	fake := &fakeAutostart{}
	svc := NewService(func() Autostarter { return fake }, "--autostart")

	if err := svc.SetLaunchAtLogin(true); err != nil {
		t.Fatal(err)
	}

	on, _ := svc.LaunchAtLogin()
	if !on || !slices.Equal(fake.args, []string{"--autostart"}) {
		t.Fatalf("enabled=%v args=%v, want true [--autostart]", on, fake.args)
	}
}

func TestDisableRemovesTheLoginItem(t *testing.T) {
	fake := &fakeAutostart{enabled: true}
	svc := NewService(func() Autostarter { return fake }, "--autostart")

	if err := svc.SetLaunchAtLogin(false); err != nil {
		t.Fatal(err)
	}
	if on, _ := svc.LaunchAtLogin(); on {
		t.Fatal("still enabled")
	}
}

func TestErrorsFromTheOSAreReported(t *testing.T) {
	fake := &fakeAutostart{failWith: errors.New("denied")}
	svc := NewService(func() Autostarter { return fake }, "--autostart")

	if err := svc.SetLaunchAtLogin(true); err == nil {
		t.Fatal("want error")
	}
}

func TestUnavailableBeforeTheAppRuns(t *testing.T) {
	svc := NewService(func() Autostarter { return nil }, "--autostart")

	if _, err := svc.LaunchAtLogin(); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
}
