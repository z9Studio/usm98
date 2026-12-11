// Package logger sets up structured logging for a desktop app: JSON lines in
// <data dir>/logs/app.log (rotated, private) — GUI builds have no console —
// plus human-readable text on stderr when one is attached.
package logger

import (
	"context"
	"io"
	"log/slog"
	"path/filepath"
)

const maxLogSize = 5 << 20 // 5 MiB per file, one backup

// Options configures New.
type Options struct {
	Dir    string    // app data dir; logs go to Dir/logs/app.log
	Debug  bool      // include debug records
	Stderr io.Writer // optional console output (nil = file only)
}

// New returns a logger and a function that flushes and closes the log file.
func New(opts Options) (*slog.Logger, func() error, error) {
	file, err := openRotating(filepath.Join(opts.Dir, "logs", "app.log"), maxLogSize)
	if err != nil {
		return nil, nil, err
	}
	level := slog.LevelInfo
	if opts.Debug {
		level = slog.LevelDebug
	}
	handlerOpts := &slog.HandlerOptions{Level: level}

	var handler slog.Handler = slog.NewJSONHandler(file, handlerOpts)
	if opts.Stderr != nil {
		handler = fanout{handler, slog.NewTextHandler(opts.Stderr, handlerOpts)}
	}
	return slog.New(handler), file.Close, nil
}

// fanout sends each record to every handler.
type fanout []slog.Handler

func (f fanout) Enabled(ctx context.Context, l slog.Level) bool {
	for _, h := range f {
		if h.Enabled(ctx, l) {
			return true
		}
	}
	return false
}

func (f fanout) Handle(ctx context.Context, r slog.Record) error {
	var first error
	for _, h := range f {
		if h.Enabled(ctx, r.Level) {
			if err := h.Handle(ctx, r.Clone()); err != nil && first == nil {
				first = err
			}
		}
	}
	return first
}

func (f fanout) WithAttrs(attrs []slog.Attr) slog.Handler {
	out := make(fanout, len(f))
	for i, h := range f {
		out[i] = h.WithAttrs(attrs)
	}
	return out
}

func (f fanout) WithGroup(name string) slog.Handler {
	out := make(fanout, len(f))
	for i, h := range f {
		out[i] = h.WithGroup(name)
	}
	return out
}

// AtLeast returns a logger sharing log's outputs but dropping records below
// min — e.g. Wails' per-request asset logs, which would flood the file at Info.
func AtLeast(log *slog.Logger, min slog.Level) *slog.Logger {
	return slog.New(minLevel{log.Handler(), min})
}

type minLevel struct {
	slog.Handler
	min slog.Level
}

func (m minLevel) Enabled(ctx context.Context, l slog.Level) bool {
	return l >= m.min && m.Handler.Enabled(ctx, l)
}

func (m minLevel) WithAttrs(attrs []slog.Attr) slog.Handler {
	return minLevel{m.Handler.WithAttrs(attrs), m.min}
}

func (m minLevel) WithGroup(name string) slog.Handler {
	return minLevel{m.Handler.WithGroup(name), m.min}
}
