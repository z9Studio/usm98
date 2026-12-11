package app

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"github.com/luviaGroup/go-boilerplate/internal/desktop"
	"github.com/luviaGroup/go-boilerplate/internal/notify"
	"github.com/luviaGroup/go-boilerplate/internal/settings"
	"github.com/luviaGroup/go-boilerplate/internal/shortcuts"
	"github.com/luviaGroup/go-boilerplate/internal/startup"
	"github.com/luviaGroup/go-boilerplate/internal/updater"
)

// Global shortcuts (same defaults as kora-os).
const (
	ShortcutSpotlight  = "CmdOrCtrl+Shift+Space"
	ShortcutMainWindow = "CmdOrCtrl+Shift+K"
)

// Spotlight panel geometry: a centred card near the top of the screen.
const (
	spotlightWidth  = 680
	spotlightHeight = 440
	spotlightTop    = 140
)

// Shell owns the native side of the desktop app: the main window, the
// spotlight panel, the tray icon and global shortcuts. Windows are created
// lazily and destroyed when idle so an app sitting in the tray costs almost
// no memory (kora-os policy).
type Shell struct {
	cfg       Config
	app       *application.App
	Main      *desktop.Lazy
	Spotlight *desktop.Lazy
	Shortcuts *shortcuts.Service
	Notifier  *notify.Service
	Updates   *updater.Service
	// NativeNotifications is Wails' service (nil where unsupported); register it.
	NativeNotifications *notifications.NotificationService
}

// NewShell prepares the window lifecycles; nothing native is created until
// Attach and the first Show.
func NewShell(cfg Config) *Shell {
	s := &Shell{cfg: cfg}
	s.Main = desktop.NewLazy(s.newMainWindow, mainWindowLifecycle(runtime.GOOS))
	s.Spotlight = desktop.NewLazy(s.newSpotlightWindow, desktop.LazyOptions{
		DestroyWhenHiddenAfter: 3 * time.Minute,
		ReleaseMemory:          func() { desktop.ReleaseMemory(nil) },
	})
	actions := []shortcuts.Action{{ID: "showApp", Default: ShortcutMainWindow, Run: func() { s.Main.Show("") }}}
	if cfg.Features.Enabled("spotlight") {
		actions = append([]shortcuts.Action{{ID: "spotlight", Default: ShortcutSpotlight, Run: s.Spotlight.Toggle}}, actions...)
	}
	s.Shortcuts = shortcuts.NewService(filepath.Join(cfg.DataDir, "shortcuts.json"), actions)
	s.NativeNotifications = s.setupNotifications()
	s.setupUpdates()
	return s
}

// mainWindowLifecycle is the main window's memory policy. Destroying a
// minimised window is macOS-only (kora-os): on Windows/Linux its taskbar
// button would vanish and the user would lose their page state.
func mainWindowLifecycle(goos string) desktop.LazyOptions {
	opts := desktop.LazyOptions{
		TrimMemoryAfterBlur: 45 * time.Second,
		ReleaseMemory:       func() { desktop.ReleaseMemory(nil) },
	}
	if goos == "darwin" {
		opts.DestroyWhenMinimisedAfter = 2 * time.Minute
	}
	return opts
}

// Attach binds the shell to the running app: tray, shortcuts, dock reopen,
// and the first main window once the app has started.
func (s *Shell) Attach(app *application.App) {
	s.app = app
	s.setupTray()
	s.setupShortcuts()
	s.setupAppMenu()

	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		// After the status item exists: keep the tray icon next to the battery.
		desktop.PinTrayNextToBattery(trayAutosaveName(s.cfg.Name))
		if saved, err := settings.NewService(s.cfg.SettingsPath()).Get(); err == nil {
			applyDock(saved)
		}
		s.startUpdates()
		// Started at login: stay quietly in the tray (no window, no webview).
		if LaunchedAtLogin(os.Args) || desktop.LaunchedAsLoginItem() {
			return
		}
		s.Main.Show("")
	})
	// macOS: clicking the Dock icon with no window open recreates the main window.
	app.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(*application.ApplicationEvent) {
		s.Main.Show("")
	})
}

// prefersDark resolves the saved theme ("system" → OS appearance) before a
// window exists, so its background colour matches the first painted frame.
func (s *Shell) prefersDark() bool {
	saved, err := settings.NewService(s.cfg.SettingsPath()).Get()
	if err == nil {
		switch saved.Theme {
		case settings.ThemeDark:
			return true
		case settings.ThemeLight:
			return false
		}
	}
	return s.app != nil && s.app.Env.IsDarkMode()
}

