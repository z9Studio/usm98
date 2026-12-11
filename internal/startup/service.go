// Package startup manages "launch at login".
package startup

import (
	"errors"
	"fmt"
)

// ErrUnavailable is returned before the app runtime exists.
var ErrUnavailable = errors.New("autostart is not available yet")

// Autostarter is the OS login-item registration (Wails' AutostartManager).
type Autostarter interface {
	Enable(args []string) error
	Disable() error
	IsEnabled() (bool, error)
}

// Service is bound to the frontend via Wails.
type Service struct {
	autostart func() Autostarter
	flag      string
}

// NewService takes a getter because the Wails app (and its autostart manager)
// is created after services are registered. flag marks login launches.
func NewService(autostart func() Autostarter, flag string) *Service {
	return &Service{autostart: autostart, flag: flag}
}

// LaunchAtLogin reports whether the app is registered to start at login.
func (s *Service) LaunchAtLogin() (bool, error) {
	a := s.autostart()
	if a == nil {
		return false, ErrUnavailable
	}
	return a.IsEnabled()
}

// SetLaunchAtLogin registers or removes the login item.
func (s *Service) SetLaunchAtLogin(on bool) error {
	a := s.autostart()
	if a == nil {
		return ErrUnavailable
	}
	if on {
		if err := a.Enable([]string{s.flag}); err != nil {
			return fmt.Errorf("enable launch at login: %w", err)
		}
		return nil
	}
	if err := a.Disable(); err != nil {
		return fmt.Errorf("disable launch at login: %w", err)
	}
	return nil
}
