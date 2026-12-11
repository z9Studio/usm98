package updater

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

// Service is bound to the frontend via Wails and also polls in the background.
type Service struct {
	checker     Checker
	onAvailable func(Result)

	mu        sync.Mutex
	announced string // latest version already announced (one notice per version)
}

// NewService announces each newly available version once via onAvailable.
func NewService(checker Checker, onAvailable func(Result)) *Service {
	return &Service{checker: checker, onAvailable: onAvailable}
}

// CheckForUpdates runs a check now (Settings → "Check for updates").
func (s *Service) CheckForUpdates(ctx context.Context) (Result, error) {
	return s.checker.Check(ctx)
}

// Run checks after initialDelay, then every interval, until ctx is done.
// No lock is held during the network call.
func (s *Service) Run(ctx context.Context, initialDelay, interval time.Duration) {
	timer := time.NewTimer(initialDelay)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		s.checkAndAnnounce(ctx)
		timer.Reset(interval)
	}
}

func (s *Service) checkAndAnnounce(ctx context.Context) {
	res, err := s.checker.Check(ctx)
	if err != nil {
		if ctx.Err() == nil {
			slog.Warn("update check failed", "error", err)
		}
		return
	}
	if !res.Available {
		return
	}
	s.mu.Lock()
	first := s.announced != res.Latest
	s.announced = res.Latest
	s.mu.Unlock()
	if first {
		s.onAvailable(res)
	}
}

// UI is the part of Service bound to the frontend (Wails exposes every
// exported method of a bound value, and Run must not be callable from JS).
type UI struct{ s *Service }

// UI returns the frontend-facing facade.
func (s *Service) UI() *UI { return &UI{s} }

// CheckForUpdates runs a check now (Settings → "Check for updates").
func (u *UI) CheckForUpdates(ctx context.Context) (Result, error) { return u.s.CheckForUpdates(ctx) }
