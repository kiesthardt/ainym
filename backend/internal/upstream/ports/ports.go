package ports

import (
	"context"

	"github.com/kiesthardt/ainym/backend/internal/upstream/domain"
)

// Repository persists the external (upstream) stage (in-memory or future store).
type Repository interface {
	Get(ctx context.Context) (domain.StageConfig, error)
	Save(ctx context.Context, cfg domain.StageConfig) error
}

// ProxyRepository persists the proxy pipeline stage.
type ProxyRepository interface {
	Get(ctx context.Context) (domain.StageConfig, error)
	Save(ctx context.Context, cfg domain.StageConfig) error
}

// Prober checks reachability of the upstream LLM API using connection settings.
type Prober interface {
	Probe(ctx context.Context, cfg domain.UpstreamConfig) error
}
