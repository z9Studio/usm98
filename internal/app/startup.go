package app

import "slices"

// AutostartFlag is passed by the login item so the app starts in the tray
// instead of popping its window over the user's desktop.
const AutostartFlag = "--autostart"

// LaunchedAtLogin reports whether args carry the autostart flag.
func LaunchedAtLogin(args []string) bool {
	return slices.Contains(args, AutostartFlag)
}
