package cli

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func runCLI(t *testing.T, args ...string) error {
	t.Helper()
	root := BuildRootCommand("2.0.0", "test-build")
	root.SetArgs(args)
	return root.Execute()
}

func TestCLICommandsEndToEnd(t *testing.T) {
	dir := t.TempDir()
	origWd, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origWd) }()

	// Mock update server for check and update --check
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"tag_name": "v2.1.0",
			"html_url": "https://github.com/mozaru/mede-cli/releases/tag/v2.1.0",
		})
	}))
	defer srv.Close()
	t.Setenv("MEDE_UPDATE_URL", srv.URL)

	// config init + config
	if err := runCLI(t, "config", "init"); err != nil {
		t.Fatalf("config init: %v", err)
	}
	if err := runCLI(t, "config"); err != nil {
		t.Fatalf("config: %v", err)
	}

	// check + update --check + doctor --offline + llm
	if err := runCLI(t, "check"); err != nil {
		t.Fatalf("check: %v", err)
	}
	if err := runCLI(t, "update", "--check"); err != nil {
		t.Fatalf("update --check: %v", err)
	}
	if err := runCLI(t, "doctor", "--offline"); err != nil {
		t.Fatalf("doctor --offline: %v", err)
	}
	if err := runCLI(t, "llm"); err != nil {
		t.Fatalf("llm: %v", err)
	}

	// init + rollback
	if err := runCLI(t, "init", "--prompt", "Baseline inicial"); err != nil {
		t.Fatalf("init: %v", err)
	}
	if err := runCLI(t, "rollback"); err != nil {
		t.Fatalf("rollback after init: %v", err)
	}

	// cycle -> submit phase 1 (JSON) -> approve -> submit phase 2 (diff) -> pending -> apply -> files -> cat -> diff -> discard -> refine -> reset -> reject -> validate -> rollback
	if err := runCLI(t, "cycle", "--prompt", "Nova entrega"); err != nil {
		t.Fatalf("cycle: %v", err)
	}
	proposalFile := filepath.Join(dir, "proposal.json")
	_ = os.WriteFile(proposalFile, []byte(`{"newItems":[{"description":"CLI Check","nature":"RF","interventionType":"EVO","tags":["CLI"]}],"updatedItems":[]}`), 0o644)
	if err := runCLI(t, "submit", "--file", proposalFile); err != nil {
		t.Fatalf("submit phase 1: %v", err)
	}
	if err := runCLI(t, "approve"); err != nil {
		t.Fatalf("approve phase 1: %v", err)
	}

	diffFile := filepath.Join(dir, "ata.diff")
	_ = os.WriteFile(diffFile, []byte("@@ -0,0 +1,2 @@\n+# ATA\n+Linha teste"), 0o644)
	if err := runCLI(t, "submit", "--file", diffFile); err != nil {
		t.Fatalf("submit phase 2 (for discard): %v", err)
	}
	if err := runCLI(t, "discard", "--all"); err != nil {
		t.Fatalf("discard: %v", err)
	}
	if err := runCLI(t, "submit", "--file", diffFile); err != nil {
		t.Fatalf("submit phase 2: %v", err)
	}
	if err := runCLI(t, "pending", "--all"); err != nil {
		t.Fatalf("pending: %v", err)
	}
	if err := runCLI(t, "apply", "--all"); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if err := runCLI(t, "files"); err != nil {
		t.Fatalf("files: %v", err)
	}
	ataFile := filepath.Join(dir, "docs", "atas-de-reuniao", "ata-"+time.Now().Format("2006-01-02")+"-001.md")
	if err := runCLI(t, "cat", ataFile); err != nil {
		t.Fatalf("cat: %v", err)
	}
	if err := runCLI(t, "diff", ataFile); err != nil {
		t.Fatalf("diff: %v", err)
	}
	if err := runCLI(t, "refine", "--prompt", "Ajuste ATA"); err != nil {
		t.Fatalf("refine: %v", err)
	}
	if err := runCLI(t, "reset"); err != nil {
		t.Fatalf("reset: %v", err)
	}
	if err := runCLI(t, "validate"); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if err := runCLI(t, "reject"); err != nil {
		t.Fatalf("reject: %v", err)
	}
}

func TestHandleErrorExitCodes(t *testing.T) {
	if code := HandleError(nil); code != 0 {
		t.Fatalf("expected 0 for nil error, got %d", code)
	}
	t.Setenv("MEDE_DEBUG", "true")
	if code := HandleError(errors.New("generic error")); code != 1 {
		t.Fatalf("expected 1 for generic error, got %d", code)
	}
}
