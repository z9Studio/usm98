// Package app wires domain services into a Wails application.
package app

import (
	"io/fs"
	"log/slog"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/luviaGroup/go-boilerplate/internal/desktop"
	"github.com/luviaGroup/go-boilerplate/internal/features"
	"github.com/luviaGroup/go-boilerplate/internal/settings"
	"github.com/luviaGroup/go-boilerplate/internal/startup"
	"github.com/luviaGroup/go-boilerplate/internal/system"
)

// Config holds the values needed to build the application.
type Config struct {
	Name     string
	ID       string // reverse-DNS bundle identifier, e.g. com.luvia.goboilerplate
	Version  string
	DataDir  string
	TrayIcon []byte // PNG; a black-on-transparent template image on macOS
	Logger   *slog.Logger
	Features features.Set // from features.json
	// UpdateFeed is a GitHub "latest release" API URL ("" disables update checks).
	UpdateFeed string
}

// SettingsPath is where user preferences are persisted.
func (c Config) SettingsPath() string {
	return filepath.Join(c.DataDir, "settings.json")
}

// Options builds the Wails application options. Every service listed here
// gets TypeScript bindings generated into frontend/bindings; its exported
// methods are callable from JS, so each must validate its input.
func Options(cfg Config, assets fs.FS, shell *Shell) application.Options {
	broadcast := func(s settings.Settings) { shell.BroadcastSettings(s) }
	services := []application.Service{
		application.NewService(system.NewService(cfg.Name, cfg.Version)),
		application.NewService(settings.NewService(cfg.SettingsPath(), settings.WithOnChange(broadcast))),
		application.NewService(desktop.NewService(shell.Main, shell.Spotlight)),
		application.NewService(startup.NewService(shell.Autostarter, AutostartFlag)),
		// Narrow facades: only UI methods are reachable from the webview.
		application.NewService(shell.Shortcuts.UI()),
		application.NewService(shell.Notifier.UI()),
		application.NewService(shell.Updates.UI()),
	}
	if shell.NativeNotifications != nil {
		services = append(services, application.NewService(shell.NativeNotifications))
	}
	return application.Options{
		Name:     cfg.Name,
		Logger:   cfg.Logger,
		Services: services,
		Assets: application.AssetOptions{
			Handler: spaHandler(assets),
		},
		// A second launch (Finder, shortcut, login item) surfaces the running app.
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:               cfg.ID,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) { shell.Main.Show("") },
		},
		// The app lives in the tray: closing the last window must not quit.
		Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: false},
		Windows: application.WindowsOptions{
			DisableQuitOnLastWindowClosed: true,
			// Keep WebView2's cache with the app's data (not %APPDATA%\<exe>).
			WebviewUserDataPath: filepath.Join(cfg.DataDir, "webview2"),
			// kora-os RAM tuning: cap renderer processes, drop Edge extras.
			AdditionalBrowserArgs: []string{
				"--disable-features=msWebOOUI,msPdfOOUI,msSmartScreenProtection,Translate",
				"--disable-background-networking",
				"--disable-sync",
				"--renderer-process-limit=2",
			},
		},
		Linux: application.LinuxOptions{DisableQuitOnLastWindowClosed: true},
	}
}

// MainWindow describes the primary window (created on demand by Shell).
// On macOS it keeps the native traffic lights over a hidden-inset title bar;
// on Windows/Linux it is frameless and the web title bar draws the window
// controls (kora-os). The background matches the theme so the first frame
// never flashes the wrong colour.
func MainWindow(cfg Config, goos string, dark bool) application.WebviewWindowOptions {
	bg, theme := application.NewRGB(255, 255, 255), application.Light
	if dark {
		bg, theme = application.NewRGB(10, 10, 10), application.Dark
	}
	return application.WebviewWindowOptions{
		Name:             "main",
		Title:            cfg.Name,
		Width:            1100,
		Height:           720,
		MinWidth:         800,
		MinHeight:        500,
		Frameless:        goos != "darwin",
		BackgroundColour: bg,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 48,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		Windows: application.WindowsWindow{
			DisableMenu:            true,
			NonClientRegionSupport: true, // native hit-testing for the CSS drag region
			Theme:                  theme,
		},
		URL: "/",
	}
}
