package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mozaru/mede-cli/internal/shared"
)

func TestHttpLlmAnthropicGeminiOllamaAndVault(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Header.Get("x-api-key") != "":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"content": []map[string]string{{"text": "anthropic-ok"}},
			})
		case strings.Contains(r.URL.Path, "api/chat"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"message": map[string]string{"content": "ollama-ok"},
			})
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"candidates": []any{
					map[string]any{
						"content": map[string]any{
							"parts": []any{map[string]string{"text": "gemini-ok"}},
						},
					},
				},
			})
		}
	}))
	defer srv.Close()

	t.Setenv("ANTHROPIC_API_KEY", "ant-vault-key")
	t.Setenv("GEMINI_API_KEY", "gem-vault-key")

	client := NewHttpLlmClient()
	ctx := context.Background()

	cfgAnt := shared.DefaultMedeConfig()
	cfgAnt.Llm.Auth = "apiKey"
	cfgAnt.Llm.Provider = "anthropic"
	cfgAnt.Llm.Model = "claude-3-5-sonnet"
	cfgAnt.Llm.ApiKeyEnv = "ANTHROPIC_API_KEY"
	cfgAnt.Llm.Endpoint = srv.URL + "/v1/messages"
	out, err := client.Complete(ctx, cfgAnt, "GENERATE_MEETING", "sys", "usr")
	if err != nil || out != "anthropic-ok" {
		t.Fatalf("anthropic failed: out=%q err=%v", out, err)
	}

	cfgGem := shared.DefaultMedeConfig()
	cfgGem.Llm.Auth = "apiKey"
	cfgGem.Llm.Provider = "gemini"
	cfgGem.Llm.Model = "gemini-2.5-flash"
	cfgGem.Llm.ApiKeyEnv = "GEMINI_API_KEY"
	cfgGem.Llm.Endpoint = srv.URL + "/v1beta/models/gemini-2.5-flash:generateContent"
	out, err = client.Complete(ctx, cfgGem, "GENERATE_MEETING", "sys", "usr")
	if err != nil || out != "gemini-ok" {
		t.Fatalf("gemini failed: out=%q err=%v", out, err)
	}

	cfgOll := shared.DefaultMedeConfig()
	cfgOll.Llm.Auth = "apiKey"
	cfgOll.Llm.Provider = "ollama"
	cfgOll.Llm.Model = "llama3"
	cfgOll.Llm.Endpoint = srv.URL + "/api/chat"
	out, err = client.Complete(ctx, cfgOll, "GENERATE_MEETING", "sys", "usr")
	if err != nil || out != "ollama-ok" {
		t.Fatalf("ollama failed: out=%q err=%v", out, err)
	}

	// Unsupported provider & missing credential
	cfgBad := shared.DefaultMedeConfig()
	cfgBad.Llm.Auth = "apiKey"
	cfgBad.Llm.Provider = "unknown-prov"
	if _, err := client.Complete(ctx, cfgBad, "GENERATE_MEETING", "sys", "usr"); err == nil {
		t.Fatal("expected error for unknown provider")
	}
}
