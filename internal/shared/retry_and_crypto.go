package shared

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mozaru/mede-cli/internal/domain/entities"
)

// WithRetry executes fn with exponential backoff and jitter up to maxAttempts.
func WithRetry[T any](maxAttempts int, baseDelay time.Duration, fn func() (T, error)) (T, error) {
	if maxAttempts <= 0 {
		maxAttempts = 6
	}
	if baseDelay <= 0 {
		baseDelay = 400 * time.Millisecond
	}
	var zero T
	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		res, err := fn()
		if err == nil {
			return res, nil
		}
		lastErr = err
		if attempt < maxAttempts {
			delay := baseDelay * time.Duration(1<<(attempt-1))
			if delay > 10*time.Second {
				delay = 10 * time.Second
			}
			time.Sleep(delay)
		}
	}
	return zero, lastErr
}

// ResolveLlmProfile resolves the effective LLM profile for a given phase without
// leaking default endpoints across providers.
func ResolveLlmProfile(cfg entities.MedeConfigModel, phasePromptName string) entities.MedeLlmProfileConfig {
	profName := cfg.Llm.ActiveProfile
	if cfg.LlmRouting != nil {
		if routed, ok := cfg.LlmRouting[phasePromptName]; ok && strings.TrimSpace(routed) != "" {
			profName = routed
		}
	}

	if profName != "" && cfg.Llm.Profiles != nil {
		if p, ok := cfg.Llm.Profiles[profName]; ok {
			if p.Temperature == nil {
				p.Temperature = cfg.Llm.Temperature
			}
			if p.MaxTokens == nil {
				p.MaxTokens = cfg.Llm.MaxTokens
			}
			if p.TimeoutMs == nil {
				p.TimeoutMs = cfg.Llm.TimeoutMs
			}
			if p.Auth == "" {
				p.Auth = cfg.Llm.Auth
			}
			return p
		}
	}

	return entities.MedeLlmProfileConfig{
		Provider:          cfg.Llm.Provider,
		Model:             cfg.Llm.Model,
		Endpoint:          cfg.Llm.Endpoint,
		ApiKeyEnv:         cfg.Llm.ApiKeyEnv,
		Auth:              cfg.Llm.Auth,
		OAuth:             cfg.Llm.OAuth,
		Temperature:       cfg.Llm.Temperature,
		MaxTokens:         cfg.Llm.MaxTokens,
		TimeoutMs:         cfg.Llm.TimeoutMs,
		CredentialsHelper: cfg.Llm.CredentialsHelper,
	}
}

type SecretVault struct {
	path string
	key  []byte
}

func NewSecretVault(customPath string) (*SecretVault, error) {
	p := customPath
	if p == "" {
		if envP := strings.TrimSpace(os.Getenv("MEDE_VAULT_PATH")); envP != "" {
			p = envP
		} else {
			home, err := os.UserHomeDir()
			if err != nil {
				return nil, err
			}
			p = filepath.Join(home, ".mede", "keys.json")
		}
	}
	host, _ := os.Hostname()
	sum := sha256.Sum256([]byte("mede-cli-vault:" + host + ":" + os.Getenv("USERNAME") + os.Getenv("USER")))
	return &SecretVault{path: p, key: sum[:]}, nil
}

func (v *SecretVault) encrypt(plain string) (string, error) {
	block, err := aes.NewCipher(v.key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

func (v *SecretVault) decrypt(encoded string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(v.key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	ns := gcm.NonceSize()
	if len(raw) < ns {
		return "", fmt.Errorf("ciphertext too short")
	}
	plain, err := gcm.Open(nil, raw[:ns], raw[ns:], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func (v *SecretVault) loadMap() (map[string]string, error) {
	m := make(map[string]string)
	data, err := os.ReadFile(v.path)
	if err != nil {
		if os.IsNotExist(err) {
			return m, nil
		}
		return nil, err
	}
	_ = json.Unmarshal(data, &m)
	return m, nil
}

func (v *SecretVault) saveMap(m map[string]string) error {
	if err := os.MkdirAll(filepath.Dir(v.path), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(v.path, b, 0o600)
}

func (v *SecretVault) Set(provider, token string) error {
	m, err := v.loadMap()
	if err != nil {
		return err
	}
	enc, err := v.encrypt(token)
	if err != nil {
		return err
	}
	m[strings.ToLower(strings.TrimSpace(provider))] = enc
	return v.saveMap(m)
}

func (v *SecretVault) Get(provider string) (string, error) {
	m, err := v.loadMap()
	if err != nil {
		return "", err
	}
	enc, ok := m[strings.ToLower(strings.TrimSpace(provider))]
	if !ok {
		return "", nil
	}
	return v.decrypt(enc)
}

func (v *SecretVault) Delete(provider string) error {
	m, err := v.loadMap()
	if err != nil {
		return err
	}
	delete(m, strings.ToLower(strings.TrimSpace(provider)))
	return v.saveMap(m)
}
