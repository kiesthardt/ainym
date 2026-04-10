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

type openAIRequest struct {
	Model    string        `json:"model"`
	Messages []openAIMsg   `json:"messages"`
}

type openAIMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openAIResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func completeOpenAI(ctx context.Context, client *http.Client, conn domain.UpstreamConfig, model, system string, messages []ChatMessage) (assistant string, reqJSON []byte, respJSON []byte, err error) {
	base := strings.TrimRight(conn.BaseURL, "/")
	url := base + "/chat/completions"

	oaMsgs := make([]openAIMsg, 0, len(messages)+1)
	if system != "" {
		oaMsgs = append(oaMsgs, openAIMsg{Role: "system", Content: system})
	}
	for _, m := range messages {
		if m.Role == "system" {
			continue
		}
		oaMsgs = append(oaMsgs, openAIMsg{Role: m.Role, Content: m.Content})
	}

	body := openAIRequest{Model: model, Messages: oaMsgs}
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
	if conn.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+conn.APIKey)
	}

	res, err := client.Do(req)
	if err != nil {
		return "", reqJSON, nil, fmt.Errorf("openai request: %w", err)
	}
	defer res.Body.Close()
	respBytes, err := io.ReadAll(res.Body)
	if err != nil {
		return "", reqJSON, respBytes, err
	}

	var parsed openAIResponse
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", reqJSON, respBytes, fmt.Errorf("decode response: %w", err)
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return "", reqJSON, respBytes, fmt.Errorf("openai error: %s", parsed.Error.Message)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", reqJSON, respBytes, fmt.Errorf("openai status %d", res.StatusCode)
	}
	if len(parsed.Choices) == 0 {
		return "", reqJSON, respBytes, fmt.Errorf("openai: empty choices")
	}
	assistant = strings.TrimSpace(parsed.Choices[0].Message.Content)
	if assistant == "" {
		return "", reqJSON, respBytes, fmt.Errorf("openai: empty assistant content")
	}
	return assistant, reqJSON, respBytes, nil
}
