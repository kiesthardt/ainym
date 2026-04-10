package httpserver

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/kiesthardt/ainym/backend/internal/upstream/adapters/httpprobe"
	"github.com/kiesthardt/ainym/backend/internal/upstream/adapters/memory"
	upstreamhttpserver "github.com/kiesthardt/ainym/backend/internal/upstream/adapters/httpserver"
	"github.com/kiesthardt/ainym/backend/internal/upstream/app"
)

func newAPIRouter() http.Handler {
	repo := memory.NewRepository()
	probe := httpprobe.New()
	svc := &app.Service{Repo: repo, Prober: probe}

	r := chi.NewRouter()
	r.HandleFunc("/health", healthHandler)

	r.Route("/api/v1", func(r chi.Router) {
		upstreamhttpserver.RegisterRoutes(r, svc)
	})

	r.NotFound(notFoundHandler)
	return r
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodGet {
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}
}

func notFoundHandler(w http.ResponseWriter, r *http.Request) {
	http.NotFound(w, r)
}
