package shared

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mozaru/mede-cli/internal/domain/entities"
)

type stubFSRepo struct{}

func (s *stubFSRepo) Exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
func (s *stubFSRepo) ReadFile(p string) (string, error) {
	b, err := os.ReadFile(p)
	return string(b), err
}
func (s *stubFSRepo) WriteFile(p string, content string) error {
	return os.WriteFile(p, []byte(content), 0o644)
}
func (s *stubFSRepo) DeleteFile(p string) error { return os.Remove(p) }
func (s *stubFSRepo) ListFiles(dir string, exts []string) ([]string, error) {
	return nil, nil
}
func (s *stubFSRepo) CombinePath(parts ...string) string { return filepath.Join(parts...) }
func (s *stubFSRepo) Basename(p string) string           { return filepath.Base(p) }

type stubBacklogRepo struct {
	items []entities.BacklogItem
}

func (s *stubBacklogRepo) List(projectID int64) ([]entities.BacklogItem, error) {
	return s.items, nil
}
func (s *stubBacklogRepo) GetByImmutableID(projectID int64, immutableID string) (*entities.BacklogItem, error) {
	for i := range s.items {
		if s.items[i].ImmutableID == immutableID {
			return &s.items[i], nil
		}
	}
	return nil, nil
}
func (s *stubBacklogRepo) Insert(item entities.BacklogItem) (entities.BacklogItem, error) {
	return item, nil
}
func (s *stubBacklogRepo) Update(item entities.BacklogItem) error { return nil }
func (s *stubBacklogRepo) DeleteByProject(projectID int64) error  { return nil }

