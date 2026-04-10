package httpserver

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/kiesthardt/ainym/backend/internal/upstream/app"
	"github.com/kiesthardt/ainym/backend/internal/upstream/domain"
)

// RegisterRoutes mounts GET/PUT /upstream and POST /upstream/test on r (prefix /api/v1 is the caller's mount).
func RegisterRoutes(r chi.Router, svc *app.Service) {
	r.Get("/upstream", get(svc))
	r.Put("/upstream", put(svc))
	r.Post("/upstream/test", test(svc))
}

type upstreamResponse struct {
	Provider       string `json:"provider"`
	BaseURL        string `json:"baseUrl"`
	TimeoutSeconds int    `json:"timeoutSeconds"`
	APIKeySet      bool   `json:"apiKeySet"`
}

type upstreamPutRequest struct {
	Provider       string  `json:"provider"`
	BaseURL        string  `json:"baseUrl"`
	TimeoutSeconds int     `json:"timeoutSeconds"`
	APIKey         *string `json:"apiKey,omitempty"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type okResponse struct {
	OK bool `json:"ok"`
}

func get(svc *app.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cfg, err := svc.GetConfig(r.Context())
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
			return
		}
		cfg.Normalize()
		resp := upstreamResponse{
			Provider:       string(cfg.Provider),
			BaseURL:        cfg.BaseURL,
			TimeoutSeconds: int(cfg.Timeout.Seconds()),
			APIKeySet:      cfg.APIKey != "",
		}
		writeJSON(w, http.StatusOK, resp)
	}
}

func put(svc *app.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body upstreamPutRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid JSON"})
			return
		}

		cur, err := svc.GetConfig(r.Context())
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
			return
		}
		cur.Normalize()

		next := mergeUpstream(cur, body)
		next.Normalize()

		if err := svc.SetConfig(r.Context(), next); err != nil {
			if isValidationErr(err) {
				writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
				return
			}
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func test(svc *app.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := svc.TestConnection(r.Context()); err != nil {
			if isValidationErr(err) {
				writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
				return
			}
			writeJSON(w, http.StatusBadGateway, errorResponse{Error: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, okResponse{OK: true})
	}
}

func mergeUpstream(cur domain.UpstreamConfig, body upstreamPutRequest) domain.UpstreamConfig {
	next := cur
	if body.Provider != "" {
		next.Provider = domain.ProviderKind(strings.TrimSpace(body.Provider))
	}
	next.BaseURL = strings.TrimSpace(body.BaseURL)
	if body.TimeoutSeconds > 0 {
		next.Timeout = time.Duration(body.TimeoutSeconds) * time.Second
	}
	if body.APIKey != nil {
		next.APIKey = *body.APIKey
	}
	return next
}

func isValidationErr(err error) bool {
	return errors.Is(err, domain.ErrInvalidProvider) ||
		errors.Is(err, domain.ErrInvalidBaseURL) ||
		errors.Is(err, domain.ErrMissingBaseURL) ||
		errors.Is(err, domain.ErrInvalidTimeout)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
