// Package shortcuts manages system-wide keyboard shortcuts that the user can
// rebind; bindings persist in the app data dir (kora-os feature, with its
// lost-binding-on-failure bug fixed: the old shortcut stays active until the
// new one is registered).
package shortcuts

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/luviaGroup/go-boilerplate/internal/fsutil"
)

var (
	ErrInvalidAccelerator = errors.New("invalid shortcut")
	ErrUnknownAction      = errors.New("unknown shortcut")
	ErrConflict           = errors.New("shortcut already used by another action")
	ErrUnavailable        = errors.New("shortcut is taken by another application")
)

// Action is something a global shortcut triggers.
type Action struct {
	ID      string
	Default string // Wails accelerator, e.g. "CmdOrCtrl+Shift+Space"
	Run     func()
}

// Binding is an action's current shortcut (returned to the frontend).
type Binding struct {
	ID          string `json:"id"`
	Accelerator string `json:"accelerator"`
	Default     string `json:"default"`
}

// Registrar registers OS-level hotkeys (Wails' GlobalShortcutManager).
type Registrar interface {
	Register(accelerator string, fn func()) error
	Unregister(accelerator string) error
}

// Service is bound to the frontend via Wails.
type Service struct {
	path    string
	actions []Action

	mu      sync.Mutex
	reg     Registrar
	current map[string]string // action ID → active accelerator
}

// NewService returns a service persisting to path. Call Start once the app runs.
func NewService(path string, actions []Action) *Service {
	return &Service{path: path, actions: actions, current: map[string]string{}}
}

// Start registers every action: the saved binding, or the default when the
// saved one is missing or now taken by another app.
func (s *Service) Start(reg Registrar) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reg = reg
	saved := s.load()
	for _, a := range s.actions {
		for _, accel := range []string{saved[a.ID], a.Default} {
			if accel == "" {
				continue
			}
			if err := reg.Register(accel, a.Run); err != nil {
				slog.Warn("global shortcut unavailable", "action", a.ID, "shortcut", accel, "error", err)
				continue
			}
			s.current[a.ID] = accel
			break
		}
	}
}

// List returns every action with its active shortcut ("" if none could be registered).
func (s *Service) List() []Binding {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Binding, 0, len(s.actions))
	for _, a := range s.actions {
		out = append(out, Binding{ID: a.ID, Accelerator: s.current[a.ID], Default: a.Default})
	}
	return out
}

// Set rebinds an action. The new shortcut is registered before the old one is
// released, so a failure leaves the previous binding working.
func (s *Service) Set(id, accelerator string) error {
	accelerator = strings.TrimSpace(accelerator)
	if err := Validate(accelerator); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	action, ok := s.action(id)
	if !ok {
		return fmt.Errorf("%w: %q", ErrUnknownAction, id)
	}
	old := s.current[id]
	if strings.EqualFold(old, accelerator) {
		return nil
	}
	for other, accel := range s.current {
		if other != id && strings.EqualFold(accel, accelerator) {
			return fmt.Errorf("%w: %s", ErrConflict, other)
		}
	}
	if s.reg == nil {
		return ErrUnavailable
	}
	if err := s.reg.Register(accelerator, action.Run); err != nil {
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	if old != "" {
		if err := s.reg.Unregister(old); err != nil {
			slog.Warn("could not release old shortcut", "shortcut", old, "error", err)
		}
	}
	s.current[id] = accelerator
	return s.save()
}

// Reset restores an action's default shortcut.
func (s *Service) Reset(id string) error {
	action, ok := s.action(id)
	if !ok {
		return fmt.Errorf("%w: %q", ErrUnknownAction, id)
	}
	return s.Set(id, action.Default)
}

func (s *Service) action(id string) (Action, bool) {
	i := slices.IndexFunc(s.actions, func(a Action) bool { return a.ID == id })
	if i < 0 {
		return Action{}, false
	}
	return s.actions[i], true
}

func (s *Service) load() map[string]string {
	saved := map[string]string{}
	data, err := os.ReadFile(s.path)
	if err != nil {
		return saved
	}
	if err := json.Unmarshal(data, &saved); err != nil {
		slog.Warn("shortcuts file is corrupt, using defaults", "path", s.path, "error", err)
		return map[string]string{}
	}
	return saved
}

func (s *Service) save() error {
	data, err := json.MarshalIndent(s.current, "", "  ")
	if err != nil {
		return err
	}
	if err := fsutil.WriteFileAtomic(s.path, data); err != nil {
		return fmt.Errorf("save shortcuts: %w", err)
	}
	return nil
}

var modifiers = map[string]bool{
	"cmdorctrl": true, "cmd": true, "command": true, "ctrl": true, "control": true,
	"alt": true, "option": true, "shift": true, "super": true, "optionoralt": true,
}

// Validate requires at least one modifier and exactly one non-modifier key,
// e.g. "CmdOrCtrl+Shift+Space" (Wails accelerator syntax).
func Validate(accelerator string) error {
	parts := strings.Split(accelerator, "+")
	var keys, mods int
	for _, p := range parts {
		p = strings.TrimSpace(p)
		switch {
		case p == "":
			return fmt.Errorf("%w: %q", ErrInvalidAccelerator, accelerator)
		case modifiers[strings.ToLower(p)]:
			mods++
		default:
			keys++
		}
	}
	if mods == 0 || keys != 1 {
		return fmt.Errorf("%w: %q needs a modifier and one key", ErrInvalidAccelerator, accelerator)
	}
	return nil
}

// UI is the part of Service bound to the frontend (Start takes the OS
// registrar and must not be callable from JS).
type UI struct{ s *Service }

// UI returns the frontend-facing facade.
func (s *Service) UI() *UI { return &UI{s} }

// List returns every action with its active shortcut.
func (u *UI) List() []Binding { return u.s.List() }

// Set rebinds an action; see Service.Set.
func (u *UI) Set(id, accelerator string) error { return u.s.Set(id, accelerator) }

// Reset restores an action's default shortcut.
func (u *UI) Reset(id string) error { return u.s.Reset(id) }
