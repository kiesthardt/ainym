package memory

import (
	"context"
	"sync"

	"github.com/kiesthardt/ainym/backend/internal/upstream/domain"
	"github.com/kiesthardt/ainym/backend/internal/upstream/ports"
)

// Store holds external and proxy stage configs in memory for one process.
type Store struct {
	mu sync.RWMutex

	extSaved bool
	ext    domain.StageConfig

	proxySaved bool
	proxy      domain.StageConfig
}

// NewStore returns an empty store (reads fall back to domain defaults until Save).
func NewStore() *Store {
	return &Store{}
}

// GetExternal returns saved external stage or defaults.
func (s *Store) GetExternal(context.Context) (domain.StageConfig, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.extSaved {
		return domain.DefaultExternalStage(), nil
	}
	return s.ext, nil
}

// SaveExternal replaces the external stage.
func (s *Store) SaveExternal(_ context.Context, cfg domain.StageConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ext = cfg
	s.extSaved = true
	return nil
}

// GetProxy returns saved proxy stage or defaults.
func (s *Store) GetProxy(context.Context) (domain.StageConfig, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.proxySaved {
		return domain.DefaultProxyStage(), nil
	}
	return s.proxy, nil
}

// SaveProxy replaces the proxy stage.
func (s *Store) SaveProxy(_ context.Context, cfg domain.StageConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.proxy = cfg
	s.proxySaved = true
	return nil
}

// ExternalRepo adapts Store to ports.Repository (external stage only).
type ExternalRepo struct {
	S *Store
}

func (e ExternalRepo) Get(ctx context.Context) (domain.StageConfig, error) {
	return e.S.GetExternal(ctx)
}

func (e ExternalRepo) Save(ctx context.Context, cfg domain.StageConfig) error {
	return e.S.SaveExternal(ctx, cfg)
}

// ProxyRepo adapts Store to ports.ProxyRepository.
type ProxyRepo struct {
	S *Store
}

func (p ProxyRepo) Get(ctx context.Context) (domain.StageConfig, error) {
	return p.S.GetProxy(ctx)
}

func (p ProxyRepo) Save(ctx context.Context, cfg domain.StageConfig) error {
	return p.S.SaveProxy(ctx, cfg)
}

// NewRepository returns an isolated external-stage repository (own store; proxy defaults unused).
func NewRepository() ports.Repository {
	s := NewStore()
	return ExternalRepo{S: s}
}