func TestPromptPlaceholderBuilderFull(t *testing.T) {
	tmp := t.TempDir()
	prevCS := filepath.Join(tmp, "situacao-atual.md")
	prevContent := `# Situação Atual

| ID | Tipo | Descrição | Tags | Origem | Status | Entrega |
| --- | --- | --- | --- | --- | --- | --- |
| ESM-20261101-001-RF-EVO-0001 | RF/EVO | Feature A | [CORE] | esm-1 | Pendente | - |
| ESM-20261101-001-NF-COR-0002 | NF/COR | Fix B | [SEC] | esm-1 | Em andamento | - |
`
	if err := os.WriteFile(prevCS, []byte(prevContent), 0o644); err != nil {
		t.Fatal(err)
	}

	repo := &stubBacklogRepo{
		items: []entities.BacklogItem{
			{
				ImmutableID:      "ESM-20261101-001-RF-EVO-0001",
				DocumentType:     "ESM",
				InterventionType: "EVO",
				Nature:           "RF",
				Sequence:         1,
				Description:      "Feature A",
				Tags:             `["CORE"]`,
				Source:           "esm-1",
				Deliver:          "leg-1",
				Status:           "Concluído",
				UpdatedAt:        "2026-11-28",
			},
			{
				ImmutableID:      "ESM-20261101-001-NF-COR-0002",
				DocumentType:     "ESM",
				InterventionType: "COR",
				Nature:           "NF",
				Sequence:         2,
				Description:      "Fix B",
				Tags:             `["SEC"]`,
				Source:           "esm-1",
				Status:           "Em andamento",
				UpdatedAt:        "2026-11-28",
			},
			{
				ImmutableID:      "ESM-20261128-002-RF-EVO-0003",
				DocumentType:     "ESM",
				InterventionType: "EVO",
				Nature:           "RF",
				Sequence:         3,
				Description:      "New Item C",
				Tags:             `["MCP"]`,
				Source:           "esm-2",
				Status:           "Pendente",
				UpdatedAt:        "2026-11-28",
			},
			{
				ImmutableID:      "ESM-20261128-002-RN-AJU-0004",
				DocumentType:     "ESM",
				InterventionType: "AJU",
				Nature:           "RN",
				Sequence:         4,
				Description:      "Dropped D",
				Tags:             `["OBS"]`,
				Source:           "esm-2",
				Status:           "Cancelado",
				UpdatedAt:        "2026-11-28",
			},
		},
	}

	builder := NewPromptPlaceholderBuilder(repo, NewCurrentStateParser(&stubFSRepo{}))
	cfg := DefaultMedeConfig()
	cfg.ProjectName = "MEDE"
	cfg.ClientName = "11Tech"
	cfg.SupplierName = "11Tech"

	ctx := &PlaceholderContext{
		Config:        &cfg,
		CycleNumber:   2,
		ReferenceDate: "2026-11-28",
	}
	placeholders := builder.BuildAll(1, prevCS, ctx)
	if placeholders["##NOME_PROJETO##"] != "MEDE" {
		t.Fatalf("expected project name MEDE, got %q", placeholders["##NOME_PROJETO##"])
	}
	if !strings.Contains(placeholders["##TABELA_ENTREGUES##"], "ESM-20261101-001-RF-EVO-0001") {
		t.Fatalf("expected delivered table to include item 1: %s", placeholders["##TABELA_ENTREGUES##"])
	}
	if !strings.Contains(placeholders["##TABELA_ENTREGUES##"], "Concluído") {
		t.Fatalf("expected delivered table to include Status column: %s", placeholders["##TABELA_ENTREGUES##"])
	}
	if !strings.Contains(placeholders["##TABELA_EM_ANDAMENTO##"], "ESM-20261101-001-NF-COR-0002") {
		t.Fatalf("expected in-progress table to include item 2: %s", placeholders["##TABELA_EM_ANDAMENTO##"])
	}
	if !strings.Contains(placeholders["##TABELA_CANCELADOS##"], "ESM-20261128-002-RN-AJU-0004") {
		t.Fatalf("expected cancelled table to include item 4: %s", placeholders["##TABELA_CANCELADOS##"])
	}
	if placeholders["##TOTAL_CANCELADOS##"] != "1" || placeholders["##TOTAL_EM_ANDAMENTO##"] != "1" {
		t.Fatalf("unexpected totals: canc=%s inProg=%s", placeholders["##TOTAL_CANCELADOS##"], placeholders["##TOTAL_EM_ANDAMENTO##"])
	}
	if !strings.Contains(placeholders["##TABELA_NOVOS_CICLO##"], "ESM-20261128-002-RF-EVO-0003") {
		t.Fatalf("expected new cycle table to include item 3: %s", placeholders["##TABELA_NOVOS_CICLO##"])
	}

	replaced := builder.ReplacePlaceholders("Projeto: ##NOME_PROJETO##\n##TABELA_SITUACAO_ATUAL##", placeholders)
	if !strings.Contains(replaced, "Projeto: MEDE") {
		t.Fatalf("ReplacePlaceholders failed: %s", replaced)
	}

	indicators := builder.BuildCurrentStateIndicators(1, prevCS)
	if !strings.Contains(indicators, "Indicadores Consolidados") {
		t.Fatalf("BuildCurrentStateIndicators missing header: %s", indicators)
	}
}

