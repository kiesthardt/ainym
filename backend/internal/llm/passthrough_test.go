package llm

import "testing"

func TestPassthroughEcho(t *testing.T) {
	msgs := []ChatMessage{{Role: "user", Content: "hi"}}
	a, req, resp, err := passthroughBodies("sys", msgs)
	if err != nil {
		t.Fatal(err)
	}
	if a == "" {
		t.Fatal("empty assistant")
	}
	if len(req) == 0 || len(resp) == 0 {
		t.Fatal("missing bodies")
	}
}
