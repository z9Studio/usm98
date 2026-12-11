package desktop

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"unicode"
)

// ErrInvalidPath is returned when a path is not an in-app route.
var ErrInvalidPath = errors.New("invalid app path")

// lifecycle is what the service needs from a window (satisfied by *Lazy).
type lifecycle interface {
	Show(url string)
	Hide()
}

// Service is bound to the frontend via Wails: the spotlight window uses it to
// hand off to the main window.
type Service struct {
	main      lifecycle
	spotlight lifecycle
	badge     func(label string)
}

// NewService wires the service to the main and spotlight window lifecycles.
func NewService(main, spotlight *Lazy) *Service {
	return &Service{main: main, spotlight: spotlight, badge: SetDockBadge}
}

// SetBadge shows count on the app icon (macOS Dock); 0 clears it.
func (s *Service) SetBadge(count int) error {
	switch {
	case count < 0:
		return fmt.Errorf("badge count %d is negative", count)
	case count == 0:
		s.badge("")
	case count > 99:
		s.badge("99+")
	default:
		s.badge(strconv.Itoa(count))
	}
	return nil
}

// OpenMain hides spotlight and shows the main window at path (an in-app
// route such as "/settings"; empty keeps the current page).
func (s *Service) OpenMain(path string) error {
	if path != "" && !IsAppPath(path) {
		return fmt.Errorf("%w: %q", ErrInvalidPath, path)
	}
	s.spotlight.Hide()
	s.main.Show(path)
	return nil
}

// HideSpotlight hides the spotlight window (Esc, or after running a command).
func (s *Service) HideSpotlight() {
	s.spotlight.Hide()
}

// IsAppPath accepts only same-origin absolute routes: the JS side is untrusted
// input and must not be able to point the main window at another origin.
func IsAppPath(p string) bool {
	if !strings.HasPrefix(p, "/") || strings.HasPrefix(p, "//") || strings.ContainsRune(p, '\\') {
		return false
	}
	if strings.IndexFunc(p, unicode.IsControl) >= 0 {
		return false
	}
	u, err := url.Parse(p)
	return err == nil && u.Scheme == "" && u.Host == ""
}
