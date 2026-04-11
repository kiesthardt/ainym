package domain

import (
	"strings"
	"testing"
	"time"
)

func TestNormalizeDefaultsOpenAI(t *testing.T) {
	c := UpstreamConfig{Provider: ProviderOpenAI}
	c.Normalize()
	if c.BaseURL != "https://api.openai.com/v1" {
		t.Fatalf("base URL = %q", c.BaseURL)
	}
	if c.Timeout != defaultTimeout {
		t.Fatalf("timeout = %v", c.Timeout)
	}
}

func TestNormalizeDefaultsAnthropic(t *testing.T) {
	c := UpstreamConfig{Provider: ProviderAnthropic}
	c.Normalize()
	if c.BaseURL != "https://api.anthropic.com/v1" {
		t.Fatalf("base URL = %q", c.BaseURL)
	}
}

func TestValidateOpenAICompatibleRequiresBaseURL(t *testing.T) {
	c := UpstreamConfig{Provider: ProviderOpenAICompatible, Timeout: 30 * time.Second}
	c.Normalize()
	if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "base URL") {
		t.Fatalf("want missing base URL error, got %v", err)
	}
}

func TestValidateInvalidURL(t *testing.T) {
	c := UpstreamConfig{
		Provider: ProviderOpenAICompatible,
		BaseURL:  "not-a-url",
		Timeout:  30 * time.Second,
	}
	c.Normalize()
	if err := c.Validate(); err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateTimeoutBounds(t *testing.T) {
	c := UpstreamConfig{
		Provider: ProviderOpenAI,
		Timeout:  0,
	}
	c.Normalize()
	if err := c.Validate(); err != nil {
		t.Fatalf("normalize should set default timeout: %v", err)
	}

	c.Timeout = 1 * time.Millisecond
	if err := c.Validate(); err == nil {
		t.Fatal("expected timeout error")
	}
}

func TestValidateUnknownProvider(t *testing.T) {
	c := UpstreamConfig{Provider: "other", Timeout: 30 * time.Second}
	c.Normalize()
	if err := c.Validate(); err == nil {
		t.Fatal("expected error")
	}
}

func TestPassthroughAllowsEmptyBaseURL(t *testing.T) {
	c := UpstreamConfig{Provider: ProviderPassthrough, Timeout: 30 * time.Second}
	c.Normalize()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if c.BaseURL != "" {
		t.Fatalf("base URL = %q", c.BaseURL)
	}
}

func TestPassthroughAllowsHTTPSBaseURLWhenSet(t *testing.T) {
	c := UpstreamConfig{Provider: ProviderPassthrough, BaseURL: "https://x.example/v1", Timeout: 30 * time.Second}
	c.Normalize()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestValidateNERSRequiresBaseURL(t *testing.T) {
	c := UpstreamConfig{Provider: ProviderNers, Timeout: 30 * time.Second}
	c.Normalize()
	if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "base URL") {
		t.Fatalf("want missing base URL error, got %v", err)
	}
}

func TestValidateNERSAcceptsBaseURL(t *testing.T) {
	c := UpstreamConfig{Provider: ProviderNers, BaseURL: "http://127.0.0.1:8000", Timeout: 30 * time.Second}
	c.Normalize()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestStageValidateNERSRequiresModel(t *testing.T) {
	s := StageConfig{
		Conn: UpstreamConfig{
			Provider: ProviderNers,
			BaseURL:  "http://127.0.0.1:8000",
			Timeout:  30 * time.Second,
		},
		Model: "",
	}
	s.Normalize()
	if err := s.Validate(); err == nil || !strings.Contains(err.Error(), "model") {
		t.Fatalf("want missing model error, got %v", err)
	}
}

func TestStageValidateNERSOK(t *testing.T) {
	s := StageConfig{
		Conn: UpstreamConfig{
			Provider: ProviderNers,
			BaseURL:  "http://127.0.0.1:8000",
			Timeout:  30 * time.Second,
		},
		Model: "dslim/bert-base-NER",
	}
	s.Normalize()
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
}
