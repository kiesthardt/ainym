package ners

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Request/response types mirror the ners HTTP API (JSON field names).

type AnonymizeRequest struct {
	Text  string `json:"text"`
	Model string `json:"model"`
}

type Substitution struct {
	EntityType  string `json:"entity_type"`
	Start       int    `json:"start"`
	End         int    `json:"end"`
	Original    string `json:"original"`
	Replacement string `json:"replacement"`
	Label       string `json:"label,omitempty"`
}

type AnonymizeResponse struct {
	AnonymizedText  string         `json:"anonymized_text"`
	Substitutions   []Substitution `json:"substitutions"`
}

type ModelCacheConfigRequest struct {
	MaxLoadedModels int `json:"max_loaded_models"`
}

type ModelCacheConfigResponse struct {
	MaxLoadedModels int      `json:"max_loaded_models"`
	LoadedModels    []string `json:"loaded_models"`
}

// Client calls the ners Python service over HTTP.
type Client struct {
	baseURL string
	http    *http.Client
}

// NewClient returns a client for ners at baseURL (e.g. http://ners:8000). No trailing slash.
func NewClient(baseURL string, httpClient *http.Client) (*Client, error) {
	u := strings.TrimSpace(baseURL)
	if u == "" {
		return nil, fmt.Errorf("ners: empty base URL")
	}
	p, err := url.Parse(u)
	if err != nil || p.Scheme == "" || p.Host == "" {
		return nil, fmt.Errorf("ners: invalid base URL %q", baseURL)
	}
	p.Path = strings.TrimSuffix(p.Path, "/")
	p.RawQuery = ""
	p.Fragment = ""
	normalized := p.String()
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 120 * time.Second}
	}
	return &Client{baseURL: normalized, http: httpClient}, nil
}

func (c *Client) postJSON(ctx context.Context, path string, body any, out any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	return c.do(req, out)
}

func (c *Client) putJSON(ctx context.Context, path string, body any, out any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, c.baseURL+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	return c.do(req, out)
}

func (c *Client) do(req *http.Request, out any) error {
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("ners: %s %s: %s", req.Method, req.URL.Path, strings.TrimSpace(string(b)))
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(b, out); err != nil {
		return fmt.Errorf("ners: decode response: %w", err)
	}
	return nil
}

// Anonymize runs NER on text using the given Hugging Face model id.
func (c *Client) Anonymize(ctx context.Context, text, model string) (AnonymizeResponse, error) {
	var resp AnonymizeResponse
	err := c.postJSON(ctx, "/v1/anonymize", AnonymizeRequest{Text: text, Model: model}, &resp)
	return resp, err
}

// SetModelCacheMax sets the ners in-process LRU cap; returns ids still loaded.
func (c *Client) SetModelCacheMax(ctx context.Context, max int) (ModelCacheConfigResponse, error) {
	var resp ModelCacheConfigResponse
	err := c.putJSON(ctx, "/v1/config/model-cache", ModelCacheConfigRequest{MaxLoadedModels: max}, &resp)
	return resp, err
}
