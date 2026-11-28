package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestInstallMCPConfigs(t *testing.T) {
	home := t.TempDir()
	proj := t.TempDir()

	res, err := InstallMCPConfigs(home, proj, "all", false, false)
	if err != nil {
		t.Fatalf("InstallMCPConfigs failed: %v", err)
	}
	if len(res.UpdatedFiles) < 4 {
		t.Fatalf("expected at least 4 updated files, got %+v", res.UpdatedFiles)
	}

	data, err := os.ReadFile(filepath.Join(home, ".cursor", "mcp.json"))
	if err != nil {
		t.Fatalf("read cursor mcp.json: %v", err)
	}
	var parsed map[string]map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("unmarshal cursor mcp.json: %v", err)
	}
	if _, ok := parsed["mcpServers"]["mede-cli"]; !ok {
		t.Fatal("expected mede-cli entry in cursor mcpServers")
	}
}
