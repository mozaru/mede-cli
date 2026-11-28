package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mozaru/mede-cli/internal/domain/entities"
	"github.com/mozaru/mede-cli/internal/shared"
)

func TestHttpLlmProvidersAndSecretVault(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/chat/completions":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []map[string]any{{"message": map[string]string{"content": "ok-openai"}}},
			})
		case "/messages":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"content": []map[string]string{{"text": "ok-anthropic"}},
			})
		case "/api/chat":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"message": map[string]string{"content": "ok-ollama"},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	t.Setenv("TEST_API_KEY", "secret-123")
	client := NewHttpLlmClient()

	for _, tc := range []struct {
		provider string
		expected string
	}{
		{"openai", "ok-openai"},
		{"anthropic", "ok-anthropic"},
		{"ollama", "ok-ollama"},
	} {
		cfg := shared.DefaultMedeConfig()
		cfg.Llm = entities.MedeLlmConfig{
			Provider:  tc.provider,
			Model:     "test-model",
			Endpoint:  srv.URL,
			ApiKeyEnv: "TEST_API_KEY",
			Auth:      "apiKey",
		}
		got, err := client.Complete(context.Background(), cfg, "", "sys", "usr")
		if err != nil || got != tc.expected {
			t.Fatalf("%s failed: got=%q err=%v", tc.provider, got, err)
		}
	}

	vaultPath := t.TempDir() + "/keys.json"
	v, err := shared.NewSecretVault(vaultPath)
	if err != nil {
		t.Fatalf("NewSecretVault: %v", err)
	}
	if err := v.Set("openrouter", "tok-abc"); err != nil {
		t.Fatalf("vault Set: %v", err)
	}
	gotTok, err := v.Get("openrouter")
	if err != nil || gotTok != "tok-abc" {
		t.Fatalf("vault Get: got=%q err=%v", gotTok, err)
	}
}
