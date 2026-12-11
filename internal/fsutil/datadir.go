package fsutil

import (
	"os"
	"path/filepath"
)

// UserDataDir is the per-user directory for an app's data: the OS config dir
// (e.g. ~/Library/Application Support/<appID> on macOS, ~/.config/<appID> on
// Linux), or the temp dir when the OS cannot provide one (e.g. $HOME unset),
// so the app still starts.
func UserDataDir(appID string) string {
	base, err := os.UserConfigDir()
	if err != nil {
		base = os.TempDir()
	}
	return filepath.Join(base, appID)
}
