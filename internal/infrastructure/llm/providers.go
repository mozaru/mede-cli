package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/mozaru/mede-cli/internal/domain/entities"
	"github.com/mozaru/mede-cli/internal/shared"
)

type HttpLlmClient struct {
	httpClient *http.Client
	vault      *shared.SecretVault
}

func NewHttpLlmClient() *HttpLlmClient {
	vault, _ := shared.NewSecretVault("")
	return &HttpLlmClient{
		httpClient: &http.Client{Timeout: 180 * time.Second},
		vault:      vault,
	}
}

func (c *HttpLlmClient) ResolveCredential(prof entities.MedeLlmProfileConfig) (string, error) {
	auth := strings.ToLower(strings.TrimSpace(prof.Auth))
	switch auth {
	case "agent":
		return "", fmt.Errorf("modo agent ativo (sem API Key)")
	case "oauth":
		if c.vault != nil {
			tok, err := c.vault.Get(prof.Provider)
			if err == nil && tok != "" {
				return tok, nil
			}
		}
		return "", fmt.Errorf("token OAuth não encontrado para %s (execute 'mede-cli llm login')", prof.Provider)
	case "adc":
		out, err := exec.Command("gcloud", "auth", "application-default", "print-access-token").Output()
		if err != nil {
			return "", fmt.Errorf("falha ao obter credencial ADC via gcloud: %w", err)
		}
		return strings.TrimSpace(string(out)), nil
	default:
		if strings.EqualFold(prof.Provider, "ollama") {
			return "ollama", nil
		}
		if prof.ApiKeyEnv == "" {
			return "", fmt.Errorf("apiKeyEnv não configurado")
		}
		key := strings.TrimSpace(os.Getenv(prof.ApiKeyEnv))
		if key == "" {
			return "", fmt.Errorf("variável de ambiente %s não definida", prof.ApiKeyEnv)
		}
		return key, nil
	}
}

func (c *HttpLlmClient) Complete(ctx context.Context, cfg entities.MedeConfigModel, promptName, systemPrompt, userPrompt string) (string, error) {
	prof := shared.ResolveLlmProfile(cfg, promptName)
	apiKey, err := c.ResolveCredential(prof)
	if err != nil {
		return "", err
	}

	timeout := 180 * time.Second
	if prof.TimeoutMs != nil && *prof.TimeoutMs > 0 {
		timeout = time.Duration(*prof.TimeoutMs) * time.Millisecond
	}
	client := &http.Client{Timeout: timeout}

	return shared.WithRetry(5, 400*time.Millisecond, func() (string, error) {
		prov := strings.ToLower(strings.TrimSpace(prof.Provider))
		switch prov {
		case "anthropic", "claude":
			return c.callAnthropic(ctx, client, prof, apiKey, systemPrompt, userPrompt)
		case "gemini", "google":
			return c.callGemini(ctx, client, prof, apiKey, systemPrompt, userPrompt)
		case "ollama":
			return c.callOllama(ctx, client, prof, systemPrompt, userPrompt)
		default:
			return c.callOpenAICompatible(ctx, client, prof, apiKey, systemPrompt, userPrompt)
		}
	})
}

func (c *HttpLlmClient) callOpenAICompatible(ctx context.Context, client *http.Client, prof entities.MedeLlmProfileConfig, apiKey, sys, usr string) (string, error) {
	endpoint := strings.TrimRight(prof.Endpoint, "/")
	if endpoint == "" {
		if strings.EqualFold(prof.Provider, "openrouter") {
			endpoint = "https://openrouter.ai/api/v1"
		} else {
			endpoint = "https://api.openai.com/v1"
		}
	}
	url := endpoint + "/chat/completions"

	temp := 0.1
	if prof.Temperature != nil {
		temp = *prof.Temperature
	}
	maxTok := 4096
	if prof.MaxTokens != nil {
		maxTok = *prof.MaxTokens
	}

	body, _ := json.Marshal(map[string]any{
		"model":       prof.Model,
		"temperature": temp,
		"max_tokens":  maxTok,
		"messages": []map[string]string{
			{"role": "system", "content": sys},
			{"role": "user", "content": usr},
		},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(raw))
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil || len(parsed.Choices) == 0 {
		return "", fmt.Errorf("resposta OpenAI inválida")
	}
	return parsed.Choices[0].Message.Content, nil
}

func (c *HttpLlmClient) callAnthropic(ctx context.Context, client *http.Client, prof entities.MedeLlmProfileConfig, apiKey, sys, usr string) (string, error) {
	endpoint := strings.TrimRight(prof.Endpoint, "/")
	if endpoint == "" {
		endpoint = "https://api.anthropic.com/v1"
	}
	maxTok := 4096
	if prof.MaxTokens != nil {
		maxTok = *prof.MaxTokens
	}
	body, _ := json.Marshal(map[string]any{
		"model":      prof.Model,
		"max_tokens": maxTok,
		"system":     sys,
		"messages":   []map[string]string{{"role": "user", "content": usr}},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+"/messages", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(raw))
	}
	var parsed struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil || len(parsed.Content) == 0 {
		return "", fmt.Errorf("resposta Anthropic inválida")
	}
	return parsed.Content[0].Text, nil
}

func (c *HttpLlmClient) callGemini(ctx context.Context, client *http.Client, prof entities.MedeLlmProfileConfig, apiKey, sys, usr string) (string, error) {
	endpoint := strings.TrimRight(prof.Endpoint, "/")
	if endpoint == "" {
		endpoint = "https://generativelanguage.googleapis.com/v1beta"
	}
	url := fmt.Sprintf("%s/models/%s:generateContent?key=%s", endpoint, prof.Model, apiKey)
	body, _ := json.Marshal(map[string]any{
		"systemInstruction": map[string]any{"parts": []map[string]string{{"text": sys}}},
		"contents":          []map[string]any{{"parts": []map[string]string{{"text": usr}}}},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(raw))
	}
	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil || len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("resposta Gemini inválida")
	}
	return parsed.Candidates[0].Content.Parts[0].Text, nil
}

func (c *HttpLlmClient) callOllama(ctx context.Context, client *http.Client, prof entities.MedeLlmProfileConfig, sys, usr string) (string, error) {
	endpoint := strings.TrimRight(prof.Endpoint, "/")
	if endpoint == "" {
		endpoint = "http://localhost:11434"
	}
	body, _ := json.Marshal(map[string]any{
		"model":  prof.Model,
		"stream": false,
		"messages": []map[string]string{
			{"role": "system", "content": sys},
			{"role": "user", "content": usr},
		},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(raw))
	}
	var parsed struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", fmt.Errorf("resposta Ollama inválida")
	}
	return parsed.Message.Content, nil
}
