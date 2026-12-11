package app_test

import (
	"testing"

	"github.com/luviaGroup/go-boilerplate/internal/app"
	"github.com/luviaGroup/go-boilerplate/internal/web"
)

// The frontend listens to the same names over Wails (desktop) and SSE (server).
func TestDesktopAndServerShareEventNames(t *testing.T) {
	if app.EventSettingsChanged != web.EventSettingsChanged || app.EventUpdateAvailable != web.EventUpdateAvailable {
		t.Fatal("event names drifted between internal/app and internal/web")
	}
}
