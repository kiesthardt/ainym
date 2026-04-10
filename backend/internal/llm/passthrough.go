package llm

import (
	"encoding/json"
	"strings"
)

func passthroughEcho(system string, messages []ChatMessage) string {
	var b strings.Builder
	if system != "" {
		b.WriteString("system: ")
		b.WriteString(system)
		b.WriteString("\n")
	}
	for _, m := range messages {
		b.WriteString(m.Role)
		b.WriteString(": ")
		b.WriteString(m.Content)
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String())
}

func passthroughBodies(system string, messages []ChatMessage) (assistant string, req []byte, resp []byte, err error) {
	reqObj := map[string]any{
		"provider": "passthrough",
		"system":   system,
		"messages": messages,
	}
	req, err = json.Marshal(reqObj)
	if err != nil {
		return "", nil, nil, err
	}
	assistant = passthroughEcho(system, messages)
	respObj := map[string]any{
		"assistant": assistant,
	}
	resp, err = json.Marshal(respObj)
	return assistant, req, resp, err
}
