package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/kiesthardt/ainym/backend/internal/upstream/domain"
	"github.com/kiesthardt/ainym/backend/internal/upstream/ports"
)

// ProxyService orchestrates proxy stage config and connection tests.
type ProxyService struct {
	Repo   ports.ProxyRepository
	Prober ports.Prober
}

// GetConfig returns the current proxy stage configuration.
func (s *ProxyService) GetConfig(ctx context.Context) (domain.StageConfig, error) {
	if s.Repo == nil {
		return domain.StageConfig{}, errors.New("repository is nil")
	}
	return s.Repo.Get(ctx)
}

// SetConfig validates and persists proxy stage config.
func (s *ProxyService) SetConfig(ctx context.Context, cfg domain.StageConfig) error {
	if s.Repo == nil {
		return errors.New("repository is nil")
	}
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("validate: %w", err)
	}
	return s.Repo.Save(ctx, cfg)
}

// TestConnection runs the prober on the proxy connection.
func (s *ProxyService) TestConnection(ctx context.Context) error {
	if s.Repo == nil {
		return errors.New("repository is nil")
	}
	if s.Prober == nil {
		return errors.New("prober is nil")
	}
	cfg, err := s.Repo.Get(ctx)
	if err != nil {
		return err
	}
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("validate: %w", err)
	}
	return s.Prober.Probe(ctx, cfg.Conn)
}
