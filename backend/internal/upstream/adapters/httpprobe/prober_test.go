package httpprobe

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/kiesthardt/ainym/backend/internal/upstream/domain"
)

func TestProbeOpenAICompatibleHitsModels(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	base := ts.URL + "/v1"
	cfg := domain.UpstreamConfig{
		Provider: domain.ProviderOpenAICompatible,
		BaseURL:  base,
		Timeout:  5 * time.Second,
		APIKey:   "secret",
	}
	cfg.Normalize()

	p := &Prober{HTTP: ts.Client()}
	if err := p.Probe(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
}

func TestProbeAnthropicUsesAPIKeyHeader(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("x-api-key") != "ak" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	cfg := domain.UpstreamConfig{
		Provider: domain.ProviderAnthropic,
		BaseURL:  ts.URL + "/v1",
		Timeout:  5 * time.Second,
		APIKey:   "ak",
	}
	cfg.Normalize()

	p := &Prober{HTTP: ts.Client()}
	if err := p.Probe(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
}

func TestProbeNERSHitsHealth(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	cfg := domain.UpstreamConfig{
		Provider: domain.ProviderNers,
		BaseURL:  ts.URL,
		Timeout:  5 * time.Second,
	}
	cfg.Normalize()

	p := &Prober{HTTP: ts.Client()}
	if err := p.Probe(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
}

func TestProbeFailsOnBadStatus(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()

	cfg := domain.UpstreamConfig{
		Provider: domain.ProviderOpenAICompatible,
		BaseURL:  ts.URL + "/v1",
		Timeout:  5 * time.Second,
	}
	cfg.Normalize()

	p := &Prober{HTTP: ts.Client()}
	if err := p.Probe(context.Background(), cfg); err == nil {
		t.Fatal("expected error")
	}
}
