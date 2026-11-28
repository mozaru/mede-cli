package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBaseCommandsE2E(t *testing.T) {
	dir := t.TempDir()
	origWd, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origWd) }()

	root := BuildRootCommand("2.0.0", "test")
	root.SetArgs([]string{"config", "init"})
	if err := root.Execute(); err != nil {
		t.Fatalf("config init failed: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "mede.config.json")); err != nil {
		t.Fatalf("expected mede.config.json to be created: %v", err)
	}

	root2 := BuildRootCommand("2.0.0", "test")
	root2.SetArgs([]string{"--json", "status"})
	if err := root2.Execute(); err != nil {
		t.Fatalf("status --json failed: %v", err)
	}
}
