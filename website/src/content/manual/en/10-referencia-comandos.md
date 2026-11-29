---
title: "10. Complete Command & MCP Reference"
order: 10
description: "Full reference of all CLI commands, flags, and MCP server tools."
---

# 10. Complete Command & MCP Reference

## Global Flags
- `--json`: structured JSON output
- `--env-file <path>`: custom `.env` file (highest file precedence)

## CLI Commands

| Command | Flags | Purpose |
|---|---|---|
| `mede-cli init` | `-p`, `-f`, `--guided` | Initial 3-phase documentation cycle |
| `mede-cli cycle` | `-p`, `-f`, `--guided`, `-a` | Evolutionary 12-phase cycle with snapshot |
| `mede-cli submit` | `-f`, `--stdin`, `-c`, `-a` | Submit LLM proposal in guided mode |
| `mede-cli approve` / `reject` | `-a`, `--guided` | Approve or reject current phase |
| `mede-cli refine` / `retry` / `reset` | `-p`, `-f`, `--guided` | Refine, retry, or reset current phase |
| `mede-cli pending` / `apply` / `discard` | `-a` | Inspect, apply, or discard ChangeChunks |
| `mede-cli files` / `cat` / `diff` | `-b` | Inspect cycle files, contents, and diffs |
| `mede-cli validate` | `--strict` | Audit causal consistency |
| `mede-cli commit` / `rollback` | — | Commit or roll back active cycle |
| `mede-cli config` (`init`, `apply`) | — | Inspect, create, or apply `mede.config.json` |
| `mede-cli mcp` / `mcp install` | `--agent`, `--project`, `--dry-run` | Run or install stdio MCP server |
| `mede-cli doctor` | `--offline` | Environment diagnostics |
| `mede-cli check` / `update` | `--check`, `-f` | Check for updates and self-update |

## MCP Tools

`mede_status`, `mede_init`, `mede_cycle_start`, `mede_get_phase_prompt`, `mede_submit_proposal`, `mede_pending`, `mede_apply`, `mede_discard`, `mede_approve`, `mede_reject`, `mede_refine`, `mede_retry`, `mede_reset`, `mede_files`, `mede_cat`, `mede_diff`, `mede_validate`, `mede_commit`, `mede_rollback`, `mede_config_init`.
