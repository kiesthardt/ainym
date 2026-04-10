package memory

import (
	"context"
	"sync"

	"github.com/kiesthardt/ainym/backend/internal/upstream/domain"
)

// Repository is a thread-safe in-memory store for upstream config.
type Repository struct {
	mu  sync.RWMutex
	has bool
	cfg domain.UpstreamConfig
}

// NewRepository returns an empty repository (Get returns defaults until Save).
func NewRepository() *Repository {
	return &Repository{}
}

// Get returns saved config or domain defaults when nothing was saved.
func (r *Repository) Get(context.Context) (domain.UpstreamConfig, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if !r.has {
		return domain.DefaultConfig(), nil
	}
	return r.cfg, nil
}

// Save replaces the stored configuration.
func (r *Repository) Save(_ context.Context, cfg domain.UpstreamConfig) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cfg = cfg
	r.has = true
	return nil
}
