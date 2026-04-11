package httpprobe

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/kiesthardt/ainym/backend/internal/upstream/domain"
)

// Prober performs a lightweight GET /models (or equivalent) against the upstream base URL.
type Prober struct {
	HTTP *http.Client
}

// New returns a Prober with a client that does not impose its own deadline (uses request context + cfg.Timeout).
func New() *Prober {
	return &Prober{HTTP: &http.Client{}}
}

// Probe implements ports.Prober.
func (p *Prober) Probe(ctx context.Context, cfg domain.UpstreamConfig) error {
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return err
	}

	if cfg.Provider == domain.ProviderPassthrough {
		return nil
	}

	client := p.HTTP
	if client == nil {
		client = http.DefaultClient
	}

	base := strings.TrimRight(cfg.BaseURL, "/")
	path := "/models"
	if cfg.Provider == domain.ProviderNers {
		path = "/health"
	}
	u := base + path

	reqCtx := ctx
	cancel := func() {}
	if cfg.Timeout > 0 {
		reqCtx, cancel = context.WithTimeout(ctx, cfg.Timeout)
	}
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}

	switch cfg.Provider {
	case domain.ProviderAnthropic:
		if cfg.APIKey != "" {
			req.Header.Set("x-api-key", cfg.APIKey)
		}
		req.Header.Set("anthropic-version", "2023-06-01")
	case domain.ProviderNers:
		// NERS has no API key on /health.
	default:
		if cfg.APIKey != "" {
			req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
		}
	}

	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("upstream request: %w", err)
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, res.Body)

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("upstream returned status %d", res.StatusCode)
	}
	return nil
}
