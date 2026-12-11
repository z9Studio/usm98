package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
)

// maxRPCBody caps a request body; every call here takes small JSON values.
const maxRPCBody = 1 << 20

// errBadArgs marks a call whose arguments do not match the method.
var errBadArgs = errors.New("bad arguments")

// Method is one callable backend function. Build it with the Func* adapters,
// which check the argument count and decode each argument into its Go type.
type Method func(ctx context.Context, args []json.RawMessage) (any, error)

// Methods is the explicit allowlist of what the browser may call, keyed
// "<service>.<Method>" like the Wails bindings. Nothing else is reachable.
type Methods map[string]Method

// Func0 adapts func() R.
func Func0[R any](f func() R) Method {
	return func(_ context.Context, args []json.RawMessage) (any, error) {
		if err := arity(args, 0); err != nil {
			return nil, err
		}
		return f(), nil
	}
}

// Func0E adapts func() (R, error).
func Func0E[R any](f func() (R, error)) Method {
	return func(_ context.Context, args []json.RawMessage) (any, error) {
		if err := arity(args, 0); err != nil {
			return nil, err
		}
		return f()
	}
}

// Func1E adapts func(A) (R, error).
func Func1E[A, R any](f func(A) (R, error)) Method {
	return func(_ context.Context, args []json.RawMessage) (any, error) {
		a, err := arg1[A](args)
		if err != nil {
			return nil, err
		}
		return f(a)
	}
}

// Ctx0E adapts func(context.Context) (R, error); ctx ends with the request.
func Ctx0E[R any](f func(context.Context) (R, error)) Method {
	return func(ctx context.Context, args []json.RawMessage) (any, error) {
		if err := arity(args, 0); err != nil {
			return nil, err
		}
		return f(ctx)
	}
}

func arity(args []json.RawMessage, n int) error {
	if len(args) != n {
		return fmt.Errorf("%w: want %d, got %d", errBadArgs, n, len(args))
	}
	return nil
}

func arg1[A any](args []json.RawMessage) (A, error) {
	var a A
	if err := arity(args, 1); err != nil {
		return a, err
	}
	if err := json.Unmarshal(args[0], &a); err != nil {
		return a, fmt.Errorf("%w: %w", errBadArgs, err)
	}
	return a, nil
}

type rpcRequest struct {
	Method string            `json:"method"`
	Args   []json.RawMessage `json:"args"`
}

func (m Methods) serve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req rpcRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRPCBody)).Decode(&req); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			writeError(w, http.StatusRequestEntityTooLarge, "request too large")
			return
		}
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	call, ok := m[req.Method]
	if !ok {
		writeError(w, http.StatusNotFound, "unknown method")
		return
	}
	out, err := call(r.Context(), req.Args)
	switch {
	case errors.Is(err, errBadArgs):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		// Same contract as the Wails bindings: the JS promise rejects with the message.
		slog.Warn("rpc failed", "method", req.Method, "error", err)
		writeError(w, http.StatusInternalServerError, err.Error())
	default:
		writeJSON(w, http.StatusOK, out)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Warn("write response", "error", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
