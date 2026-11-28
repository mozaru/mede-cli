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

func TestMCPAllToolsResourcesPromptsAndErrors(t *testing.T) {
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

	// Invalid JSON, invalid JSON-RPC 2.0, and notification (no response)
	_, _ = inW.Write([]byte("{bad-json\n"))
	line, err := reader.ReadBytes('\n')
	if err != nil || !strings.Contains(string(line), "-32700") {
		t.Fatalf("expected parse error -32700, got %q err=%v", string(line), err)
	}

	_, _ = inW.Write([]byte(`{"jsonrpc":"1.0","id":99,"method":"ping"}` + "\n"))
	line, err = reader.ReadBytes('\n')
	if err != nil || !strings.Contains(string(line), "-32600") {
		t.Fatalf("expected invalid request -32600, got %q err=%v", string(line), err)
	}

	_, _ = inW.Write([]byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n"))

	// ping, unknown method, prompts/list, prompts/get, resources/list
	if resp := rpcCall(t, inW, reader, 1, "ping", nil); resp.Error != nil {
		t.Fatalf("ping failed: %+v", resp.Error)
	}
	if resp := rpcCall(t, inW, reader, 2, "unknown/method", nil); resp.Error == nil {
		t.Fatal("expected error for unknown method")
	}
	if resp := rpcCall(t, inW, reader, 3, "prompts/list", nil); resp.Error != nil {
		t.Fatalf("prompts/list failed: %+v", resp.Error)
	}
	if resp := rpcCall(t, inW, reader, 4, "prompts/get", map[string]any{"name": "mede-run-cycle", "arguments": map[string]string{"prompt": "Teste"}}); resp.Error != nil {
		t.Fatalf("prompts/get mede-run-cycle failed: %+v", resp.Error)
	}
	if resp := rpcCall(t, inW, reader, 5, "prompts/get", map[string]any{"name": "mede-execute-current-phase"}); resp.Error != nil {
		t.Fatalf("prompts/get mede-execute-current-phase failed: %+v", resp.Error)
	}
	if resp := rpcCall(t, inW, reader, 6, "prompts/get", map[string]any{"name": "missing"}); resp.Error == nil {
		t.Fatal("expected error for missing prompt")
	}
	if resp := rpcCall(t, inW, reader, 7, "resources/list", nil); resp.Error != nil {
		t.Fatalf("resources/list failed: %+v", resp.Error)
	}

	// Config init/get, status, init, resources/read
	callTool := func(id int, name string, args map[string]any) Response {
		return rpcCall(t, inW, reader, id, "tools/call", map[string]any{"name": name, "arguments": args})
	}
	if r := callTool(10, "mede_config_init", map[string]any{}); r.Error != nil {
		t.Fatalf("mede_config_init failed: %+v", r.Error)
	}
	if r := callTool(11, "mede_config_get", map[string]any{}); r.Error != nil {
		t.Fatalf("mede_config_get failed: %+v", r.Error)
	}
	if r := callTool(12, "mede_status", map[string]any{}); r.Error != nil {
		t.Fatalf("mede_status failed: %+v", r.Error)
	}
	if r := callTool(13, "unknown_tool", map[string]any{}); r.Error != nil {
		t.Fatalf("unknown_tool should return ToolCallResult IsError, not RPC error: %+v", r.Error)
	}
	if r := callTool(14, "mede_init", map[string]any{"prompt": "Baseline"}); r.Error != nil {
		t.Fatalf("mede_init failed: %+v", r.Error)
	}
	_ = callTool(15, "mede_rollback", map[string]any{})

	// Start cycle & exercise phase tools: get_phase_prompt, submit, pending, apply, discard, refine, reset, approve, reject, files, cat, diff, validate, rollback
	if r := callTool(20, "mede_cycle_start", map[string]any{"prompt": "Teste completo", "autoApprove": false}); r.Error != nil {
		t.Fatalf("mede_cycle_start failed: %+v", r.Error)
	}
	if r := callTool(21, "mede_get_phase_prompt", map[string]any{}); r.Error != nil {
		t.Fatalf("mede_get_phase_prompt failed: %+v", r.Error)
	}
	for _, uri := range []string{"mede://status", "mede://config", "mede://phase/current-prompt"} {
		if r := rpcCall(t, inW, reader, 22, "resources/read", map[string]any{"uri": uri}); r.Error != nil {
			t.Fatalf("resources/read %s failed: %+v", uri, r.Error)
		}
	}
	if r := rpcCall(t, inW, reader, 23, "resources/read", map[string]any{"uri": "mede://missing"}); r.Error == nil {
		t.Fatal("expected error for missing resource")
	}

	// Phase 1: EXTRACT_BACKLOG -> submit, approve -> Phase 2 (ATA)
	_ = callTool(30, "mede_submit_proposal", map[string]any{
		"content": `{"newItems":[{"description":"Item A","nature":"RF","interventionType":"EVO","tags":["CORE"]}],"updatedItems":[]}`,
	})
	_ = callTool(31, "mede_approve", map[string]any{"all": false})

	// Phase 2: ATA -> submit diff, pending, apply, discard, refine, reset, files, cat, diff, reject, rollback
	_ = callTool(32, "mede_submit_proposal", map[string]any{
		"content": "@@ -0,0 +1,2 @@\n+# ATA\n+Linha 1",
	})
	_ = callTool(33, "mede_pending", map[string]any{"all": true})
	_ = callTool(34, "mede_apply", map[string]any{"all": true})
	_ = callTool(35, "mede_files", map[string]any{"backup": false})
	_ = callTool(36, "mede_cat", map[string]any{"file": "ata", "backup": false})
	_ = callTool(37, "mede_diff", map[string]any{"file": "ata"})
	_ = callTool(38, "mede_discard", map[string]any{"all": true})
	_ = callTool(39, "mede_refine", map[string]any{"prompt": "Melhore a ATA"})
	_ = callTool(40, "mede_reset", map[string]any{})
	_ = callTool(41, "mede_validate", map[string]any{"strict": false})
	_ = callTool(42, "mede_reject", map[string]any{"all": false})
	_ = callTool(43, "mede_rollback", map[string]any{})

	_ = inW.Close()
}
