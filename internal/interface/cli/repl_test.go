package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestReplSession(t *testing.T) {
	in := strings.NewReader("help\nexit\n")
	var out bytes.Buffer
	if err := StartRepl("2.0.0", "test", in, &out); err != nil {
		t.Fatalf("StartRepl failed: %v", err)
	}
	if !strings.Contains(out.String(), "MEDE-CLI — console interativo") {
		t.Fatalf("unexpected repl output: %s", out.String())
	}
}
