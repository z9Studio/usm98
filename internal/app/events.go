package app

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/luviaGroup/go-boilerplate/internal/settings"
	"github.com/luviaGroup/go-boilerplate/internal/updater"
)

// Custom events shared with the frontend (typed in frontend/bindings).
const (
	// EventNavigate tells the main window to route to a path (from spotlight/tray).
	EventNavigate = "app:navigate"
	// EventSettingsChanged broadcasts saved settings to every open window.
	EventSettingsChanged = "settings:changed"
	// EventUpdateAvailable announces a newer release to open windows.
	EventUpdateAvailable = "update:available"
)

// init is required here: Wails' binding generator only discovers events
// registered with constant names from init functions.
func init() {
	application.RegisterEvent[string](EventNavigate)
	application.RegisterEvent[settings.Settings](EventSettingsChanged)
	application.RegisterEvent[updater.Result](EventUpdateAvailable)
}
