//go:build !darwin

package desktop

// PinTrayNextToBattery is macOS-only (menu bar ordering); other trays are
// ordered by the OS or the user.
func PinTrayNextToBattery(string) {}

// LaunchedAsLoginItem is macOS-only; elsewhere the autostart flag is used.
func LaunchedAsLoginItem() bool { return false }

// SetDockBadge is macOS-only.
func SetDockBadge(string) {}

// SetDockIconVisible is macOS-only (there is no Dock elsewhere).
func SetDockIconVisible(bool) {}
