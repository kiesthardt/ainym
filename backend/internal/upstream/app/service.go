package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/kiesthardt/ainym/backend/internal/upstream/domain"
	"github.com/kiesthardt/ainym/backend/internal/upstream/ports"
)

// Service orchestrates external (upstream) stage config and connection tests.
type Service struct {
	Repo   ports.Repository
	Prober ports.Prober
}

// GetConfig returns the current stored configuration (secrets included in-memory).
func (s *Service) GetConfig(ctx context.Context) (domain.StageConfig, error) {
	if s.Repo == nil {
		return domain.StageConfig{}, errors.New("repository is nil")
	}
	return s.Repo.Get(ctx)
}

// SetConfig validates and persists full stage config.
func (s *Service) SetConfig(ctx context.Context, cfg domain.StageConfig) error {
	if s.Repo == nil {
		return errors.New("repository is nil")
	}
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("validate: %w", err)
	}
	return s.Repo.Save(ctx, cfg)
}

// TestConnection loads config and runs the prober on the connection portion.
func (s *Service) TestConnection(ctx context.Context) error {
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
