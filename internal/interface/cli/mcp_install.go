package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

const medeSkillContent = `---
name: mede-cli
description: Use when operating mede-cli for MEDE-governed project documentation workflows, including cycles, stages, change-sets, review, approval, rejection, validation, commit, or rollback.
---

# Skill: mede-cli (v2.0 — Go + MCP stdio)

Opere o ` + "`mede-cli`" + ` preferencialmente via servidor MCP (` + "`mede-cli mcp`" + `) ou via CLI (` + "`mede-cli`" + `) sem precisar de ` + "`api_key`" + `.

## Fluxo via MCP (Sem API Key)
1. Chame ` + "`mede_cycle_start`" + ` (com ` + "`prompt`" + `, ` + "`files`" + ` e opcionalmente ` + "`autoApprove: true`" + `).
2. Para cada fase retornada, execute o prompt **isoladamente** (sem acumular histórico das fases anteriores) e envie a resposta chamando ` + "`mede_submit_proposal`" + `.
3. Ao atingir ` + "`AWAITING_COMMIT`" + `, execute ` + "`mede_validate`" + ` e ` + "`mede_commit`" + `.
`

type McpInstallResult struct {
	UpdatedFiles []string `json:"updatedFiles"`
	Skipped      []string `json:"skipped,omitempty"`
}

func InstallMCPConfigs(homeDir, projectRoot, agentFilter string, projectOnly, dryRun bool) (*McpInstallResult, error) {
	res := &McpInstallResult{}
	filter := strings.ToLower(strings.TrimSpace(agentFilter))
	if filter == "" {
		filter = "all"
	}

	type target struct {
		agent string
		path  string
		key   string // "mcpServers" or "servers"
	}

	var targets []target
	if projectOnly {
		if filter == "all" || filter == "claude" {
			targets = append(targets, target{"claude", filepath.Join(projectRoot, ".mcp.json"), "mcpServers"})
		}
		if filter == "all" || filter == "cursor" {
			targets = append(targets, target{"cursor", filepath.Join(projectRoot, ".cursor", "mcp.json"), "mcpServers"})
		}
		if filter == "all" || filter == "vscode" {
			targets = append(targets, target{"vscode", filepath.Join(projectRoot, ".vscode", "mcp.json"), "servers"})
		}
	} else {
		if filter == "all" || filter == "claude" {
			targets = append(targets, target{"claude", filepath.Join(homeDir, ".claude.json"), "mcpServers"})
		}
		if filter == "all" || filter == "cursor" {
			targets = append(targets, target{"cursor", filepath.Join(homeDir, ".cursor", "mcp.json"), "mcpServers"})
		}
		if filter == "all" || filter == "antigravity" {
			targets = append(targets, target{"antigravity", filepath.Join(homeDir, ".gemini", "antigravity", "mcp_config.json"), "mcpServers"})
		}
		if filter == "all" || filter == "vscode" {
			targets = append(targets, target{"vscode", filepath.Join(projectRoot, ".vscode", "mcp.json"), "servers"})
		}
	}

	for _, tg := range targets {
		if err := upsertMcpJSON(tg.path, tg.key, dryRun); err != nil {
			res.Skipped = append(res.Skipped, fmt.Sprintf("%s (%s): %v", tg.agent, tg.path, err))
			continue
		}
		res.UpdatedFiles = append(res.UpdatedFiles, tg.path)
	}

	// Install skill in project .agents/skills/mede-cli/SKILL.md if requested or .agents exists
	skillPaths := []string{filepath.Join(projectRoot, ".agents", "skills", "mede-cli", "SKILL.md")}
	if !projectOnly {
		claudeSkills := filepath.Join(homeDir, ".claude", "skills")
		if _, err := os.Stat(claudeSkills); err == nil {
			skillPaths = append(skillPaths, filepath.Join(claudeSkills, "mede-cli", "SKILL.md"))
		}
		agySkills := filepath.Join(homeDir, ".gemini", "antigravity", "skills")
		if _, err := os.Stat(agySkills); err == nil {
			skillPaths = append(skillPaths, filepath.Join(agySkills, "mede-cli", "SKILL.md"))
		}
	}

	for _, sp := range skillPaths {
		if !dryRun {
			if err := os.MkdirAll(filepath.Dir(sp), 0o755); err != nil {
				continue
			}
			if _, err := os.Stat(sp); os.IsNotExist(err) {
				_ = os.WriteFile(sp, []byte(medeSkillContent), 0o644)
				res.UpdatedFiles = append(res.UpdatedFiles, sp)
			}
		} else {
			res.UpdatedFiles = append(res.UpdatedFiles, sp)
		}
	}

	return res, nil
}

func resolveMcpCommand() string {
	exe, err := os.Executable()
	if err == nil && exe != "" {
		low := strings.ToLower(exe)
		if !strings.Contains(low, "go-build") && !strings.HasSuffix(low, ".test.exe") && !strings.HasSuffix(low, ".test") {
			return exe
		}
	}
	return "mede-cli"
}

func upsertMcpJSON(path, serversKey string, dryRun bool) error {
	rootObj := make(map[string]any)
	if data, err := os.ReadFile(path); err == nil && len(strings.TrimSpace(string(data))) > 0 {
		if err := json.Unmarshal(data, &rootObj); err != nil {
			return err
		}
	}

	servers, ok := rootObj[serversKey].(map[string]any)
	if !ok || servers == nil {
		servers = make(map[string]any)
	}
	servers["mede-cli"] = map[string]any{
		"command": resolveMcpCommand(),
		"args":    []string{"mcp"},
	}
	rootObj[serversKey] = servers

	if dryRun {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	out, err := json.MarshalIndent(rootObj, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(out, '\n'), 0o644)
}

func addMCPInstallSubcommand(mcpCmd *cobra.Command) {
	var agent string
	var projectOnly, dryRun bool

	installCmd := &cobra.Command{
		Use:   "install",
		Short: "Registra o servidor MCP mede-cli e skills nos agentes instalados (Claude, Cursor, Antigravity, VS Code)",
		RunE: func(cmd *cobra.Command, args []string) error {
			home, err := os.UserHomeDir()
			if err != nil {
				return err
			}
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			res, err := InstallMCPConfigs(home, cwd, agent, projectOnly, dryRun)
			if err != nil {
				return err
			}
			var sb strings.Builder
			sb.WriteString("MEDE-CLI MCP registrado com sucesso:\n")
			for _, f := range res.UpdatedFiles {
				sb.WriteString("  ✔ " + f + "\n")
			}
			for _, s := range res.Skipped {
				sb.WriteString("  ! " + s + "\n")
			}
			PrintResult(sb.String(), res)
			return nil
		},
	}

	installCmd.Flags().StringVar(&agent, "agent", "all", "Agente alvo: all | claude | cursor | antigravity | vscode")
	installCmd.Flags().BoolVar(&projectOnly, "project", false, "Registra apenas nos arquivos do projeto atual")
	installCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Simula sem gravar arquivos")
	mcpCmd.AddCommand(installCmd)
}
