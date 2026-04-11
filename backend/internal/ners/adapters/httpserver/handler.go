package httpserver

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/kiesthardt/ainym/backend/internal/ners"
)

// Handler proxies NER calls to the ners service when Client is non-nil.
type Handler struct {
	Client *ners.Client
}

type errorResponse struct {
	Error string `json:"error"`
}

// RegisterRoutes mounts POST /ners/anonymize and PUT /ners/model-cache on r (under /api/v1).
func RegisterRoutes(r chi.Router, h *Handler) {
	if h == nil {
		return
	}
	r.Post("/ners/anonymize", h.postAnonymize)
	r.Put("/ners/model-cache", h.putModelCache)
}

type anonymizeBody struct {
	Text  string `json:"text"`
	Model string `json:"model"`
}

func (h *Handler) postAnonymize(w http.ResponseWriter, r *http.Request) {
	if h.Client == nil {
		writeJSON(w, http.StatusServiceUnavailable, errorResponse{Error: "ners client not configured (set NERS_BASE_URL)"})
		return
	}
	var body anonymizeBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid JSON"})
		return
	}
	if body.Model == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "model required"})
		return
	}
	out, err := h.Client.Anonymize(r.Context(), body.Text, body.Model)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, errorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, out)
}

type modelCacheBody struct {
	MaxLoadedModels int `json:"max_loaded_models"`
}

func (h *Handler) putModelCache(w http.ResponseWriter, r *http.Request) {
	if h.Client == nil {
		writeJSON(w, http.StatusServiceUnavailable, errorResponse{Error: "ners client not configured (set NERS_BASE_URL)"})
		return
	}
	var body modelCacheBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid JSON"})
		return
	}
	out, err := h.Client.SetModelCacheMax(r.Context(), body.MaxLoadedModels)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, errorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
