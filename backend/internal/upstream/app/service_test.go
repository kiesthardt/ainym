package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/kiesthardt/ainym/backend/internal/upstream/domain"
)

type fakeRepo struct {
	cfg     domain.StageConfig
	getErr  error
	saveErr error
}

func (f *fakeRepo) Get(context.Context) (domain.StageConfig, error) {
	if f.getErr != nil {
		return domain.StageConfig{}, f.getErr
	}
	return f.cfg, nil
}

func (f *fakeRepo) Save(context.Context, domain.StageConfig) error {
	return f.saveErr
}

func TestSetConfigRejectsInvalidDomain(t *testing.T) {
	svc := &Service{Repo: &fakeRepo{}}
	bad := domain.StageConfig{
		Conn: domain.UpstreamConfig{
			Provider: "nope",
			Timeout:  30 * time.Second,
		},
	}
	bad.Normalize()
	err := svc.SetConfig(context.Background(), bad)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestTestConnectionUsesProber(t *testing.T) {
	called := false
	repo := &fakeRepo{cfg: domain.DefaultExternalStage()}
	svc := &Service{Repo: repo, Prober: proberFunc(func(ctx context.Context, cfg domain.UpstreamConfig) error {
		called = true
		return nil
	})}

	if err := svc.TestConnection(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("prober not called")
	}
}

type proberFunc func(context.Context, domain.UpstreamConfig) error

func (f proberFunc) Probe(ctx context.Context, cfg domain.UpstreamConfig) error {
	return f(ctx, cfg)
}

func TestTestConnectionPropagatesProbeError(t *testing.T) {
	want := errors.New("unreachable")
	svc := &Service{
		Repo:   &fakeRepo{cfg: domain.DefaultExternalStage()},
		Prober: proberFunc(func(context.Context, domain.UpstreamConfig) error { return want }),
	}
	err := svc.TestConnection(context.Background())
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
}
