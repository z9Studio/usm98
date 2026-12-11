package desktop

import (
	"sync"
	"testing"
	"time"
)

// fakeWindow records what the lifecycle asked a native window to do.
type fakeWindow struct {
	url       string
	visible   bool
	focused   int
	destroyed bool
	navigated []string
}

func (w *fakeWindow) Show()                { w.visible = true }
func (w *fakeWindow) Hide()                { w.visible = false }
func (w *fakeWindow) Focus()               { w.focused++ }
func (w *fakeWindow) IsVisible() bool      { return w.visible }
func (w *fakeWindow) Destroy()             { w.destroyed, w.visible = true, false }
func (w *fakeWindow) Navigate(path string) { w.navigated = append(w.navigated, path) }

// fakeClock fires timers only when the test advances time.
type fakeClock struct {
	mu     sync.Mutex
	now    time.Duration
	timers []*fakeTimer
}

type fakeTimer struct {
	at      time.Duration
	fn      func()
	stopped bool
	fired   bool
}

func (t *fakeTimer) Stop() bool { was := !t.stopped && !t.fired; t.stopped = true; return was }

func (c *fakeClock) AfterFunc(d time.Duration, f func()) Timer {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := &fakeTimer{at: c.now + d, fn: f}
	c.timers = append(c.timers, t)
	return t
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	c.now += d
	var due []*fakeTimer
	for _, t := range c.timers {
		if !t.stopped && !t.fired && t.at <= c.now {
			t.fired = true
			due = append(due, t)
		}
	}
	c.mu.Unlock()
	for _, t := range due {
		t.fn()
	}
}

type harness struct {
	lazy     *Lazy
	clock    *fakeClock
	created  []*fakeWindow
	releases int
}

func newHarness(opts LazyOptions) *harness {
	h := &harness{clock: &fakeClock{}}
	opts.Clock = h.clock
	opts.ReleaseMemory = func() { h.releases++ }
	h.lazy = NewLazy(func(url string) Window {
		w := &fakeWindow{url: url}
		h.created = append(h.created, w)
		return w
	}, opts)
	return h
}

func TestShowCreatesTheWindowOnlyWhenNeeded(t *testing.T) {
	h := newHarness(LazyOptions{})
	if len(h.created) != 0 {
		t.Fatal("window created before it was needed")
	}

	h.lazy.Show("/settings")
	h.lazy.Show("")

	if len(h.created) != 1 {
		t.Fatalf("created %d windows, want 1 (reused)", len(h.created))
	}
	w := h.created[0]
	if w.url != "/settings" || !w.visible || w.focused != 2 {
		t.Fatalf("window = %+v, want created at /settings, visible, focused twice", w)
	}
}

func TestShowNavigatesAnExistingWindow(t *testing.T) {
	h := newHarness(LazyOptions{})
	h.lazy.Show("")

	h.lazy.Show("/settings")

	if got := h.created[0].navigated; len(got) != 1 || got[0] != "/settings" {
		t.Fatalf("navigated = %v, want [/settings]", got)
	}
}

func TestDestroyReleasesTheWindowAndMemory(t *testing.T) {
	h := newHarness(LazyOptions{})
	h.lazy.Show("")

	h.lazy.Destroy()

	if !h.created[0].destroyed || h.lazy.Exists() || h.releases != 1 {
		t.Fatalf("destroyed=%v exists=%v releases=%d", h.created[0].destroyed, h.lazy.Exists(), h.releases)
	}
	h.lazy.Show("")
	if len(h.created) != 2 {
		t.Fatal("Show after Destroy must create a fresh window")
	}
}

func TestHiddenWindowIsDestroyedAfterIdleTimeout(t *testing.T) {
	h := newHarness(LazyOptions{DestroyWhenHiddenAfter: 3 * time.Minute})
	h.lazy.Show("")

	h.lazy.Hide()
	if h.releases != 1 {
		t.Fatalf("Hide should trim memory immediately, releases=%d", h.releases)
	}
	h.clock.Advance(2 * time.Minute)
	if h.created[0].destroyed {
		t.Fatal("destroyed before the idle timeout")
	}
	h.clock.Advance(time.Minute)

	if !h.created[0].destroyed || h.lazy.Exists() {
		t.Fatal("hidden window should be destroyed after 3 minutes")
	}
}

