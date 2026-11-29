---
title: "2. MCP Setup (AI Agents)"
order: 2
description: "How to connect MEDE-CLI as an MCP server in Claude, Codex, OpenCode, Cursor, Antigravity, and VS Code without an API key."
---

# 2. MCP Setup (AI Agents)

MEDE-CLI v2 includes a **native `stdio` MCP server (`mede-cli mcp`)** using **Inversion of Control**: when operated inside an AI agent, **no LLM API key is needed in MEDE-CLI**. Your host agent runs the isolated prompts and submits proposals back to MEDE-CLI.

---

## 2.1 Automatic Installation (`mede-cli mcp install`)

```bash
mede-cli mcp install
```

Available flags:
- `--agent <name>`: `all`, `claude`, `cursor`, `antigravity`, or `vscode`
- `--project`: write config only to the current repository
- `--dry-run`: preview changes without writing files

---

## 2.2 Manual Configuration by Agent

### Claude Desktop / Claude Code (`.mcp.json`)

```json
{
  "mcpServers": {
    "mede-cli": {
      "command": "mede-cli",
      "args": ["mcp"]
    }
  }
}
```

### OpenAI Codex CLI (`~/.codex/config.toml`)

```toml
[mcp_servers.mede-cli]
command = "mede-cli"
args = ["mcp"]
```

### OpenCode (`opencode.json`)

```json
{
  "$schema": "https://opencode.ai/config.json",
  "mcp": {
    "mede": {
      "type": "local",
      "command": ["mede-cli", "mcp"],
      "enabled": true
    }
  }
}
```

### Cursor / Antigravity / VS Code

Use `command: "mede-cli"` and `args: ["mcp"]` (or full path to `mede-cli.exe` on Windows if not in global `PATH`).

---

## 2.3 Operating a Cycle via MCP

Ask your agent:
> *"Run a MEDE cycle for this sprint's changes until `AWAITING_COMMIT`, then run `mede_validate`."*

The agent will call `mede_cycle_start`, run each phase prompt, submit via `mede_submit_proposal`, and validate with `mede_validate` before you approve `mede_commit`.
