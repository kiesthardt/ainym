package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/kiesthardt/ainym/backend/internal/upstream/domain"
)

func TestCompleteNERS(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/anonymize" || r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		b, _ := io.ReadAll(r.Body)
		var req struct {
			Text  string `json:"text"`
			Model string `json:"model"`
		}
		if err := json.Unmarshal(b, &req); err != nil {
			t.Fatal(err)
		}
		if req.Model != "m" {
			t.Fatalf("model %q", req.Model)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"anonymized_text": "redacted",
			"substitutions": []any{},
		})
	}))
	defer ts.Close()

	stage := domain.StageConfig{
		Conn: domain.UpstreamConfig{
			Provider: domain.ProviderNers,
			BaseURL:  ts.URL,
			Timeout:  5 * time.Second,
		},
		Model: "m",
	}
	stage.Normalize()

	assistant, reqJ, respJ, err := NewClient().Complete(context.Background(), stage, "sys", []ChatMessage{
		{Role: "user", Content: "hello"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if assistant != "redacted" {
		t.Fatalf("assistant %q", assistant)
	}
	if len(reqJ) == 0 || len(respJ) == 0 {
		t.Fatal("expected audit JSON bodies")
	}
}
