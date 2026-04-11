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

// RegisterProxyRoutes mounts GET/PUT /proxy and POST /proxy/test for the proxy pipeline stage.
func RegisterProxyRoutes(r chi.Router, svc *app.ProxyService) {
	r.Get("/proxy", getProxy(svc))
	r.Put("/proxy", putProxy(svc))
	r.Post("/proxy/test", testProxy(svc))
}

type stageResponse struct {
	Provider            string `json:"provider"`
	BaseURL             string `json:"baseUrl"`
	TimeoutSeconds      int    `json:"timeoutSeconds"`
	APIKeySet           bool   `json:"apiKeySet"`
	SystemPrompt        string `json:"systemPrompt"`
	Model               string `json:"model,omitempty"`
	SystemPromptDefault string `json:"systemPromptDefault,omitempty"`
}

type stagePutRequest struct {
	Provider       string  `json:"provider"`
	BaseURL        string  `json:"baseUrl"`
	TimeoutSeconds int     `json:"timeoutSeconds"`
	APIKey         *string `json:"apiKey,omitempty"`
	SystemPrompt   *string `json:"systemPrompt"`
	Model          *string `json:"model"`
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
		writeJSON(w, http.StatusOK, stageToResponse(cfg, false))
	}
}

func put(svc *app.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body stagePutRequest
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

		next := mergeStage(cur, body)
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

func getProxy(svc *app.ProxyService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cfg, err := svc.GetConfig(r.Context())
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
			return
		}
		cfg.Normalize()
		writeJSON(w, http.StatusOK, stageToResponse(cfg, true))
	}
}

func putProxy(svc *app.ProxyService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body stagePutRequest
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

		next := mergeStage(cur, body)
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

func testProxy(svc *app.ProxyService) http.HandlerFunc {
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

func stageToResponse(cfg domain.StageConfig, isProxy bool) stageResponse {
	resp := stageResponse{
		Provider:       string(cfg.Conn.Provider),
		BaseURL:        cfg.Conn.BaseURL,
		TimeoutSeconds: int(cfg.Conn.Timeout.Seconds()),
		APIKeySet:      cfg.Conn.APIKey != "",
		SystemPrompt:   cfg.SystemPrompt,
		Model:          cfg.Model,
	}
	if isProxy {
		resp.SystemPromptDefault = domain.DefaultProxySystemPrompt
	}
	return resp
}

func mergeStage(cur domain.StageConfig, body stagePutRequest) domain.StageConfig {
	next := cur
	if body.Provider != "" {
		next.Conn.Provider = domain.ProviderKind(strings.TrimSpace(body.Provider))
	}
	next.Conn.BaseURL = strings.TrimSpace(body.BaseURL)
	if body.TimeoutSeconds > 0 {
		next.Conn.Timeout = time.Duration(body.TimeoutSeconds) * time.Second
	}
	if body.APIKey != nil {
		next.Conn.APIKey = *body.APIKey
	}
	if body.SystemPrompt != nil {
		next.SystemPrompt = *body.SystemPrompt
	}
	if body.Model != nil {
		next.Model = *body.Model
	}
	return next
}

func isValidationErr(err error) bool {
	return errors.Is(err, domain.ErrInvalidProvider) ||
		errors.Is(err, domain.ErrInvalidBaseURL) ||
		errors.Is(err, domain.ErrMissingBaseURL) ||
		errors.Is(err, domain.ErrMissingModel) ||
		errors.Is(err, domain.ErrInvalidTimeout)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
