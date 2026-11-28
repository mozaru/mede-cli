# Memory Stage 008 — Sprint 5: Provedores HTTP LLM, OAuth/Vault, REPL, TUI Bubble Tea, `.env.mede` e `mcp install`

**Data:** 2026-11-28  
**Ciclo:** 008  
**Status:** Concluído

---

## 1. Contexto do Ciclo

Execução da Sprint 5 / Épico 5 (`DEI-20261128-001-RF-BLI-0021` a `DEI-20261128-001-UX-BLI-0024`), complementada pelas melhorias solicitadas de carregamento prioritário de `.env.mede` / `--env-file` / `envFile` e comando `mede-cli mcp install` para registro automático do MCP e skills nos agentes instalados na máquina.

---

## 2. Objetivos

1. Implementar clientes HTTP nativos em Go (OpenAI/OpenRouter/Compatible, Anthropic, Gemini, Ollama, Azure) com retry exponencial (`WithRetry`) e resolução de perfis por fase.
2. Implementar `SecretVault` (`~/.mede/keys.json` com AES-256-GCM), `ADC` e comandos `mede-cli llm` (`test`, `login`, `logout`).
3. Implementar o console interativo REPL (`mede-cli --repl`) e a TUI interativa com Charmbracelet (`bubbletea` + `lipgloss`).
4. Implementar carregamento prioritário de `.env.mede` sobre `.env` (além de `--env-file` e `envFile` no `mede.config.json`).
5. Implementar `mede-cli mcp install` para registrar o servidor MCP e skills em Claude, Cursor, Antigravity e VS Code.

---

## 3. Tarefas Trabalhadas

| ID MEDE | Título | Status |
|---|---|---|
| `DEI-20261128-001-RF-BLI-0021` | Adaptadores HTTP de provedores de LLM e Retry | Concluído |
| `DEI-20261128-001-NF-BLI-0022` | Cofre de segredos AES-GCM (`~/.mede/keys.json`), OAuth/ADC e comandos `llm` | Concluído |
| `DEI-20261128-001-UX-BLI-0023` | Console interativo REPL (`--repl`) e `TuiViewModelService` | Concluído |
| `DEI-20261128-001-UX-BLI-0024` | TUI interativa em Go com Charmbracelet (`bubbletea` + `lipgloss`) | Concluído |
| Extra Ciclo 008 | Prioridade `.env.mede` / `--env-file` / `envFile` e `mede-cli mcp install` | Concluído |

---

## 4. Decisões

- Ordem de prioridade de variáveis de ambiente: variáveis já definidas no SO > `--env-file` > `envFile` do `mede.config.json` > `.env.mede` > `.env`.
- `mede-cli mcp install` suporta `--agent` (`all`, `claude`, `cursor`, `antigravity`, `vscode`), `--project` e `--dry-run`.

---

## 5. Alterações Realizadas

- Criados `internal/shared/{retry_and_crypto,env,env_test}.go`.
- Criados `internal/infrastructure/llm/{providers,providers_test}.go`.
- Criados `internal/application/services/llm_and_tui_services.go`.
- Criados `internal/interface/cli/{llm_cmd,repl,repl_test,mcp_install,mcp_install_test}.go`.
- Criados `internal/interface/tui/{model,model_test}.go`.
- Atualizados `internal/domain/entities/entities.go`, `internal/interface/cli/{container,mcp_cmd,root}.go`.

---

## 6. Testes, Lint, Build e Cobertura

- `CGO_ENABLED=0 go vet ./...` — passou sem erros.
- `CGO_ENABLED=0 go test ./...` — todos os pacotes passaram (`services`, `db`, `llm`, `repositories`, `cli`, `mcp`, `tui`, `shared`).
- `CGO_ENABLED=0 go build -o bin/mede-cli.exe ./cmd/mede-cli` — sucesso.

---

## 7. Pendências

- Executar a Sprint 6 / Épico 6 no Ciclo 009 (`DEI-20261128-001-OP-BLI-0025` a `0030`) + Website `mede.11tech.com.br` + Docker/Traefik/GHCR CI/CD.

---

## 8. Insumos para MEDE

- Binário Go completo com modos CLI, REPL, TUI, MCP `stdio`, HTTP LLM autônomo e `mcp install`.
