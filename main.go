package main

import (
	_ "embed"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime/debug"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/luviaGroup/go-boilerplate/frontend"
	"github.com/luviaGroup/go-boilerplate/internal/app"
	"github.com/luviaGroup/go-boilerplate/internal/brand"
	"github.com/luviaGroup/go-boilerplate/internal/features"
	"github.com/luviaGroup/go-boilerplate/internal/fsutil"
	"github.com/luviaGroup/go-boilerplate/internal/logger"
)

// version is overridden at build time: -ldflags "-X main.version=1.0.0".
var version = "dev"

//go:embed build/trayicon.png
var trayIcon []byte

func main() {
	// RAM-first GC tuning (kora-os): collect sooner, and treat 64 MiB as a soft
	// ceiling so an idle tray app hands memory back to the OS.
	debug.SetGCPercent(35)
	debug.SetMemoryLimit(64 << 20)

	cfg := app.Config{
		Name: brand.Name, ID: brand.ID, Version: version, DataDir: fsutil.UserDataDir(brand.ID),
		TrayIcon: trayIcon, Features: features.Default(), UpdateFeed: brand.UpdateFeed,
	}

	log, closeLog, err := logger.New(logger.Options{Dir: cfg.DataDir, Debug: version == "dev", Stderr: os.Stderr})
	if err != nil {
		slog.Warn("file logging unavailable, using stderr", "error", err)
		log, closeLog = slog.Default(), func() error { return nil }
	}
	flushLog := func() {
		if err := closeLog(); err != nil {
			fmt.Fprintln(os.Stderr, "close log:", err)
		}
	}
	defer flushLog()
	slog.SetDefault(log)
	// Wails logs every asset request at Info; keep only its warnings and errors.
	cfg.Logger = logger.AtLeast(log, slog.LevelWarn)
	log.Info("starting", "app", brand.Name, "version", version)

	if err := run(cfg); err != nil {
		reportStartupError(cfg.DataDir, err)
		flushLog() // os.Exit skips deferred calls
		os.Exit(1)
	}
}

func run(cfg app.Config) error {
	shell := app.NewShell(cfg)
	wailsApp := application.New(app.Options(cfg, frontend.Dist(), shell))
	shell.Attach(wailsApp)
	return wailsApp.Run()
}

// reportStartupError logs to stderr and to <DataDir>/startup.log, because GUI
// builds (notably Windows -H windowsgui) have no console to show stderr.
func reportStartupError(dataDir string, err error) {
	slog.Error("app failed to start", "error", err)
	if mkErr := os.MkdirAll(dataDir, 0o700); mkErr != nil {
		slog.Error("could not create data dir for startup log", "path", dataDir, "error", mkErr)
		return
	}
	logPath := filepath.Join(dataDir, "startup.log")
	if writeErr := os.WriteFile(logPath, fmt.Appendf(nil, "app failed to start: %v\n", err), 0o600); writeErr != nil {
		slog.Error("could not write startup log", "path", logPath, "error", writeErr)
	}
}