// trayAutosaveName is the per-app key macOS uses to remember the tray position.
func trayAutosaveName(appName string) string {
	return strings.ReplaceAll(appName, " ", "") + "Tray"
}

// BroadcastSettings pushes saved settings to every window (theme sync) and
// applies the ones Go owns (Dock icon).
func (s *Shell) BroadcastSettings(st settings.Settings) {
	if s.app == nil {
		return
	}
	applyDock(st)
	s.app.Event.Emit(EventSettingsChanged, st)
}

func (s *Shell) setupTray() {
	tray := s.app.SystemTray.New()
	tray.SetTooltip(s.cfg.Name)
	if runtime.GOOS == "darwin" {
		tray.SetTemplateIcon(s.cfg.TrayIcon) // follows light/dark menu bar
	} else {
		tray.SetIcon(s.cfg.TrayIcon)
	}

	menu := s.app.NewMenu()
	if s.cfg.Features.Enabled("spotlight") {
		// Open after the tray menu has closed: showing the panel while the menu is
		// still tracking makes it lose focus at once, and blur hides it.
		menu.Add("Spotlight").SetAccelerator(ShortcutSpotlight).OnClick(func(*application.Context) {
			time.AfterFunc(150*time.Millisecond, func() { s.Spotlight.Show("") })
		})
	}
	menu.Add("Open " + s.cfg.Name).SetAccelerator(ShortcutMainWindow).OnClick(func(*application.Context) { s.Main.Show("") })
	menu.Add("Settings…").OnClick(func(*application.Context) { s.Main.Show("/settings") })
	menu.AddSeparator()
	menu.Add("Quit " + s.cfg.Name).OnClick(func(*application.Context) { s.app.Quit() })
	tray.SetMenu(menu)

	if runtime.GOOS == "windows" {
		// Windows convention: left click opens the app, right click shows the menu.
		tray.OnClick(func() { s.Main.Show("") })
	}
}

// setupAppMenu installs the macOS menu bar (Windows/Linux windows have none).
// Edit roles are what make ⌘C/⌘V/⌘A work inside the webview.
func (s *Shell) setupAppMenu() {
	if runtime.GOOS != "darwin" {
		return
	}
	menu := s.app.NewMenu()
	appMenu := menu.AddSubmenu(s.cfg.Name)
	appMenu.AddRole(application.About)
	appMenu.AddSeparator()
	appMenu.Add("Settings…").SetAccelerator("CmdOrCtrl+,").OnClick(func(*application.Context) { s.Main.Show("/settings") })
	appMenu.AddSeparator()
	appMenu.AddRole(application.Hide)
	appMenu.AddRole(application.HideOthers)
	appMenu.AddRole(application.UnHide)
	appMenu.AddSeparator()
	appMenu.AddRole(application.Quit)
	menu.AddRole(application.EditMenu)
	menu.AddRole(application.WindowMenu)
	s.app.Menu.Set(menu)
}

// Autostarter adapts Wails' login-item manager; nil until the app exists.
func (s *Shell) Autostarter() startup.Autostarter {
	if s.app == nil {
		return nil
	}
	return wailsAutostart{s.app.Autostart}
}

type wailsAutostart struct{ m *application.AutostartManager }

func (a wailsAutostart) Enable(args []string) error {
	return a.m.EnableWithOptions(application.AutostartOptions{Arguments: args})
}
func (a wailsAutostart) Disable() error           { return a.m.Disable() }
func (a wailsAutostart) IsEnabled() (bool, error) { return a.m.IsEnabled() }

// setupShortcuts registers the user's (or default) global shortcuts.
func (s *Shell) setupShortcuts() {
	s.Shortcuts.Start(s.app.GlobalShortcut)
}

func (s *Shell) newMainWindow(url string) desktop.Window {
	if url == "" {
		url = "/"
	}
	opts := MainWindow(s.cfg, runtime.GOOS, s.prefersDark())
	opts.URL = url
	opts.KeyBindings = map[string]func(application.Window){
		"CmdOrCtrl+W": func(application.Window) { s.Main.Destroy() },
	}
	win := &wailsWindow{w: s.app.Window.NewWithOptions(opts)}
	// Opened from the tray/shortcut while another app is active: bring it forward.
	win.w.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) { win.Focus() })

	// User closes the window: keep running in the tray, but free the webview.
	win.w.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if s.Main.Owns(win) { // our own Destroy() passes straight through
			e.Cancel()
			s.Main.Destroy()
		}
	})
	win.w.OnWindowEvent(events.Common.WindowMinimise, func(*application.WindowEvent) { s.Main.Minimised() })
	win.w.OnWindowEvent(events.Common.WindowUnMinimise, func(*application.WindowEvent) { s.Main.Restored() })
	win.w.OnWindowEvent(events.Common.WindowLostFocus, func(*application.WindowEvent) { s.Main.Blurred() })
	win.w.OnWindowEvent(events.Common.WindowFocus, func(*application.WindowEvent) { s.Main.Focused() })
	return win
}

