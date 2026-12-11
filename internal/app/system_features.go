package app

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"github.com/luviaGroup/go-boilerplate/internal/desktop"
	"github.com/luviaGroup/go-boilerplate/internal/notify"
	"github.com/luviaGroup/go-boilerplate/internal/settings"
	"github.com/luviaGroup/go-boilerplate/internal/updater"
)

// nativeNotificationsSupported: macOS only delivers notifications for an app
// running from its .app bundle (kora-os guards the same way).
func nativeNotificationsSupported() bool {
	if runtime.GOOS != "darwin" {
		return true
	}
	exe, err := os.Executable()
	return err == nil && strings.Contains(exe, ".app/Contents/MacOS")
}

// wailsNotifier adapts Wails' notification service to notify.Sender.
type wailsNotifier struct {
	ns   *notifications.NotificationService
	once sync.Once
}

func (w *wailsNotifier) Send(title, body, link string) error {
	w.once.Do(func() {
		if _, err := w.ns.RequestNotificationAuthorization(); err != nil {
			slog.Warn("notification permission request failed", "error", err)
		}
	})
	return w.ns.SendNotification(notifications.NotificationOptions{
		ID:    uuid.NewString(),
		Title: title,
		Body:  body,
		Data:  map[string]any{"link": link},
	})
}

// setupNotifications builds the notifier; the Wails service is returned so it
// can be registered (nil where unsupported).
func (s *Shell) setupNotifications() *notifications.NotificationService {
	open := func(path string) { s.Main.Show(path) }
	if !nativeNotificationsSupported() {
		s.Notifier = notify.NewService(nil, open)
		return nil
	}
	ns := notifications.New()
	s.Notifier = notify.NewService(&wailsNotifier{ns: ns}, open)
	ns.OnNotificationResponse(func(r notifications.NotificationResult) {
		if r.Error == nil {
			s.Notifier.Clicked(r.Response.UserInfo)
		}
	})
	return ns
}

// setupUpdates prepares the GitHub Releases checker.
func (s *Shell) setupUpdates() {
	s.Updates = updater.NewService(updater.Checker{Current: s.cfg.Version, FeedURL: s.cfg.UpdateFeed}, func(r updater.Result) {
		if s.app != nil {
			s.app.Event.Emit(EventUpdateAvailable, r)
		}
		err := s.Notifier.Notify("Update available", fmt.Sprintf("Version %s is ready to download.", r.Latest), "/settings")
		if err != nil && !errors.Is(err, notify.ErrUnavailable) {
			slog.Warn("could not announce update", "error", err)
		}
	})
}

// startUpdates polls shortly after launch, then daily, until the app quits.
func (s *Shell) startUpdates() {
	if s.cfg.Features.Enabled("updates") && s.cfg.UpdateFeed != "" {
		go s.Updates.Run(s.app.Context(), 30*time.Second, 24*time.Hour)
	}
}

// applyDock reflects the "hide Dock icon" setting (macOS only).
func applyDock(st settings.Settings) {
	if runtime.GOOS == "darwin" {
		desktop.SetDockIconVisible(!st.HideDockIcon)
	}
}
