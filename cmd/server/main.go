// Command server runs the app headless for a VPS or any machine without a
// display: the same UI, served to a browser. Pure Go (CGO_ENABLED=0), so it
// cross-compiles to a static Linux binary.
//
//	server                                  # http://127.0.0.1:8088, token in <data dir>/server.token
//	server -public-host app.example.com     # behind a TLS reverse proxy on the same box (recommended)
//	server -addr 0.0.0.0:8088 -allow-remote # reachable from other machines directly (containers)
//
// Every flag also reads an env var (APP_ADDR, APP_ALLOW_REMOTE=1,
// APP_PUBLIC_HOST, APP_DATA_DIR); the access token is env-only (APP_TOKEN) so it never shows
// up in `ps`.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"

	"github.com/luviaGroup/go-boilerplate/frontend"
	"github.com/luviaGroup/go-boilerplate/internal/brand"
	"github.com/luviaGroup/go-boilerplate/internal/features"
	"github.com/luviaGroup/go-boilerplate/internal/fsutil"
	"github.com/luviaGroup/go-boilerplate/internal/headless"
	"github.com/luviaGroup/go-boilerplate/internal/logger"
)

// version is overridden at build time: -ldflags "-X main.version=1.0.0".
var version = "dev"

func main() {
	// Same RAM-first GC tuning as the desktop app.
	debug.SetGCPercent(35)
	debug.SetMemoryLimit(64 << 20)

	opts, err := parseOptions(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	// Logs go to stderr (journald / docker logs) and a rotating file in the data dir.
	log, closeLog, err := logger.New(logger.Options{Dir: opts.DataDir, Debug: version == "dev", Stderr: os.Stderr})
	if err != nil {
		slog.Warn("file logging unavailable, using stderr", "error", err)
		log, closeLog = slog.Default(), func() error { return nil }
	}
	slog.SetDefault(log)
	log.Info("starting server", "app", brand.Name, "version", version, "data", opts.DataDir)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err = headless.Run(ctx, opts)
	stop()
	if err != nil {
		log.Error("server stopped", "error", err)
	} else {
		log.Info("server stopped")
	}
	if cerr := closeLog(); cerr != nil {
		fmt.Fprintln(os.Stderr, "close log:", cerr)
	}
	if err != nil {
		os.Exit(1)
	}
}

func parseOptions(args []string) (headless.Options, error) {
	opts := headless.Options{
		Name:    brand.Name,
		Version: version,
		Token:   os.Getenv("APP_TOKEN"),
		Assets:  frontend.Dist(),
	}
	if features.Default().Enabled("updates") {
		opts.UpdateFeed = brand.UpdateFeed
	}

	fs := flag.NewFlagSet("server", flag.ContinueOnError)
	fs.StringVar(&opts.Addr, "addr", envOr("APP_ADDR", "127.0.0.1:8088"), "listen address (env APP_ADDR)")
	fs.BoolVar(&opts.AllowRemote, "allow-remote", os.Getenv("APP_ALLOW_REMOTE") == "1",
		"allow a non-loopback -addr (env APP_ALLOW_REMOTE=1); put a TLS reverse proxy in front")
	fs.StringVar(&opts.DataDir, "data-dir", envOr("APP_DATA_DIR", fsutil.UserDataDir(brand.ID)),
		"settings, logs and the generated token (env APP_DATA_DIR)")
	publicHosts := fs.String("public-host", os.Getenv("APP_PUBLIC_HOST"),
		"comma-separated domains a TLS reverse proxy forwards to this loopback server (env APP_PUBLIC_HOST)")
	if err := fs.Parse(args); err != nil {
		return opts, err
	}
	if fs.NArg() > 0 {
		return opts, fmt.Errorf("unexpected arguments: %v", fs.Args())
	}
	for h := range strings.SplitSeq(*publicHosts, ",") {
		if h = strings.TrimSpace(h); h != "" {
			opts.PublicHosts = append(opts.PublicHosts, h)
		}
	}
	return opts, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
