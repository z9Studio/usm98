// Package settings persists user preferences as a JSON file.
package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"sync"

	"github.com/luviaGroup/go-boilerplate/internal/fsutil"
)

// Theme is the UI color scheme preference.
type Theme string

const (
	ThemeSystem Theme = "system"
	ThemeLight  Theme = "light"
	ThemeDark   Theme = "dark"
)

// Valid reports whether t is a known theme.
func (t Theme) Valid() bool {
	switch t {
	case ThemeSystem, ThemeLight, ThemeDark:
		return true
	}
	return false
}

// ErrInvalidTheme is returned when a Theme is not one of the known values.
var ErrInvalidTheme = errors.New("invalid theme")

// Settings is the full set of user preferences.
type Settings struct {
	Theme Theme `json:"theme"`
	// HideDockIcon runs the app as a menu-bar/tray app on macOS (no Dock icon,
	// not in ⌘Tab). Zero value = shown, so older settings files keep working.
	HideDockIcon bool `json:"hideDockIcon"`
}

// Defaults returns the settings used before anything is saved.
func Defaults() Settings {
	return Settings{Theme: ThemeSystem}
}

// Service is bound to the frontend via Wails.
type Service struct {
	path     string
	onChange func(Settings)
	mu       sync.Mutex
}

// Option configures a Service.
type Option func(*Service)

// WithOnChange registers fn to run after every successful Update, e.g. to
// broadcast the new settings to all open windows.
func WithOnChange(fn func(Settings)) Option {
	return func(s *Service) { s.onChange = fn }
}

// NewService returns a Service that stores settings at path.
func NewService(path string, opts ...Option) *Service {
	s := &Service{path: path, onChange: func(Settings) {}}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Get returns the saved settings, or Defaults if none are saved.
//
// An unreadable or corrupt file, or unknown values, never fail the call: the UI must stay
// usable so the user can fix their preferences, and the next Update
// overwrites the bad file.
func (s *Service) Get() (Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return Defaults(), nil
	}
	if err != nil {
		slog.Warn("settings file is unreadable, using defaults", "path", s.path, "error", err)
		return Defaults(), nil
	}

	out := Defaults()
	if err := json.Unmarshal(data, &out); err != nil {
		slog.Warn("settings file is corrupt, using defaults", "path", s.path, "error", err)
		return Defaults(), nil
	}
	return out.sanitized(), nil
}

// sanitized replaces invalid fields with their defaults.
func (s Settings) sanitized() Settings {
	if !s.Theme.Valid() {
		s.Theme = Defaults().Theme
	}
	return s
}

// Update saves next and returns the stored settings.
func (s *Service) Update(next Settings) (Settings, error) {
	if !next.Theme.Valid() {
		return Settings{}, fmt.Errorf("%w: %q", ErrInvalidTheme, next.Theme)
	}
	if err := s.save(next); err != nil {
		return Settings{}, err
	}
	s.onChange(next) // outside the lock: listeners may call back into the service
	return next, nil
}

func (s *Service) save(next Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return fmt.Errorf("encode settings: %w", err)
	}
	if err := fsutil.WriteFileAtomic(s.path, data); err != nil {
		return fmt.Errorf("write settings: %w", err)
	}
	return nil
}
