package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunDoctorUninitializedAndInitialized(t *testing.T) {
	projectDir := t.TempDir()
	homeDir := t.TempDir()

	// Uninitialized workspace: should succeed (OK=true) with warnings for workspace and mcp_agents.
	rep := RunDoctor(projectDir, homeDir, "2.0.0", true)
	if !rep.OK {
		t.Fatalf("expected doctor OK=true on uninitialized dir, got %+v", rep)
	}
	if !rep.HasPending || rep.Summary.Warnings < 2 {
		t.Fatalf("expected warnings for uninitialized workspace & mcp_agents, got %+v", rep.Summary)
	}

	// Initialize .env.mede, .mcp.json, and MEDE container
	if err := os.WriteFile(filepath.Join(projectDir, ".env.mede"), []byte("MEDE_LLM_PROVIDER=openai\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallMCPConfigs(homeDir, projectDir, "claude", true, false); err != nil {
		t.Fatal(err)
	}
	c, err := NewContainer(projectDir)
	if err != nil {
		t.Fatal(err)
	}
	c.Close()

	rep2 := RunDoctor(projectDir, homeDir, "2.0.0", true)
	if !rep2.OK {
		t.Fatalf("expected doctor OK=true after init, got %+v", rep2)
	}

	statusByName := map[string]string{}
	for _, chk := range rep2.Checks {
		statusByName[chk.Name] = chk.Status
	}
	if statusByName["env"] != "ok" {
		t.Fatalf("expected env=ok, got %q", statusByName["env"])
	}
	if statusByName["workspace"] != "ok" {
		t.Fatalf("expected workspace=ok, got %q", statusByName["workspace"])
	}
	if statusByName["mcp_agents"] != "ok" {
		t.Fatalf("expected mcp_agents=ok, got %q", statusByName["mcp_agents"])
	}
}
