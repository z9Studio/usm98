// Package notify sends native OS notifications; clicking one opens the app
// at an in-app route.
package notify

import (
	"errors"
	"fmt"

	"github.com/luviaGroup/go-boilerplate/internal/desktop"
)

var (
	ErrUnavailable = errors.New("native notifications are unavailable")
	ErrInvalidLink = errors.New("notification link must be an in-app path")
)

// Sender delivers one notification; link travels in its payload.
type Sender interface {
	Send(title, body, link string) error
}

// Service is bound to the frontend via Wails and used by Go (e.g. updates).
type Service struct {
	sender Sender
	open   func(path string)
}

// NewService returns a notifier; sender may be nil where the OS offers none
// (e.g. a macOS build run outside its .app bundle). open shows the main window.
func NewService(sender Sender, open func(path string)) *Service {
	return &Service{sender: sender, open: open}
}

// Notify shows a native notification. link ("" or an in-app path such as
// "/settings") is opened when the user clicks it.
func (s *Service) Notify(title, body, link string) error {
	if link != "" && !desktop.IsAppPath(link) {
		return fmt.Errorf("%w: %q", ErrInvalidLink, link)
	}
	if s.sender == nil {
		return ErrUnavailable
	}
	if err := s.sender.Send(title, body, link); err != nil {
		return fmt.Errorf("send notification: %w", err)
	}
	return nil
}

// Clicked handles a notification click. The payload comes back from the OS,
// so the link is validated again before navigating.
func (s *Service) Clicked(data map[string]any) {
	link, _ := data["link"].(string)
	if link != "" && !desktop.IsAppPath(link) {
		return
	}
	s.open(link)
}

// UI is the part of Service bound to the frontend (Clicked is Go-only: it is
// driven by the OS, not by page script).
type UI struct{ s *Service }

// UI returns the frontend-facing facade.
func (s *Service) UI() *UI { return &UI{s} }

// Notify shows a native notification; see Service.Notify.
func (u *UI) Notify(title, body, link string) error { return u.s.Notify(title, body, link) }
