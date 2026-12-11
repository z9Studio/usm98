//go:build pprof

package main

// Build with `go build -tags pprof` (or `wails3 build EXTRA_TAGS=pprof`) to
// profile memory/CPU: http://127.0.0.1:6060/debug/pprof/. Loopback only, and
// never compiled into normal builds.

import (
	"log/slog"
	"net/http"
	_ "net/http/pprof" //nolint:gosec // opt-in debug build, bound to loopback
	"time"
)

func init() {
	go func() {
		srv := &http.Server{Addr: "127.0.0.1:6060", ReadHeaderTimeout: 5 * time.Second}
		slog.Info("pprof listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil {
			slog.Error("pprof stopped", "error", err)
		}
	}()
}
