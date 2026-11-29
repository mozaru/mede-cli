---
title: "2. Instalação como MCP (Agentes de IA)"
order: 2
description: "Como conectar o MEDE-CLI como servidor MCP no Claude, Codex, OpenCode, Cursor, Antigravity e VS Code sem precisar de API Key."
---

# 2. Instalação como MCP (Agentes de IA)

O grande diferencial do MEDE-CLI v2 é o **servidor MCP nativo (`mede-cli mcp`)** com **Inversão de Controle**: quando operado dentro de um agente de IA (Claude Code, Codex, OpenCode, Cursor, Antigravity, VS Code), **você não precisa configurar nenhuma API Key no MEDE-CLI**. O próprio agente executa os prompts com o modelo da sua assinatura e devolve a proposta para o MEDE-CLI validar, calcular diffs e gerenciar snapshots.

---

## 2.1 Instalação Automática (`mede-cli mcp install`)

O comando `mcp install` detecta os agentes instalados na máquina e grava a configuração do servidor MCP e das skills da metodologia:

```bash
# Configura todos os agentes suportados (Claude, Cursor, Antigravity, VS Code)
mede-cli mcp install
```

Flags disponíveis:

| Flag | Descrição | Exemplo |
|---|---|---|
| `--agent <nome>` | Alvo específico: `all`, `claude`, `cursor`, `antigravity`, `vscode` | `mede-cli mcp install --agent claude` |
| `--project` | Grava a configuração apenas no repositório atual | `mede-cli mcp install --project` |
| `--dry-run` | Simula e mostra exatamente quais arquivos seriam alterados | `mede-cli mcp install --dry-run` |

---

## 2.2 Configuração Manual por Ferramenta

Se você utiliza **Codex**, **OpenCode** ou prefere configurar manualmente, o servidor MCP roda sobre `stdio` com o comando `mede-cli mcp`.

### Claude Desktop / Claude Code (`.mcp.json` ou `claude_desktop_config.json`)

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

### OpenCode (`opencode.json` na raiz do projeto ou `~/.config/opencode/opencode.json`)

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

### Cursor (`.cursor/mcp.json`) e Antigravity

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

### VS Code (`.vscode/mcp.json`)

```json
{
  "servers": {
    "mede-cli": {
      "type": "stdio",
      "command": "mede-cli",
      "args": ["mcp"]
    }
  }
}
```

> **Importante (Windows):** se `mede-cli` não estiver no `PATH` global do sistema, informe o caminho completo no campo `command`, por exemplo `"C:\\tools\\mede\\mede-cli.exe"`.

---

## 2.3 Como o Agente Opera o Ciclo via MCP

Depois de conectado, basta pedir ao seu agente no chat:

> *"Inicie um ciclo MEDE com base nas alterações que fizemos nesta sprint e execute até `AWAITING_COMMIT`, depois rode `mede_validate`."*

Por baixo dos panos, o agente usa as tools MCP:
1. `mede_cycle_start` (ou `mede_init` na primeira vez) → recebe o prompt isolado da fase atual.
2. O agente gera a saída da fase (JSON de backlog ou unified diff) e envia para `mede_submit_proposal` (com `autoApprove: true` para avançar automaticamente).
3. Quando todas as fases terminam (`AWAITING_COMMIT`), o agente executa `mede_validate` e você revisa antes de chamar `mede_commit`.
