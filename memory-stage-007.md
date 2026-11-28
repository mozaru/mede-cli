# Memory Stage 007 — Sprint 4: Modo Guiado, `mede-cli submit` e Servidor MCP `stdin/stdout`

**Data:** 2026-11-28  
**Ciclo:** 007  
**Status:** Concluído

---

## 1. Contexto do Ciclo

Execução da Sprint 4 / Épico 4 do plano em `tarefas.md` (`DEI-20261128-001-AR-BLI-0016` a `DEI-20261128-001-NF-BLI-0020`), entregando a Inversão de Controle sem API Key: comando `mede-cli submit`, flag `--guided` e o Servidor MCP JSON-RPC 2.0 sobre `stdin/stdout` (`mede-cli mcp`) com suporte ao loop automático `approve -a` e diretrizes de isolamento de contexto por fase.

---

## 2. Objetivos

1. Consolidar a máquina de estados do Modo Guiado no `CycleService` com diretivas de isolamento de contexto e loop automático em `approve -a`.
2. Implementar o comando CLI `mede-cli submit` (`-f`, `--stdin`, `-c`, `-a`).
3. Implementar o protocolo base JSON-RPC 2.0 `stdio` (`internal/interface/mcp/server.go`, `protocol.go`) e o comando `mede-cli mcp`.
4. Expor todas as 20 tools MCP (`mede_status`, `mede_cycle_start`, `mede_submit_proposal`, `mede_validate`, `mede_commit`, `mede_rollback`, etc.), resources e prompts.
5. Validar com teste E2E de 12 fases em auto-loop via `io.Pipe` e acesso concorrente CLI + MCP.

---

## 3. Tarefas Trabalhadas

| ID MEDE | Título | Status |
|---|---|---|
| `DEI-20261128-001-AR-BLI-0016` | Máquina de estados do Modo Guiado, isolamento de contexto e loop automático `approve -a` | Concluído |
| `DEI-20261128-001-UX-BLI-0017` | Comando CLI `mede-cli submit` e flag `--guided` | Concluído |
| `DEI-20261128-001-AR-BLI-0018` | Transporte e protocolo base do Servidor MCP `stdin/stdout` (`mede-cli mcp`) | Concluído |
| `DEI-20261128-001-RF-BLI-0019` | Todas as MCP Tools, Prompts e Resources de governança MEDE | Concluído |
| `DEI-20261128-001-NF-BLI-0020` | Testes E2E do Servidor MCP `stdio` e concorrência simultânea MCP + CLI | Concluído |

---

## 4. Decisões

- Desacoplamento `cli` -> `mcp` via callback `MCPServeFunc` registrado no `cmd/mede-cli/main.go`, evitando ciclos de importação entre pacotes.

---

## 5. Alterações Realizadas

- Criados `internal/interface/mcp/{protocol,server,tools,mcp_e2e_test}.go`.
- Criados `internal/interface/cli/{submit_cmd,mcp_cmd}.go` e atualizados `root.go` e `cmd/mede-cli/main.go`.

---

## 6. Testes, Lint, Build e Cobertura

- `CGO_ENABLED=0 go vet ./...` — passou sem erros.
- `CGO_ENABLED=0 go test ./...` — `internal/interface/mcp` passou com ciclo completo de 12 fases em auto-loop sem API Key e leitura concorrente da CLI sobre o mesmo `.mede/mede.db` WAL.
- `CGO_ENABLED=0 go build -o bin/mede-cli.exe ./cmd/mede-cli` — sucesso.

---

## 7. Pendências

- Executar a Sprint 5 / Épico 5 no Ciclo 008 (`DEI-20261128-001-RF-BLI-0021` a `0024` — Provedores HTTP LLM, OAuth/Vault, REPL e TUI Bubble Tea).

---

## 8. Insumos para MEDE

- Servidor MCP `stdio` operacional sem necessidade de `api_key`.
