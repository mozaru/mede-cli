package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mozaru/mede-cli/internal/application/services"
	"github.com/mozaru/mede-cli/internal/interface/cli"
)

func rpcCall(t *testing.T, w io.Writer, r *bufio.Reader, id int, method string, params any) Response {
	t.Helper()
	req := map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  method,
	}
	if params != nil {
		req["params"] = params
	}
	b, _ := json.Marshal(req)
	if _, err := w.Write(append(b, '\n')); err != nil {
		t.Fatalf("write rpc %s: %v", method, err)
	}

	line, err := r.ReadBytes('\n')
	if err != nil {
		t.Fatalf("read rpc %s: %v", method, err)
	}
	var resp Response
	if err := json.Unmarshal(line, &resp); err != nil {
		t.Fatalf("unmarshal rpc %s (%s): %v", method, string(line), err)
	}
	return resp
}

func TestMCPE2EAutoLoopAndConcurrency(t *testing.T) {
	root := t.TempDir()
	srv := NewServer("2.0.0", root)

	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		_ = srv.Serve(ctx, inR, outW)
	}()

	reader := bufio.NewReader(outR)

	// 1. Handshake
	initResp := rpcCall(t, inW, reader, 1, "initialize", map[string]any{})
	if initResp.Error != nil {
		t.Fatalf("initialize error: %+v", initResp.Error)
	}
	toolsResp := rpcCall(t, inW, reader, 2, "tools/list", nil)
	if toolsResp.Error != nil {
		t.Fatalf("tools/list error: %+v", toolsResp.Error)
	}

	// 2. Config init
	cfgResp := rpcCall(t, inW, reader, 3, "tools/call", map[string]any{"name": "mede_config_init", "arguments": map[string]any{}})
	if cfgResp.Error != nil {
		t.Fatalf("mede_config_init error: %+v", cfgResp.Error)
	}

	// 3. Start cycle with autoApprove=true (no API Key)
	startResp := rpcCall(t, inW, reader, 4, "tools/call", map[string]any{
		"name":      "mede_cycle_start",
		"arguments": map[string]any{"prompt": "Entrega v2.0", "autoApprove": true},
	})
	if startResp.Error != nil {
		t.Fatalf("mede_cycle_start error: %+v", startResp.Error)
	}

	// Verify concurrent CLI status access on the same .mede/mede.db WAL while cycle is open
	c, err := cli.NewContainer(root)
	if err != nil {
		t.Fatalf("concurrent NewContainer: %v", err)
	}
	statusTxt, err := c.StatusService.ShowStatus()
	c.Close()
	if err != nil || !strings.Contains(statusTxt, "EXTRACT_BACKLOG") {
		t.Fatalf("concurrent CLI status failed: %q, err=%v", statusTxt, err)
	}

	// 4. Loop all 12 phases via mede_submit_proposal
	idCounter := 10
	for phase := 1; phase <= 12; phase++ {
		var proposal string
		if phase == 1 {
			proposal = `{"newItems":[{"description":"MCP Server","nature":"RF","interventionType":"EVO","tags":["SEC"]}],"updatedItems":[]}`
		} else {
			proposal = fmt.Sprintf("@@ -0,0 +1,2 @@\n+# Fase %d\n+Conteudo gerado pela LLM hospedeira", phase)
		}

		subResp := rpcCall(t, inW, reader, idCounter, "tools/call", map[string]any{
			"name":      "mede_submit_proposal",
			"arguments": map[string]any{"content": proposal, "autoApprove": true},
		})
		idCounter++

		rawRes, _ := json.Marshal(subResp.Result)
		var tc ToolCallResult
		_ = json.Unmarshal(rawRes, &tc)
		if tc.IsError {
			t.Fatalf("phase %d submit failed: %s", phase, tc.Content[0].Text)
		}

		var action services.CycleActionResult
		_ = json.Unmarshal([]byte(tc.Content[0].Text), &action)
		if phase < 12 && action.GuidedPrompt == nil {
			t.Fatalf("phase %d expected next GuidedPrompt, got nil", phase)
		}
		if phase == 12 && action.CycleStatus != "AWAITING_COMMIT" {
			t.Fatalf("phase 12 expected AWAITING_COMMIT, got %s", action.CycleStatus)
		}
	}

	// 5. Commit
	commitResp := rpcCall(t, inW, reader, 100, "tools/call", map[string]any{"name": "mede_commit", "arguments": map[string]any{}})
	if commitResp.Error != nil {
		t.Fatalf("mede_commit error: %+v", commitResp.Error)
	}

	// Verify ATA and situacao-atual.md were created on disk
	csPath := filepath.Join(root, "docs", "situacao-atual.md")
	if _, err := os.Stat(csPath); err != nil {
		t.Fatalf("expected situacao-atual.md on disk: %v", err)
	}

	_ = inW.Close()
}
