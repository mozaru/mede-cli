package shared

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadEnvFilesPriority(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, ".env"), []byte("MEDE_TEST_VAR=from_env\nMEDE_ONLY_ENV=1\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, ".env.mede"), []byte("MEDE_TEST_VAR=from_env_mede\n"), 0o644)

	t.Setenv("MEDE_TEST_VAR", "")
	_ = os.Unsetenv("MEDE_TEST_VAR")
	_ = os.Unsetenv("MEDE_ONLY_ENV")
	t.Cleanup(func() {
		_ = os.Unsetenv("MEDE_TEST_VAR")
		_ = os.Unsetenv("MEDE_ONLY_ENV")
		_ = os.Unsetenv("MEDE_CUSTOM_VAR")
	})

	LoadEnvFiles(dir, "")
	if got := os.Getenv("MEDE_TEST_VAR"); got != "from_env_mede" {
		t.Fatalf("expected .env.mede to win over .env, got %q", got)
	}
	if got := os.Getenv("MEDE_ONLY_ENV"); got != "1" {
		t.Fatalf("expected .env fallback value '1', got %q", got)
	}

	custom := filepath.Join(dir, "custom.env")
	_ = os.WriteFile(custom, []byte("MEDE_CUSTOM_VAR=explicit\n"), 0o644)
	LoadEnvFiles(dir, custom)
	if got := os.Getenv("MEDE_CUSTOM_VAR"); got != "explicit" {
		t.Fatalf("expected explicit --env-file value, got %q", got)
	}
}
