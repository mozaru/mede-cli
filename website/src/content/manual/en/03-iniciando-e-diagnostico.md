---
title: "3. Getting Started & Diagnostics"
order: 3
description: "First steps in a repository: doctor, status, execution modes (TUI, REPL, CLI, MCP), and .mede/mede.db."
---

# 3. Getting Started & Diagnostics

## 3.1 Environment Diagnostics (`mede-cli doctor`)

```bash
mede-cli doctor
mede-cli doctor --offline
```

Checks binary version, `mede.config.json`, `docs/` structure, `.mede/mede.db` health, environment variables, and causal consistency.

## 3.2 Inspecting Current State (`mede-cli status`)

```bash
mede-cli status
mede-cli status --json
```

## 3.3 The 4 Execution Modes

| Mode | Command | Use Case |
|---|---|---|
| **Interactive TUI** | `mede-cli` | Terminal UI (Bubble Tea) |
| **REPL** | `mede-cli --repl` | Interactive command prompt |
| **Direct CLI** | `mede-cli <subcommand>` | Scripts, CI, terminal workflows |
| **MCP Server** | `mede-cli mcp` | AI Agents (Claude, Codex, OpenCode, Cursor, VS Code) |

## 3.4 Ephemeral State (`.mede/mede.db`)

Markdown files in `docs/` are the **single source of truth**. `.mede/mede.db` only stores transactional cycle state (conversations, ChangeSets, ChangeChunks, snapshots) and can be safely added to `.gitignore`.
