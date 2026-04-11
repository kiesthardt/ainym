package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/kiesthardt/ainym/backend/internal/ners"
	"github.com/kiesthardt/ainym/backend/internal/upstream/domain"
)

func buildNERSText(system string, messages []ChatMessage) string {
	var b strings.Builder
	if system != "" {
		b.WriteString(system)
		b.WriteString("\n\n")
	}
	for _, m := range messages {
		if m.Role == "system" {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		_, _ = fmt.Fprintf(&b, "%s: %s", strings.TrimSpace(m.Role), strings.TrimSpace(m.Content))
	}
	return strings.TrimSpace(b.String())
}

func completeNERS(ctx context.Context, httpClient *http.Client, conn domain.UpstreamConfig, model, system string, messages []ChatMessage) (assistant string, reqJSON []byte, respJSON []byte, err error) {
	text := buildNERSText(system, messages)
	if text == "" {
		return "", nil, nil, fmt.Errorf("ners: empty text")
	}

	client, err := ners.NewClient(conn.BaseURL, httpClient)
	if err != nil {
		return "", nil, nil, err
	}

	reqBody := ners.AnonymizeRequest{Text: text, Model: model}
	reqJSON, err = json.Marshal(reqBody)
	if err != nil {
		return "", nil, nil, err
	}

	reqCtx := ctx
	cancel := func() {}
	if conn.Timeout > 0 {
		reqCtx, cancel = context.WithTimeout(ctx, conn.Timeout)
	}
	defer cancel()

	resp, err := client.Anonymize(reqCtx, text, model)
	if err != nil {
		return "", reqJSON, nil, fmt.Errorf("ners: %w", err)
	}
	respJSON, err = json.Marshal(resp)
	if err != nil {
		return "", reqJSON, nil, err
	}
	assistant = strings.TrimSpace(resp.AnonymizedText)
	return assistant, reqJSON, respJSON, nil
}
