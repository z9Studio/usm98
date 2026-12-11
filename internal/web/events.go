package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

const (
	// MaxSubscribers bounds open event streams (browser tabs).
	MaxSubscribers = 32
	// subscriberBuffer is how many events a slow tab may lag before it misses some.
	subscriberBuffer = 32
	keepAlive        = 25 * time.Second
)

// Event names shared with the frontend; they match the Wails events of the
// desktop app (pinned by a test in internal/app).
const (
	EventSettingsChanged = "settings:changed"
	EventUpdateAvailable = "update:available"
)

var (
	errHubClosed      = errors.New("event hub closed")
	errTooManyStreams = errors.New("too many event streams")
)

// Hub fans events out to Server-Sent Event streams. Publish never blocks: a
// subscriber whose buffer is full misses the event instead of stalling the app.
type Hub struct {
	mu     sync.Mutex
	subs   map[chan []byte]struct{}
	closed bool
}

// NewHub returns an empty hub.
func NewHub() *Hub {
	return &Hub{subs: make(map[chan []byte]struct{})}
}

// Publish sends a named JSON event to every subscriber.
func (h *Hub) Publish(name string, data any) {
	payload, err := json.Marshal(data)
	if err != nil {
		slog.Error("event not serialisable", "event", name, "error", err)
		return
	}
	frame := fmt.Appendf(nil, "event: %s\ndata: %s\n\n", name, payload)
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs {
		select {
		case ch <- frame:
		default: // slow reader: drop rather than block
		}
	}
}

// Subscribe opens a stream of SSE frames. cancel must be called when done.
func (h *Hub) Subscribe() (frames <-chan []byte, cancel func(), err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil, nil, errHubClosed
	}
	if len(h.subs) >= MaxSubscribers {
		return nil, nil, errTooManyStreams
	}
	ch := make(chan []byte, subscriberBuffer)
	h.subs[ch] = struct{}{}
	return ch, func() { h.remove(ch) }, nil
}

// Close ends every stream; later Subscribe calls fail. Safe to call twice.
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closed = true
	for ch := range h.subs {
		delete(h.subs, ch)
		close(ch)
	}
}

func (h *Hub) remove(ch chan []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.subs[ch]; ok {
		delete(h.subs, ch)
		close(ch)
	}
}

func (h *Hub) serve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	frames, cancel, err := h.Subscribe()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	defer cancel()

	rc := http.NewResponseController(w)
	// The server's WriteTimeout guards normal requests; a stream lives on.
	if err := rc.SetWriteDeadline(time.Time{}); err != nil && !errors.Is(err, http.ErrNotSupported) {
		slog.Warn("event stream deadline", "error", err)
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no") // nginx: do not buffer the stream

	send := func(b []byte) bool {
		if _, err := w.Write(b); err != nil {
			return false
		}
		return rc.Flush() == nil
	}
	if !send([]byte("event: ready\ndata: true\n\n")) {
		return
	}
	tick := time.NewTicker(keepAlive)
	defer tick.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-tick.C:
			if !send([]byte(": ping\n\n")) {
				return
			}
		case frame, open := <-frames:
			if !open || !send(frame) {
				return
			}
		}
	}
}
