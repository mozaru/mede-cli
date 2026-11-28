package shared

import (
	"bytes"
	"path/filepath"
	"testing"
)

func TestPathSafety(t *testing.T) {
	root := t.TempDir()

	if err := AssertNoNullByte("docs/readme.md"); err != nil {
		t.Fatalf("unexpected error for clean path: %v", err)
	}
	if err := AssertNoNullByte("docs/\x00evil"); err == nil {
		t.Fatal("expected error for NUL byte path")
	}

	if !IsPathWithin(root, filepath.Join(root, "docs", "readme.md")) {
		t.Fatal("expected path inside root to be allowed")
	}
	if IsPathWithin(root, filepath.Join(root, "..", "outside.txt")) {
		t.Fatal("expected traversal outside root to be rejected")
	}
	if err := AssertPathWithin(root, "../outside.txt", "target"); err == nil {
		t.Fatal("expected AssertPathWithin to reject traversal")
	}
}

func TestConfigSchema(t *testing.T) {
	if _, err := ParseMedeConfig(""); err == nil {
		t.Fatal("expected empty config to fail")
	}
	if _, err := ParseMedeConfig("{bad json"); err == nil {
		t.Fatal("expected invalid json to fail")
	}

	minimal := `{"language":"pt-BR","docsRoot":"docs"}`
	cfg, err := ParseMedeConfig(minimal)
	if err != nil {
		t.Fatalf("expected minimal config without apiKey to pass, got: %v", err)
	}
	if cfg.FileNames.CurrentState != "situacao-atual.md" {
		t.Fatalf("expected default currentState filename, got %q", cfg.FileNames.CurrentState)
	}

	badProfile := `{"language":"pt-BR","docsRoot":"docs","llm":{"activeProfile":"missing"}}`
	if _, err := ParseMedeConfig(badProfile); err == nil {
		t.Fatal("expected missing activeProfile to fail")
	}
}

func TestI18nAndLogger(t *testing.T) {
	SetLanguage("pt-BR")
	if got := T("MEDE-CLI: Prompt padrão não encontrado para {0}", "foo"); got == "" {
		t.Fatal("expected non-empty translation")
	}

	var buf bytes.Buffer
	SetLoggerWriter(&buf)
	defer SetLoggerWriter(nil)
	t.Setenv("MEDE_LOG_LEVEL", "debug")
	LogDbg("hello %s", "world")
	if !bytes.Contains(buf.Bytes(), []byte("hello world")) {
		t.Fatalf("expected logger output, got %q", buf.String())
	}
}
