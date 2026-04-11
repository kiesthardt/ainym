package domain

import "strings"

// DefaultProxySystemPrompt is used when the proxy stage has an empty systemPrompt.
// It instructs the model to replace sensitive values with stable placeholders.
const DefaultProxySystemPrompt = `You are a privacy preprocessor for downstream LLM calls.

Your job: rewrite the conversation so sensitive information is replaced with consistent, obvious placeholders.

Rules:
- Use the same placeholder for the same real value within this response (e.g. always <EMAIL_1> for one email).
- Cover secrets, credentials, API keys, tokens, government IDs, financial account numbers, health identifiers, and similar.
- Keep meaning and structure clear; do not refuse or moralize—only redact/replace.
- Output only the rewritten text that should be treated as the sanitized user message for the next model (no preamble).`

// StageConfig is connection settings plus optional model and system prompt for one pipeline stage.
type StageConfig struct {
	Conn           UpstreamConfig
	SystemPrompt   string
	Model          string
}

// Normalize trims and normalizes the embedded connection.
func (s *StageConfig) Normalize() {
	s.Conn.Normalize()
	s.SystemPrompt = strings.TrimSpace(s.SystemPrompt)
	s.Model = strings.TrimSpace(s.Model)
}

// Validate checks the connection and stage-specific rules (e.g. NERS model).
func (s *StageConfig) Validate() error {
	if err := s.Conn.Validate(); err != nil {
		return err
	}
	if s.Conn.Provider == ProviderNers {
		if strings.TrimSpace(s.Model) == "" {
			return ErrMissingModel
		}
	}
	return nil
}

// ResolvedSystemPrompt returns the effective system prompt. For the proxy stage, empty stored
// prompt falls back to DefaultProxySystemPrompt. External stage allows empty.
func (s *StageConfig) ResolvedSystemPrompt(forProxy bool) string {
	if s.SystemPrompt != "" {
		return s.SystemPrompt
	}
	if forProxy {
		return DefaultProxySystemPrompt
	}
	return ""
}

// DefaultModelForProvider picks a model when the client left Model empty.
func DefaultModelForProvider(p ProviderKind) string {
	switch p {
	case ProviderAnthropic:
		return "claude-3-5-sonnet-20241022"
	case ProviderPassthrough, ProviderNers:
		return ""
	case ProviderOpenAI, ProviderOpenAICompatible:
		return "gpt-4o-mini"
	default:
		return "gpt-4o-mini"
	}
}

// ResolvedModel returns Model or a provider default (empty for passthrough).
func (s *StageConfig) ResolvedModel() string {
	if s.Model != "" {
		return s.Model
	}
	return DefaultModelForProvider(s.Conn.Provider)
}

// DefaultExternalStage is the initial external (upstream) stage before any save.
func DefaultExternalStage() StageConfig {
	c := StageConfig{Conn: DefaultConfig()}
	c.Normalize()
	return c
}

// DefaultProxyStage defaults to passthrough for safe local testing.
func DefaultProxyStage() StageConfig {
	c := StageConfig{
		Conn: UpstreamConfig{
			Provider: ProviderPassthrough,
			Timeout:  defaultTimeout,
		},
	}
	c.Normalize()
	return c
}