func TestShowingAgainCancelsTheIdleDestroy(t *testing.T) {
	h := newHarness(LazyOptions{DestroyWhenHiddenAfter: 3 * time.Minute})
	h.lazy.Show("")
	h.lazy.Hide()

	h.clock.Advance(time.Minute)
	h.lazy.Show("")
	h.clock.Advance(10 * time.Minute)

	if h.created[0].destroyed {
		t.Fatal("a window shown again must not be destroyed by the old timer")
	}
}

func TestToggleShowsThenHides(t *testing.T) {
	h := newHarness(LazyOptions{})

	h.lazy.Toggle()
	if !h.lazy.Visible() {
		t.Fatal("first toggle should show")
	}
	h.lazy.Toggle()
	if h.lazy.Visible() {
		t.Fatal("second toggle should hide")
	}
}

func TestMinimisedWindowIsDestroyedAfterIdleTimeout(t *testing.T) {
	h := newHarness(LazyOptions{DestroyWhenMinimisedAfter: 2 * time.Minute})
	h.lazy.Show("")

	h.lazy.Minimised()
	h.clock.Advance(2 * time.Minute)

	if !h.created[0].destroyed {
		t.Fatal("minimised window should be destroyed after 2 minutes")
	}
}

func TestRestoringCancelsTheMinimiseTimer(t *testing.T) {
	h := newHarness(LazyOptions{DestroyWhenMinimisedAfter: 2 * time.Minute})
	h.lazy.Show("")

	h.lazy.Minimised()
	h.lazy.Restored()
	h.clock.Advance(5 * time.Minute)

	if h.created[0].destroyed {
		t.Fatal("restored window must not be destroyed")
	}
}

func TestBlurTrimsMemoryAfterDelayUnlessFocusReturns(t *testing.T) {
	h := newHarness(LazyOptions{TrimMemoryAfterBlur: 45 * time.Second})
	h.lazy.Show("")

	h.lazy.Blurred()
	h.lazy.Focused()
	h.clock.Advance(time.Minute)
	if h.releases != 0 {
		t.Fatal("focus came back: no trim expected")
	}

	h.lazy.Blurred()
	h.clock.Advance(45 * time.Second)
	if h.releases != 1 {
		t.Fatalf("releases = %d, want 1 after 45s unfocused", h.releases)
	}
}

func TestOwnsRecognisesTheManagedWindow(t *testing.T) {
	h := newHarness(LazyOptions{})
	h.lazy.Show("")
	w := h.created[0]

	if !h.lazy.Owns(w) {
		t.Fatal("Owns(current) = false")
	}
	h.lazy.Destroy()
	if h.lazy.Owns(w) {
		t.Fatal("Owns(destroyed) = true; a close hook would loop")
	}
}

func TestWindowHiddenByTheOSIsStillDestroyedWhenIdle(t *testing.T) {
	h := newHarness(LazyOptions{DestroyWhenHiddenAfter: 3 * time.Minute})
	h.lazy.Show("")
	h.created[0].visible = false // e.g. AppKit hid the panel (hidesOnDeactivate)

	h.lazy.Hidden()
	h.clock.Advance(3 * time.Minute)

	if !h.created[0].destroyed || h.releases == 0 {
		t.Fatalf("destroyed=%v releases=%d, want destroyed and memory released", h.created[0].destroyed, h.releases)
	}
}

func TestHideReleasesMemoryOnceEvenWhenTheHideEventFollows(t *testing.T) {
	h := newHarness(LazyOptions{DestroyWhenHiddenAfter: 3 * time.Minute})
	h.lazy.Show("")

	h.lazy.Hide()
	h.lazy.Hidden() // the window's own hide event arrives afterwards

	if h.releases != 1 {
		t.Fatalf("releases = %d, want 1", h.releases)
	}
}
