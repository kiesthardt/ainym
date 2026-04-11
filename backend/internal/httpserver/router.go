package httpserver

import (
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/kiesthardt/ainym/backend/internal/llm"
	"github.com/kiesthardt/ainym/backend/internal/ners"
	nershttpserver "github.com/kiesthardt/ainym/backend/internal/ners/adapters/httpserver"
	"github.com/kiesthardt/ainym/backend/internal/pipeline"
	pipelinehttpserver "github.com/kiesthardt/ainym/backend/internal/pipeline/adapters/httpserver"
	"github.com/kiesthardt/ainym/backend/internal/upstream/adapters/httpprobe"
	"github.com/kiesthardt/ainym/backend/internal/upstream/adapters/memory"
	upstreamhttpserver "github.com/kiesthardt/ainym/backend/internal/upstream/adapters/httpserver"
	"github.com/kiesthardt/ainym/backend/internal/upstream/app"
)

func newAPIRouter() http.Handler {
	st := memory.NewStore()
	probe := httpprobe.New()
	upstreamSvc := &app.Service{Repo: memory.ExternalRepo{S: st}, Prober: probe}
	proxySvc := &app.ProxyService{Repo: memory.ProxyRepo{S: st}, Prober: probe}

	audit := pipeline.NewAuditLog(200)
	chatHandler := &pipelinehttpserver.Handler{
		Upstream: upstreamSvc,
		Proxy:    proxySvc,
		Audit:    audit,
		LLM:      llm.NewClient(),
	}

	var nersClient *ners.Client
	if base := strings.TrimSpace(os.Getenv("NERS_BASE_URL")); base != "" {
		c, err := ners.NewClient(base, nil)
		if err != nil {
			slog.Default().Error("ners client init failed", "err", err, "NERS_BASE_URL", base)
		} else {
			nersClient = c
		}
	}
	nersHandler := &nershttpserver.Handler{Client: nersClient}

	r := chi.NewRouter()
	r.HandleFunc("/health", healthHandler)

	r.Route("/api/v1", func(r chi.Router) {
		upstreamhttpserver.RegisterRoutes(r, upstreamSvc)
		upstreamhttpserver.RegisterProxyRoutes(r, proxySvc)
		pipelinehttpserver.RegisterRoutes(r, chatHandler)
		nershttpserver.RegisterRoutes(r, nersHandler)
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
