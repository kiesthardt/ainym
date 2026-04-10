package llm

// ChatMessage is a single role/content pair (OpenAI-style roles: system is passed separately).
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
