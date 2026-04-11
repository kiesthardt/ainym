package ners

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewClient_emptyURL(t *testing.T) {
	_, err := NewClient("", nil)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestClient_Anonymize(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/anonymize" || r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(AnonymizeResponse{
			AnonymizedText: "[PERSON_1]",
			Substitutions: []Substitution{
				{EntityType: "PERSON", Start: 0, End: 5, Original: "Alice", Replacement: "[PERSON_1]"},
			},
		})
	}))
	t.Cleanup(srv.Close)

	c, err := NewClient(srv.URL, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	out, err := c.Anonymize(context.Background(), "Alice", "x/y")
	if err != nil {
		t.Fatal(err)
	}
	if out.AnonymizedText != "[PERSON_1]" || len(out.Substitutions) != 1 {
		t.Fatalf("unexpected %+v", out)
	}
}

func TestClient_SetModelCacheMax(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/config/model-cache" || r.Method != http.MethodPut {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(ModelCacheConfigResponse{
			MaxLoadedModels: 1,
			LoadedModels:    []string{"a"},
		})
	}))
	t.Cleanup(srv.Close)

	c, err := NewClient(srv.URL, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	out, err := c.SetModelCacheMax(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if out.MaxLoadedModels != 1 || len(out.LoadedModels) != 1 {
		t.Fatalf("unexpected %+v", out)
	}
}
