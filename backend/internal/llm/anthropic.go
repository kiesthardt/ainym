package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/kiesthardt/ainym/backend/internal/upstream/domain"
)

type anthropicRequest struct {
	Model     string       `json:"model"`
	MaxTokens int          `json:"max_tokens"`
	System    string       `json:"system,omitempty"`
	Messages  []anthropicMsg `json:"messages"`
}

type anthropicMsg struct {
	Role    string          `json:"role"`
	Content []anthropicPart `json:"content"`
}

type anthropicPart struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type anthropicResponse struct {
	Content []anthropicPart `json:"content"`
	Error   *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func completeAnthropic(ctx context.Context, client *http.Client, conn domain.UpstreamConfig, model, system string, messages []ChatMessage) (assistant string, reqJSON []byte, respJSON []byte, err error) {
	base := strings.TrimRight(conn.BaseURL, "/")
	url := base + "/messages"

	var anthMsgs []anthropicMsg
	for _, m := range messages {
		if m.Role != "user" && m.Role != "assistant" {
			continue
		}
		anthMsgs = append(anthMsgs, anthropicMsg{
			Role: m.Role,
			Content: []anthropicPart{
				{Type: "text", Text: m.Content},
			},
		})
	}

	body := anthropicRequest{
		Model:     model,
		MaxTokens: 4096,
		System:    system,
		Messages:  anthMsgs,
	}
	reqJSON, err = json.Marshal(body)
	if err != nil {
		return "", nil, nil, err
	}

	reqCtx := ctx
	cancel := func() {}
	if conn.Timeout > 0 {
		reqCtx, cancel = context.WithTimeout(ctx, conn.Timeout)
	}
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, url, bytes.NewReader(reqJSON))
	if err != nil {
		return "", reqJSON, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("anthropic-version", "2023-06-01")
	if conn.APIKey != "" {
		req.Header.Set("x-api-key", conn.APIKey)
	}

	res, err := client.Do(req)
	if err != nil {
		return "", reqJSON, nil, fmt.Errorf("anthropic request: %w", err)
	}
	defer res.Body.Close()
	respBytes, err := io.ReadAll(res.Body)
	if err != nil {
		return "", reqJSON, respBytes, err
	}

	var parsed anthropicResponse
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", reqJSON, respBytes, fmt.Errorf("decode response: %w", err)
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return "", reqJSON, respBytes, fmt.Errorf("anthropic error: %s", parsed.Error.Message)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", reqJSON, respBytes, fmt.Errorf("anthropic status %d", res.StatusCode)
	}
	var parts []string
	for _, c := range parsed.Content {
		if c.Type == "text" {
			parts = append(parts, c.Text)
		}
	}
	assistant = strings.TrimSpace(strings.Join(parts, ""))
	if assistant == "" {
		return "", reqJSON, respBytes, fmt.Errorf("anthropic: empty assistant content")
	}
	return assistant, reqJSON, respBytes, nil
}
