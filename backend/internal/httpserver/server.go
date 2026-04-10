package httpserver

import (
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// Options configures the HTTP server.
type Options struct {
	// Addr is the listen address, e.g. ":8080".
	Addr string
	// Logger is optional; defaults to slog.Default().
	Logger *slog.Logger
}

// NewMux returns a handler with /health and /api (placeholder); no static UI.
func NewMux() http.Handler {
	inner := http.HandlerFunc(apiHandler)
	return withCORS(inner)
}

func apiHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/health" && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(`{"status":"ok"}`))
		}
		return
	}
	http.NotFound(w, r)
}

// withCORS wraps h. When CORS_ALLOW_ORIGIN is set, responses include ACAO (and OPTIONS preflight for /api and /health).
func withCORS(h http.Handler) http.Handler {
	origin := strings.TrimSpace(os.Getenv("CORS_ALLOW_ORIGIN"))
	if origin == "" {
		return h
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions && (r.URL.Path == "/health" || strings.HasPrefix(r.URL.Path, "/api/")) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		h.ServeHTTP(w, r)
	})
}

// ListenAddr returns $PORT on 0.0.0.0 if set, otherwise opts.Addr, or ":8080".
func ListenAddr(opts Options) string {
	if opts.Addr != "" {
		return opts.Addr
	}
	if p := strings.TrimSpace(os.Getenv("PORT")); p != "" {
		if _, err := strconv.Atoi(p); err == nil {
			return ":" + p
		}
	}
	return ":8080"
}

// NewServer returns an http.Server for the anonymizer HTTP surface.
func NewServer(opts Options) *http.Server {
	return &http.Server{
		Addr:              ListenAddr(opts),
		Handler:           NewMux(),
		ReadHeaderTimeout: 10 * time.Second,
	}
}
