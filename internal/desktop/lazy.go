// Package desktop manages native window lifecycles with a RAM-first policy
// (same approach as kora-os): windows are created only when needed, destroyed
// (webview process killed) instead of merely hidden, and memory is trimmed
// whenever a window goes idle.
package desktop

import (
	"sync"
	"time"
)

// Window is the part of a native webview window the lifecycle drives.
type Window interface {
	Show()
	Hide()
	Focus()
	IsVisible() bool
	// Destroy closes the window and releases its webview process.
	Destroy()
	// Navigate asks an already-loaded page to route to path.
	Navigate(path string)
}

// Timer is a cancellable pending callback.
type Timer interface{ Stop() bool }

// Clock schedules callbacks; injectable for tests.
type Clock interface {
	AfterFunc(d time.Duration, f func()) Timer
}

type realClock struct{}

func (realClock) AfterFunc(d time.Duration, f func()) Timer { return time.AfterFunc(d, f) }

// LazyOptions tune when an idle window gives its memory back. Zero disables a rule.
type LazyOptions struct {
	// DestroyWhenHiddenAfter destroys a hidden window after this long.
	DestroyWhenHiddenAfter time.Duration
	// DestroyWhenMinimisedAfter destroys a minimised window after this long.
	DestroyWhenMinimisedAfter time.Duration
	// TrimMemoryAfterBlur trims caches once the window has been unfocused this long.
	TrimMemoryAfterBlur time.Duration
	// ReleaseMemory trims process memory (webview caches, Go heap). Optional.
	ReleaseMemory func()
	Clock         Clock
}

// Lazy owns at most one window, created on first Show.
type Lazy struct {
	create func(url string) Window
	opts   LazyOptions

	mu        sync.Mutex
	win       Window
	hidden    bool  // already hidden: Hide/Hidden release memory only once
	destroyIn Timer // pending destroy (hidden / minimised)
	trimIn    Timer // pending memory trim (blurred)
}

// NewLazy returns a lifecycle that builds windows with create(url).
func NewLazy(create func(url string) Window, opts LazyOptions) *Lazy {
	if opts.Clock == nil {
		opts.Clock = realClock{}
	}
	if opts.ReleaseMemory == nil {
		opts.ReleaseMemory = func() {}
	}
	return &Lazy{create: create, opts: opts}
}

// Show creates the window at url if needed, otherwise navigates it to url
// (when non-empty), then brings it to front.
//
// Window calls happen outside the lock: native callbacks (e.g. close hooks)
// may re-enter Lazy.
func (l *Lazy) Show(url string) {
	l.mu.Lock()
	stop(&l.destroyIn)
	l.hidden = false
	win, created := l.win, false
	if win == nil {
		win, created = l.create(url), true
		l.win = win
	}
	l.mu.Unlock()

	if !created && url != "" {
		win.Navigate(url)
	}
	win.Show()
	win.Focus()
}

// Hide hides the window, trims memory, and schedules destruction if configured.
func (l *Lazy) Hide() {
	l.mu.Lock()
	win := l.win
	if win == nil || l.hidden {
		l.mu.Unlock()
		return
	}
	l.hidden = true
	l.armDestroy(win, l.opts.DestroyWhenHiddenAfter)
	l.mu.Unlock()

	win.Hide()
	l.opts.ReleaseMemory()
}

// Hidden reacts to the window having been hidden by anyone (our Hide, the
// user, or the OS — e.g. AppKit's hidesOnDeactivate on panels): it trims
// memory and schedules destruction, so no hide path can leak a webview.
func (l *Lazy) Hidden() {
	l.mu.Lock()
	if l.win == nil || l.hidden {
		l.mu.Unlock()
		return
	}
	l.hidden = true
	l.armDestroy(l.win, l.opts.DestroyWhenHiddenAfter)
	l.mu.Unlock()

	l.opts.ReleaseMemory()
}

// Toggle shows a hidden (or missing) window and hides a visible one.
func (l *Lazy) Toggle() {
	if l.Visible() {
		l.Hide()
		return
	}
	l.Show("")
}

// Destroy closes the window now and releases its memory. Safe to call twice.
func (l *Lazy) Destroy() {
	l.mu.Lock()
	win := l.detachLocked()
	l.mu.Unlock()
	if win == nil {
		return
	}
	win.Destroy()
	l.opts.ReleaseMemory()
}

// Minimised schedules destruction of a window left minimised.
func (l *Lazy) Minimised() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.win != nil {
		l.armDestroy(l.win, l.opts.DestroyWhenMinimisedAfter)
	}
}

// Restored cancels a pending minimise destruction.
func (l *Lazy) Restored() {
	l.mu.Lock()
	defer l.mu.Unlock()
	stop(&l.destroyIn)
}

// Blurred schedules a memory trim while the window stays unfocused.
func (l *Lazy) Blurred() {
	l.mu.Lock()
	defer l.mu.Unlock()
	stop(&l.trimIn)
	if l.win == nil || l.opts.TrimMemoryAfterBlur <= 0 {
		return
	}
	l.trimIn = l.opts.Clock.AfterFunc(l.opts.TrimMemoryAfterBlur, l.opts.ReleaseMemory)
}

// Focused cancels a pending blur trim.
func (l *Lazy) Focused() {
	l.mu.Lock()
	defer l.mu.Unlock()
	stop(&l.trimIn)
}

// Visible reports whether the window exists and is on screen.
func (l *Lazy) Visible() bool {
	l.mu.Lock()
	win := l.win
	l.mu.Unlock()
	return win != nil && win.IsVisible()
}

// Exists reports whether a window is currently allocated.
func (l *Lazy) Exists() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.win != nil
}

// Owns reports whether w is the live managed window. Close hooks use it to
// tell a user close (intercept and Destroy) from our own Destroy (let through).
func (l *Lazy) Owns(w Window) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.win != nil && l.win == w
}

// armDestroy schedules Destroy for win; a newer window is never affected.
func (l *Lazy) armDestroy(win Window, after time.Duration) {
	stop(&l.destroyIn)
	if after <= 0 {
		return
	}
	l.destroyIn = l.opts.Clock.AfterFunc(after, func() {
		if l.Owns(win) {
			l.Destroy()
		}
	})
}

func (l *Lazy) detachLocked() Window {
	win := l.win
	l.win = nil
	l.hidden = false
	stop(&l.destroyIn)
	stop(&l.trimIn)
	return win
}

func stop(t *Timer) {
	if *t != nil {
		(*t).Stop()
		*t = nil
	}
}
