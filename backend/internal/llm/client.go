package llm

import (
	"context"
	"fmt"
	"net/http"

	"github.com/kiesthardt/ainym/backend/internal/upstream/domain"
)

// Client performs non-streaming chat completions for pipeline stages.
type Client struct {
	HTTP *http.Client
}

// NewClient returns a client with a default net/http.Client.
func NewClient() *Client {
	return &Client{HTTP: &http.Client{}}
}

func (c *Client) http() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}

// Complete calls the configured provider and returns assistant text plus JSON bodies for auditing.
func (c *Client) Complete(ctx context.Context, stage domain.StageConfig, system string, messages []ChatMessage) (assistant string, requestJSON []byte, responseJSON []byte, err error) {
	conn := stage.Conn
	conn.Normalize()
	if err := conn.Validate(); err != nil {
		return "", nil, nil, fmt.Errorf("connection: %w", err)
	}

	model := stage.ResolvedModel()

	switch conn.Provider {
	case domain.ProviderPassthrough:
		a, req, resp, err := passthroughBodies(system, messages)
		return a, req, resp, err

	case domain.ProviderOpenAI, domain.ProviderOpenAICompatible:
		return completeOpenAI(ctx, c.http(), conn, model, system, messages)

	case domain.ProviderAnthropic:
		return completeAnthropic(ctx, c.http(), conn, model, system, messages)

	default:
		return "", nil, nil, fmt.Errorf("unsupported provider %q", conn.Provider)
	}
}
