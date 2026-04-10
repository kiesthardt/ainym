package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/kiesthardt/ainym/backend/internal/llm"
	"github.com/kiesthardt/ainym/backend/internal/pipeline"
	"github.com/kiesthardt/ainym/backend/internal/upstream/adapters/httpprobe"
	"github.com/kiesthardt/ainym/backend/internal/upstream/adapters/memory"
	"github.com/kiesthardt/ainym/backend/internal/upstream/app"
	"github.com/kiesthardt/ainym/backend/internal/upstream/domain"
)

func newTestChatMux(h *Handler) http.Handler {
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		RegisterRoutes(r, h)
	})
	return r
}

func TestPostChatPassthroughChain(t *testing.T) {
	st := memory.NewStore()
	cfg := domain.DefaultProxyStage()
	_ = st.SaveExternal(context.Background(), cfg)
	_ = st.SaveProxy(context.Background(), cfg)
	upstreamSvc := &app.Service{Repo: memory.ExternalRepo{S: st}, Prober: httpprobe.New()}
	proxySvc := &app.ProxyService{Repo: memory.ProxyRepo{S: st}, Prober: httpprobe.New()}
	audit := pipeline.NewAuditLog(50)
	h := &Handler{
		Upstream: upstreamSvc,
		Proxy:    proxySvc,
		Audit:    audit,
		LLM:      llm.NewClient(),
	}
	s := httptest.NewServer(newTestChatMux(h))
	t.Cleanup(s.Close)

	body := map[string]any{
		"messages": []map[string]string{{"role": "user", "content": "hello"}},
	}
	raw, _ := json.Marshal(body)
	res, err := http.Post(s.URL+"/api/v1/chat", "application/json", bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	var out pipeline.ChatResponse
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.ProxyOutput == "" || out.Content == "" {
		t.Fatalf("empty output: proxy=%q final=%q", out.ProxyOutput, out.Content)
	}

	ares, err := http.Get(s.URL + "/api/v1/audit?stage=all&limit=10")
	if err != nil {
		t.Fatal(err)
	}
	defer ares.Body.Close()
	if ares.StatusCode != http.StatusOK {
		t.Fatalf("audit status %d", ares.StatusCode)
	}
	var alist pipeline.AuditListResponse
	if err := json.NewDecoder(ares.Body).Decode(&alist); err != nil {
		t.Fatal(err)
	}
	if len(alist.Entries) < 2 {
		t.Fatalf("want 2 audit entries, got %d", len(alist.Entries))
	}
}

func TestPostChatMockOpenAI(t *testing.T) {
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("path %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"content": "mock-reply"}},
			},
		})
	}))
	t.Cleanup(mock.Close)

	st := memory.NewStore()
	_ = st.SaveExternal(context.Background(), domain.StageConfig{
		Conn: domain.UpstreamConfig{
			Provider: domain.ProviderOpenAICompatible,
			BaseURL:  mock.URL + "/v1",
			Timeout:  domain.DefaultConfig().Timeout,
		},
	})
	_ = st.SaveProxy(context.Background(), domain.StageConfig{
		Conn: domain.UpstreamConfig{
			Provider: domain.ProviderOpenAICompatible,
			BaseURL:  mock.URL + "/v1",
			Timeout:  domain.DefaultConfig().Timeout,
		},
	})

	upstreamSvc := &app.Service{Repo: memory.ExternalRepo{S: st}, Prober: httpprobe.New()}
	proxySvc := &app.ProxyService{Repo: memory.ProxyRepo{S: st}, Prober: httpprobe.New()}
	h := &Handler{
		Upstream: upstreamSvc,
		Proxy:    proxySvc,
		Audit:    pipeline.NewAuditLog(10),
		LLM:      &llm.Client{HTTP: mock.Client()},
	}
	s := httptest.NewServer(newTestChatMux(h))
	t.Cleanup(s.Close)

	body := map[string]any{
		"messages": []map[string]string{{"role": "user", "content": "x"}},
	}
	raw, _ := json.Marshal(body)
	res, err := http.Post(s.URL+"/api/v1/chat", "application/json", bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	var out pipeline.ChatResponse
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.ProxyOutput != "mock-reply" || out.Content != "mock-reply" {
		t.Fatalf("proxy=%q final=%q", out.ProxyOutput, out.Content)
	}
}