func TestWithRetryResolveProfileAndSecretVault(t *testing.T) {
	attempts := 0
	val, err := WithRetry(3, time.Millisecond, func() (string, error) {
		attempts++
		if attempts < 2 {
			return "", errors.New("transient")
		}
		return "ok", nil
	})
	if err != nil || val != "ok" || attempts != 2 {
		t.Fatalf("WithRetry unexpected: val=%q err=%v attempts=%d", val, err, attempts)
	}

	_, errFail := WithRetry(2, time.Millisecond, func() (int, error) {
		return 0, errors.New("always fails")
	})
	if errFail == nil {
		t.Fatal("expected WithRetry failure")
	}

	temp := 0.2
	maxTok := 1000
	to := 5000
	cfg := DefaultMedeConfig()
	cfg.Llm.Temperature = &temp
	cfg.Llm.MaxTokens = &maxTok
	cfg.Llm.TimeoutMs = &to
	cfg.Llm.Auth = "apiKey"
	cfg.Llm.ActiveProfile = "fast"
	cfg.Llm.Profiles = map[string]entities.MedeLlmProfileConfig{
		"fast":  {Provider: "groq", Model: "llama"},
		"smart": {Provider: "openai", Model: "gpt-4o"},
	}
	cfg.LlmRouting = map[string]string{"GENERATE_ADR": "smart"}

	routed := ResolveLlmProfile(cfg, "GENERATE_ADR")
	if routed.Provider != "openai" || routed.Model != "gpt-4o" {
		t.Fatalf("expected routed smart profile, got %+v", routed)
	}
	active := ResolveLlmProfile(cfg, "GENERATE_MEETING")
	if active.Provider != "groq" {
		t.Fatalf("expected active fast profile, got %+v", active)
	}
	cfg.Llm.ActiveProfile = "missing"
	fallback := ResolveLlmProfile(cfg, "GENERATE_MEETING")
	if fallback.Auth != "apiKey" {
		t.Fatalf("expected fallback auth apiKey, got %+v", fallback)
	}

	vaultPath := filepath.Join(t.TempDir(), "vault.json")
	vault, err := NewSecretVault(vaultPath)
	if err != nil {
		t.Fatalf("NewSecretVault: %v", err)
	}
	if err := vault.Set("openai", "sk-secret-123"); err != nil {
		t.Fatalf("vault.Set: %v", err)
	}
	got, err := vault.Get("openai")
	if err != nil || got != "sk-secret-123" {
		t.Fatalf("vault.Get mismatch: got=%q err=%v", got, err)
	}
	if err := vault.Delete("openai"); err != nil {
		t.Fatalf("vault.Delete: %v", err)
	}
	if gotAfter, err := vault.Get("openai"); err != nil || gotAfter != "" {
		t.Fatalf("expected deleted key to be empty, got=%q err=%v", gotAfter, err)
	}
}