func (s *Shell) newSpotlightWindow(string) desktop.Window {
	w := s.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "spotlight",
		Title:            s.cfg.Name + " Spotlight",
		URL:              "/spotlight.html", // separate light bundle, no router/app shell
		Width:            spotlightWidth,
		Height:           spotlightHeight,
		Frameless:        true,
		AlwaysOnTop:      true,
		Hidden:           true,
		DisableResize:    true,
		BackgroundType:   application.BackgroundTypeTransparent,
		BackgroundColour: application.NewRGBA(0, 0, 0, 0),
		Mac: application.MacWindow{
			TitleBar:    application.MacTitleBarHidden,
			WindowClass: application.MacWindowClassPanel,
			PanelPreferences: application.MacPanelPreferences{
				NonActivating: true,
				FloatingPanel: true,
			},
			WindowLevel: application.MacWindowLevelFloating,
			CollectionBehavior: application.MacWindowCollectionBehaviorCanJoinAllSpaces |
				application.MacWindowCollectionBehaviorFullScreenAuxiliary,
		},
		Windows: application.WindowsWindow{
			DisableFramelessWindowDecorations: true,
			HiddenOnTaskbar:                   true,
		},
	})
	win := &wailsWindow{w: w, placeTopCentre: true}
	// First open: WebView2 isn't ready when Show/Focus run, so focus again
	// once it is, or the search box would not receive keystrokes.
	w.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		if s.Spotlight.Visible() {
			win.Focus()
		}
	})

	w.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if s.Spotlight.Owns(win) {
			e.Cancel()
			s.Spotlight.Hide()
		}
	})
	// Click elsewhere: dismiss like macOS Spotlight. Events are delivered
	// asynchronously, so a stale blur from the previous hide can arrive after the
	// panel is shown again: only hide if it is really not focused right now.
	w.OnWindowEvent(events.Common.WindowLostFocus, func(*application.WindowEvent) {
		if !w.IsFocused() {
			s.Spotlight.Hide()
		}
	})
	// However it got hidden (us, the user, AppKit), start the idle-destroy clock.
	w.OnWindowEvent(events.Common.WindowHide, func(*application.WindowEvent) { s.Spotlight.Hidden() })
	return win
}

// wailsWindow adapts a Wails window to desktop.Window.
type wailsWindow struct {
	w              *application.WebviewWindow
	placeTopCentre bool
}

func (x *wailsWindow) Show() {
	if x.placeTopCentre {
		desktop.KeepPanelOnDeactivate(x.w.NativeWindow())
		x.moveToTopCentre()
	}
	x.w.Show()
}

// Focus asks Wails for focus, then forces the window to the foreground where
// the OS would otherwise refuse (Windows when another app is active).
func (x *wailsWindow) Focus() {
	x.w.Focus()
	desktop.BringToFront(x.w.NativeWindow())
}
func (x *wailsWindow) Hide()           { x.w.Hide() }
func (x *wailsWindow) IsVisible() bool { return x.w.IsVisible() }

func (x *wailsWindow) Navigate(path string) { x.w.EmitEvent(EventNavigate, path) }

func (x *wailsWindow) Destroy() {
	desktop.ReleaseWebView(x.w.NativeWindow())
	x.w.Close()
}

// moveToTopCentre places the panel like macOS Spotlight: centred, near the top
// of the screen under the mouse (native on macOS, work area elsewhere).
func (x *wailsWindow) moveToTopCentre() {
	if desktop.PlaceTopCentre(x.w.NativeWindow(), spotlightWidth, spotlightHeight, spotlightTop) {
		return
	}
	screen, err := x.w.GetScreen()
	if err != nil || screen == nil {
		x.w.Center()
		return
	}
	area := screen.WorkArea
	x.w.SetPosition(area.X+(area.Width-spotlightWidth)/2, area.Y+spotlightTop)
}
