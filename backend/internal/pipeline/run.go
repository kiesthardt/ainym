package pipeline

import (
	"context"
	"fmt"

	"github.com/kiesthardt/ainym/backend/internal/llm"
	"github.com/kiesthardt/ainym/backend/internal/upstream/domain"
)

// SanitizedUserPrefix is prepended to proxy output for the external stage user message.
const SanitizedUserPrefix = "Sanitized user message:\n"

// RunChat executes proxy then external LLM calls and records audit entries.
func RunChat(ctx context.Context, client *llm.Client, proxyStage, externalStage domain.StageConfig, messages []llm.ChatMessage, audit *AuditLog) (proxyOutput, final string, err error) {
	proxyStage.Normalize()
	externalStage.Normalize()

	sysProxy := proxyStage.ResolvedSystemPrompt(true)
	proxyOut, pReq, pResp, err := client.Complete(ctx, proxyStage, sysProxy, messages)
	pErr := ""
	if err != nil {
		pErr = err.Error()
	}
	if audit != nil {
		audit.Append(StageProxy, pReq, pResp, pErr)
	}
	if err != nil {
		return "", "", fmt.Errorf("proxy stage: %w", err)
	}

	extMessages := []llm.ChatMessage{
		{Role: "user", Content: SanitizedUserPrefix + proxyOut},
	}
	sysExt := externalStage.ResolvedSystemPrompt(false)
	finalOut, eReq, eResp, err := client.Complete(ctx, externalStage, sysExt, extMessages)
	eErr := ""
	if err != nil {
		eErr = err.Error()
	}
	if audit != nil {
		audit.Append(StageExternal, eReq, eResp, eErr)
	}
	if err != nil {
		return proxyOut, "", fmt.Errorf("external stage: %w", err)
	}

	return proxyOut, finalOut, nil
}

// ChatRequest is the JSON body for POST /chat.
type ChatRequest struct {
	Messages []llm.ChatMessage `json:"messages"`
}

// ChatResponse is the JSON body for a successful POST /chat.
type ChatResponse struct {
	ProxyOutput string `json:"proxyOutput"`
	Content     string `json:"content"`
}

// AuditListResponse wraps entries for GET /audit.
type AuditListResponse struct {
	Entries []AuditEntry `json:"entries"`
}
