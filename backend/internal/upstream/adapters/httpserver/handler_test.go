package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/kiesthardt/ainym/backend/internal/upstream/adapters/memory"
	"github.com/kiesthardt/ainym/backend/internal/upstream/app"
	"github.com/kiesthardt/ainym/backend/internal/upstream/domain"
)

type noopProbe struct{}

func (noopProbe) Probe(context.Context, domain.UpstreamConfig) error { return nil }

func newTestMux(svc *app.Service) http.Handler {
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		RegisterRoutes(r, svc)
	})
	return r
}

func TestGetUpstreamDefault(t *testing.T) {
	svc := &app.Service{Repo: memory.NewRepository(), Prober: noopProbe{}}
	s := httptest.NewServer(newTestMux(svc))
	t.Cleanup(s.Close)

	res, err := http.Get(s.URL + "/api/v1/upstream")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	var got upstreamResponse
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Provider != string(domain.ProviderOpenAI) {
		t.Fatalf("provider %q", got.Provider)
	}
	if got.BaseURL == "" {
		t.Fatal("expected default base URL")
	}
}

func TestPutUpstreamValidation(t *testing.T) {
	svc := &app.Service{Repo: memory.NewRepository(), Prober: noopProbe{}}
	s := httptest.NewServer(newTestMux(svc))
	t.Cleanup(s.Close)

	body := map[string]any{
		"provider":       "nope",
		"baseUrl":        "",
		"timeoutSeconds": 30,
	}
	raw, _ := json.Marshal(body)
	req, err := http.NewRequest(http.MethodPut, s.URL+"/api/v1/upstream", bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("status %d", res.StatusCode)
	}
}

func TestPutThenGetRoundTrip(t *testing.T) {
	svc := &app.Service{Repo: memory.NewRepository(), Prober: noopProbe{}}
	s := httptest.NewServer(newTestMux(svc))
	t.Cleanup(s.Close)

	put := upstreamPutRequest{
		Provider:       string(domain.ProviderOpenAICompatible),
		BaseURL:        "https://example.com/v1",
		TimeoutSeconds: 42,
	}
	raw, _ := json.Marshal(put)
	req, err := http.NewRequest(http.MethodPut, s.URL+"/api/v1/upstream", bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("put status %d", res.StatusCode)
	}

	res, err = http.Get(s.URL + "/api/v1/upstream")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var got upstreamResponse
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Provider != string(domain.ProviderOpenAICompatible) {
		t.Fatalf("provider %q", got.Provider)
	}
	if got.BaseURL != "https://example.com/v1" {
		t.Fatalf("baseUrl %q", got.BaseURL)
	}
	if got.TimeoutSeconds != 42 {
		t.Fatalf("timeout %d", got.TimeoutSeconds)
	}
}
