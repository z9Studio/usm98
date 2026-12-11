package desktop

import (
	"errors"
	"testing"
)

type fakeLifecycle struct {
	shown  []string
	hidden int
}

func (f *fakeLifecycle) Show(url string) { f.shown = append(f.shown, url) }
func (f *fakeLifecycle) Hide()           { f.hidden++ }

func newService() (*Service, *fakeLifecycle, *fakeLifecycle) {
	main, spot := &fakeLifecycle{}, &fakeLifecycle{}
	return &Service{main: main, spotlight: spot}, main, spot
}

func TestOpenMainHidesSpotlightAndShowsTheRoute(t *testing.T) {
	svc, main, spot := newService()

	if err := svc.OpenMain("/settings?tab=general"); err != nil {
		t.Fatalf("OpenMain() error = %v", err)
	}

	if spot.hidden != 1 || len(main.shown) != 1 || main.shown[0] != "/settings?tab=general" {
		t.Fatalf("spotlight hidden=%d, main shown=%v", spot.hidden, main.shown)
	}
}

func TestOpenMainWithEmptyPathJustShowsTheWindow(t *testing.T) {
	svc, main, _ := newService()

	if err := svc.OpenMain(""); err != nil {
		t.Fatal(err)
	}
	if len(main.shown) != 1 || main.shown[0] != "" {
		t.Fatalf("main shown = %v, want [\"\"]", main.shown)
	}
}

func TestOpenMainRejectsNonAppPaths(t *testing.T) {
	for _, path := range []string{
		"https://evil.example",
		"//evil.example/x",
		"javascript:alert(1)",
		"settings",
		`/\evil.example`,
		"/ok\nbad",
	} {
		t.Run(path, func(t *testing.T) {
			svc, main, _ := newService()

			err := svc.OpenMain(path)

			if !errors.Is(err, ErrInvalidPath) {
				t.Fatalf("OpenMain(%q) error = %v, want ErrInvalidPath", path, err)
			}
			if len(main.shown) != 0 {
				t.Fatal("main window must not open for a rejected path")
			}
		})
	}
}

func TestHideSpotlight(t *testing.T) {
	svc, _, spot := newService()

	svc.HideSpotlight()

	if spot.hidden != 1 {
		t.Fatalf("hidden = %d, want 1", spot.hidden)
	}
}

func TestSetBadgeFormatsTheUnreadCount(t *testing.T) {
	var labels []string
	svc := &Service{main: &fakeLifecycle{}, spotlight: &fakeLifecycle{}, badge: func(l string) { labels = append(labels, l) }}

	for _, n := range []int{3, 0, 150} {
		if err := svc.SetBadge(n); err != nil {
			t.Fatal(err)
		}
	}
	if err := svc.SetBadge(-1); err == nil {
		t.Error("negative count must be rejected")
	}

	want := []string{"3", "", "99+"}
	for i := range want {
		if labels[i] != want[i] {
			t.Fatalf("labels = %q, want %q", labels, want)
		}
	}
}