func TestParsersPlaceholderDeterministicLoggerAndI18n(t *testing.T) {
	var logBuf bytes.Buffer
	SetLoggerWriter(&logBuf)
	LogErr("err %d", 1)
	LogWarning("warn %d", 2)
	LogInformation("info %d", 3)
	if !strings.Contains(logBuf.String(), "ERROR") || !strings.Contains(logBuf.String(), "WARN") {
		t.Fatalf("unexpected log output: %s", logBuf.String())
	}

	langs := AvailableLanguages()
	if len(langs) < 2 {
		t.Fatalf("expected multiple available languages, got %v", langs)
	}
	called := false
	OnLanguageChange(func(lang string) { called = true })
	SetLanguage("en-US")
	if Language() != "en-US" || !called {
		t.Fatalf("expected language en-US and listener called, got %s called=%v", Language(), called)
	}
	SetLanguage("pt-BR")

	tmp := t.TempDir()
	fs := &stubFSRepo{}
	csPath := filepath.Join(tmp, "situacao-atual.md")
	_ = os.WriteFile(csPath, []byte("**Sistema:** MEDE\n\n| ID | Tipo | Descrição | Tags | Origem | Status | Entrega |\n| --- | --- | --- | --- | --- | --- | --- |\n| ESM-20261128-001-RF-EVO-0001 | RF/EVO | Base | [CORE] | esm-1 | Pendente | - |\n"), 0o644)
	if res := NewCurrentStateParser(fs).Parse(csPath); res.Metadata.SystemName != "MEDE" {
		t.Fatalf("CurrentStateParser.Parse expected SystemName MEDE, got %+v", res.Metadata)
	}

	iuPath := filepath.Join(tmp, "entendimento-inicial.md")
	_ = os.WriteFile(iuPath, []byte("**Sistema:** MEDE\n\n| ID | Tipo | Descrição | Tags |\n| --- | --- | --- | --- |\n| DEI-20261128-001-RF-BLI-0001 | RF/BLI | Base | [CORE] |\n"), 0o644)
	if res := NewInitialUnderstandingParser(fs).Parse(iuPath); res.Metadata.SystemName != "MEDE" {
		t.Fatalf("InitialUnderstandingParser.Parse expected SystemName MEDE, got %+v", res)
	}

	cfg := DefaultMedeConfig()
	cfg.ProjectName = "MEDE"
	builder := NewPromptPlaceholderBuilder(&stubBacklogRepo{items: []entities.BacklogItem{
		{ImmutableID: "DEI-20261128-001-RF-BLI-0001", Status: "Concluído"},
	}}, NewCurrentStateParser(fs))
	det := BuildDeterministicContent(
		"Header\n<!-- BEGIN:TABELA_SITUACAO_ATUAL -->\nold\n<!-- END:TABELA_SITUACAO_ATUAL -->\n<!-- BEGIN:TABELA_INTERVENCAO -->\nold2\n<!-- END:TABELA_INTERVENCAO -->\nFooter",
		DeterministicBuildOptions{
			ProjectID:                    1,
			Config:                       &cfg,
			CycleNumber:                  1,
			ReferenceDate:                "2026-11-28",
			PreviousCurrentStateFilePath: csPath,
		},
		builder,
	)
	if !strings.Contains(det, "Header") || !strings.Contains(det, "Footer") {
		t.Fatalf("BuildDeterministicContent failed: %s", det)
	}

	// Diff edge cases + CollapseDuplicateRootDocumentAppend + config_schema validateProfile
	parsed := ParseDiff("--- a/f.txt\n+++ b/f.txt\n@@ -1,2 +1,2 @@\n line1\n-old\n+new\n@@ -10,1 +10,1 @@\n-x\n+y\n")
	if len(parsed) != 2 {
		t.Fatalf("expected 2 chunks from ParseDiff, got %d", len(parsed))
	}
	collapsed := CollapseDuplicateRootDocumentAppend("# Doc\nBody\n# Doc\nBody\n")
	if collapsed == "" {
		t.Fatal("CollapseDuplicateRootDocumentAppend returned empty")
	}

	badCfg := DefaultMedeConfig()
	badTemp := 5.0
	badTok := -1
	badTo := 0
	badCfg.Llm.Temperature = &badTemp
	badCfg.Llm.MaxTokens = &badTok
	badCfg.Llm.TimeoutMs = &badTo
	badCfg.Llm.Auth = "oauth"
	rawBad, _ := json.Marshal(badCfg)
	if _, err := ParseMedeConfig(string(rawBad)); err == nil {
		t.Fatal("expected ParseMedeConfig to reject invalid temperature/tokens/oauth")
	}

	// LoadEnvFiles priority: explicit > .env.mede > .env, plus comments & quotes
	envDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(envDir, ".env"), []byte("# comment\nTEST_ENV_A=from_env\nTEST_ENV_B='from_env'\n"), 0o644)
	_ = os.WriteFile(filepath.Join(envDir, ".env.mede"), []byte("export TEST_ENV_A=\"from_env_mede\"\n"), 0o644)
	customEnv := filepath.Join(envDir, ".env.custom")
	_ = os.WriteFile(customEnv, []byte("TEST_ENV_C=from_custom\n"), 0o644)
	LoadEnvFiles(envDir, customEnv)
	if os.Getenv("TEST_ENV_A") != "from_env_mede" || os.Getenv("TEST_ENV_B") != "from_env" || os.Getenv("TEST_ENV_C") != "from_custom" {
		t.Fatalf("LoadEnvFiles priority mismatch: A=%q B=%q C=%q", os.Getenv("TEST_ENV_A"), os.Getenv("TEST_ENV_B"), os.Getenv("TEST_ENV_C"))
	}
	_ = os.Unsetenv("TEST_ENV_A")
	_ = os.Unsetenv("TEST_ENV_B")
	_ = os.Unsetenv("TEST_ENV_C")

	// Path safety edge cases
	if err := AssertPathWithin(envDir, filepath.Join(envDir, "..", "outside.txt"), "test"); err == nil {
		t.Fatal("expected AssertPathWithin to reject outside path")
	}
	if err := AssertPathWithin(envDir, filepath.Join(envDir, "inside.txt"), "test"); err != nil {
		t.Fatalf("expected AssertPathWithin to allow inside path: %v", err)
	}
}
