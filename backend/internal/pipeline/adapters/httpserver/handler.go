package httpserver

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/kiesthardt/ainym/backend/internal/llm"
	"github.com/kiesthardt/ainym/backend/internal/pipeline"
	"github.com/kiesthardt/ainym/backend/internal/upstream/app"
)

// Handler serves POST /chat and GET /audit.
type Handler struct {
	Upstream *app.Service
	Proxy    *app.ProxyService
	Audit    *pipeline.AuditLog
	LLM      *llm.Client
}

// RegisterRoutes mounts /chat and /audit on r (under /api/v1).
func RegisterRoutes(r chi.Router, h *Handler) {
	r.Post("/chat", h.postChat)
	r.Get("/audit", h.getAudit)
}

type errorResponse struct {
	Error string `json:"error"`
}

func (h *Handler) postChat(w http.ResponseWriter, r *http.Request) {
	if h == nil || h.Upstream == nil || h.Proxy == nil || h.LLM == nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
		return
	}

	var body pipeline.ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid JSON"})
		return
	}
	if len(body.Messages) == 0 {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "messages required"})
		return
	}

	ext, err := h.Upstream.GetConfig(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
		return
	}
	px, err := h.Proxy.GetConfig(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
		return
	}

	proxyOut, final, err := pipeline.RunChat(r.Context(), h.LLM, px, ext, body.Messages, h.Audit)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, errorResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, pipeline.ChatResponse{
		ProxyOutput: proxyOut,
		Content:     final,
	})
}

func (h *Handler) getAudit(w http.ResponseWriter, r *http.Request) {
	if h == nil || h.Audit == nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
		return
	}

	stage := strings.TrimSpace(r.URL.Query().Get("stage"))
	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}

	var filter pipeline.Stage
	switch stage {
	case "", "all":
		filter = ""
	case "proxy":
		filter = pipeline.StageProxy
	case "external":
		filter = pipeline.StageExternal
	default:
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid stage"})
		return
	}

	entries := h.Audit.List(filter, limit)
	writeJSON(w, http.StatusOK, pipeline.AuditListResponse{Entries: entries})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
