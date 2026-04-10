package ports

import (
	"context"

	"github.com/kiesthardt/ainym/backend/internal/upstream/domain"
)

// Repository persists upstream configuration (in-memory or future store).
type Repository interface {
	Get(ctx context.Context) (domain.UpstreamConfig, error)
	Save(ctx context.Context, cfg domain.UpstreamConfig) error
}

// Prober checks reachability of the upstream LLM API using stored config.
type Prober interface {
	Probe(ctx context.Context, cfg domain.UpstreamConfig) error
}
