package domain

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// ProviderKind identifies which upstream wire format and defaults apply.
type ProviderKind string

const (
	ProviderOpenAI           ProviderKind = "openai"
	ProviderOpenAICompatible ProviderKind = "openai_compatible"
	ProviderAnthropic        ProviderKind = "anthropic"
	ProviderPassthrough      ProviderKind = "passthrough"
	ProviderNers             ProviderKind = "ners"
)

const (
	defaultTimeout = 60 * time.Second
	minTimeout     = 1 * time.Second
	maxTimeout     = 600 * time.Second
)

var (
	ErrInvalidProvider = errors.New("invalid provider")
	ErrInvalidBaseURL  = errors.New("invalid base URL")
	ErrMissingBaseURL  = errors.New("base URL is required for this provider")
	ErrMissingModel    = errors.New("model is required for NERS")
	ErrInvalidTimeout  = errors.New("timeout out of range")
)

// UpstreamConfig is the full persisted upstream connection state (in-memory v1).
type UpstreamConfig struct {
	Provider ProviderKind
	BaseURL  string
	Timeout  time.Duration
	APIKey   string
}

// Normalize applies defaults and trims. Does not validate.
func (c *UpstreamConfig) Normalize() {
	c.Provider = ProviderKind(strings.TrimSpace(string(c.Provider)))
	c.BaseURL = strings.TrimSpace(c.BaseURL)
	c.BaseURL = strings.TrimRight(c.BaseURL, "/")

	switch c.Provider {
	case ProviderPassthrough:
		// No remote URL.
	case ProviderOpenAI:
		if c.BaseURL == "" {
			c.BaseURL = "https://api.openai.com/v1"
		}
	case ProviderAnthropic:
		if c.BaseURL == "" {
			c.BaseURL = "https://api.anthropic.com/v1"
		}
	}

	if c.Timeout <= 0 {
		c.Timeout = defaultTimeout
	}
}

// Validate checks semantic constraints after Normalize.
func (c *UpstreamConfig) Validate() error {
	switch c.Provider {
	case ProviderOpenAI, ProviderOpenAICompatible, ProviderAnthropic, ProviderPassthrough, ProviderNers:
	default:
		if c.Provider == "" {
			return fmt.Errorf("%w: empty", ErrInvalidProvider)
		}
		return fmt.Errorf("%w: %q", ErrInvalidProvider, c.Provider)
	}

	if (c.Provider == ProviderOpenAICompatible || c.Provider == ProviderNers) && c.BaseURL == "" {
		return ErrMissingBaseURL
	}

	if c.BaseURL != "" {
		u, err := url.Parse(c.BaseURL)
		if err != nil || u.Scheme == "" || u.Host == "" {
			return fmt.Errorf("%w: %q", ErrInvalidBaseURL, c.BaseURL)
		}
		if u.Scheme != "http" && u.Scheme != "https" {
			return fmt.Errorf("%w: scheme must be http or https", ErrInvalidBaseURL)
		}
	}

	if c.Timeout < minTimeout || c.Timeout > maxTimeout {
		return fmt.Errorf("%w: must be between %s and %s", ErrInvalidTimeout, minTimeout, maxTimeout)
	}

	return nil
}

// DefaultConfig is the initial upstream config when nothing was saved yet.
func DefaultConfig() UpstreamConfig {
	c := UpstreamConfig{
		Provider: ProviderOpenAI,
		Timeout:  defaultTimeout,
	}
	c.Normalize()
	return c
}
