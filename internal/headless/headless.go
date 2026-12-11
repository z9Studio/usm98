// Package headless runs the app as a server for a VPS or any machine without
// a display (kora-os' daemon mode): the same UI is served to a browser by
// internal/web, backed by the services that make sense without a desktop.
// Desktop-only services (windows, tray, global shortcuts, launch at login,
// Dock, native notifications) are simply not registered.
package headless

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/luviaGroup/go-boilerplate/internal/fsutil"
	"github.com/luviaGroup/go-boilerplate/internal/settings"
	"github.com/luviaGroup/go-boilerplate/internal/system"
	"github.com/luviaGroup/go-boilerplate/internal/updater"
	"github.com/luviaGroup/go-boilerplate/internal/web"
)

// TokenFile holds the generated access token inside DataDir (mode 0600).
const TokenFile = "server.token"

// minTokenLen keeps a hand-picked APP_TOKEN out of brute-force range.
const minTokenLen = 32

var (
	// ErrPublicAddr: listening beyond loopback needs an explicit opt-in.
	ErrPublicAddr = errors.New("refusing to listen on a non-loopback address without --allow-remote (put a TLS reverse proxy in front)")
	// ErrWeakToken: a provided token is too short.
	ErrWeakToken = fmt.Errorf("access token must be at least %d characters", minTokenLen)
)

// Options configure the server.
type Options struct {
	Name, Version string
	// Addr is host:port to listen on (Run only).
	Addr string
	// AllowRemote permits a non-loopback Addr.
	AllowRemote bool
	// PublicHosts are domains a reverse proxy forwards to a loopback Addr.
	PublicHosts []string
	// DataDir holds settings.json and the generated token.
	DataDir string
	// Token is the access token; empty reuses or generates DataDir/TokenFile.
	Token string
	// Assets is the built UI.
	Assets fs.FS
	// UpdateFeed enables the daily release check ("" disables it).
	UpdateFeed string
}

// Run validates opts, listens on opts.Addr and serves until ctx ends.
func Run(ctx context.Context, opts Options) error {
	if !IsLoopback(opts.Addr) && !opts.AllowRemote {
		return ErrPublicAddr
	}
	if opts.Token != "" && len(opts.Token) < minTokenLen {
		return ErrWeakToken
	}
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", opts.Addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	return Serve(ctx, ln, opts)
}

// Serve serves on ln until ctx ends, then shuts down gracefully. It closes ln.
func Serve(ctx context.Context, ln net.Listener, opts Options) error {
	token, err := accessToken(opts)
	if err != nil {
		_ = ln.Close() //nolint:errcheck // already failing; the token error is the one to report
		return err
	}

	hub := web.NewHub()
	settingsSvc := settings.NewService(filepath.Join(opts.DataDir, "settings.json"),
		settings.WithOnChange(func(s settings.Settings) { hub.Publish(web.EventSettingsChanged, s) }))
	systemSvc := system.NewService(opts.Name, opts.Version)
	updates := updater.NewService(updater.Checker{Current: opts.Version, FeedURL: opts.UpdateFeed},
		func(r updater.Result) { hub.Publish(web.EventUpdateAvailable, r) })

	// The browser can reach exactly these; keep names in sync with the frontend bridge.
	methods := web.Methods{
		"system.Info":             web.Func0(systemSvc.Info),
		"settings.Get":            web.Func0E(settingsSvc.Get),
		"settings.Update":         web.Func1E(settingsSvc.Update),
		"updater.CheckForUpdates": web.Ctx0E(updates.CheckForUpdates),
	}

	srv := &http.Server{
		Handler: web.New(web.Config{
			Name: opts.Name, Version: opts.Version, Token: token,
			AllowAnyHost: !IsLoopback(ln.Addr().String()), PublicHosts: opts.PublicHosts,
			Assets: opts.Assets, Methods: methods, Events: hub,
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second, // event streams lift their own deadline
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    64 << 10,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	srv.RegisterOnShutdown(hub.Close) // ends open event streams so Shutdown can finish

	if opts.UpdateFeed != "" {
		go updates.Run(ctx, 30*time.Second, 24*time.Hour)
	}

	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	slog.Info("serving", "url", "http://"+ln.Addr().String(), "remote", !IsLoopback(ln.Addr().String()))

	select {
	case err := <-errc:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}

// accessToken returns opts.Token, or the token in DataDir/TokenFile, creating
// it on first run. Reusing it keeps browsers signed in across restarts;
// delete the file to rotate.
func accessToken(opts Options) (string, error) {
	if opts.Token != "" {
		return opts.Token, nil
	}
	path := filepath.Join(opts.DataDir, TokenFile)
	if data, err := os.ReadFile(path); err == nil { //nolint:gosec // path is our own data dir
		if tok := strings.TrimSpace(string(data)); len(tok) >= minTokenLen {
			slog.Info("access token loaded", "file", path)
			return tok, nil
		}
	}
	tok := web.NewToken()
	if err := fsutil.WriteFileAtomic(path, []byte(tok+"\n")); err != nil {
		return "", fmt.Errorf("write token file: %w", err)
	}
	// Never log the token itself.
	slog.Info("access token created; paste it on the sign-in page", "file", path)
	return tok, nil
}

// IsLoopback reports whether addr (host:port) listens on loopback only.
// An empty host means every interface.
func IsLoopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil || host == "" {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
