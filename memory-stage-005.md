# Memory Stage 005 — Sprint 2: Motor de Diff, Pipeline `BEGIN-END`, Reconstrução e CLI Base

**Data:** 2026-11-28  
**Ciclo:** 005  
**Status:** Concluído

---

## 1. Contexto do Ciclo

Execução da Sprint 2 / Épico 2 do plano em `tarefas.md` (`DEI-20261128-001-RF-BLI-0006` a `DEI-20261128-001-UX-BLI-0010`), entregando o motor de diffs em Go, os parsers de Markdown, o pipeline determinístico `BEGIN-END`, a reconstrução do estado local e a primeira fatia vertical de comandos CLI (`config`, `status`, `files`, `cat`, `diff`).

---

## 2. Objetivos

1. Implementar geração, parsing, validação e aplicação de diffs por linha (`internal/shared/diff.go`).
2. Implementar `CurrentStateParser`, `InitialUnderstandingParser` e `PromptPlaceholderBuilder`.
3. Implementar o pipeline `BEGIN-END` (`CompressDocument`, `TransformDiffCoordinates`, `BuildDeterministicContent`).
4. Implementar `ProjectReconstructionService`, `ConfigService`, `StatusService` e `FilesService`.
5. Conectar o container DI e os comandos CLI `config`, `status`, `files`, `cat` e `diff`.

---

## 3. Tarefas Trabalhadas

| ID MEDE | Título | Status |
|---|---|---|
| `DEI-20261128-001-RF-BLI-0006` | Motor de geração, parsing, validação e aplicação de diffs por linha | Concluído |
| `DEI-20261128-001-RF-BLI-0007` | Parsers de `situacao-atual.md` e `entendimento-inicial.md` e `PromptPlaceholderBuilder` | Concluído |
| `DEI-20261128-001-AR-BLI-0008` | Pipeline determinístico `BEGIN-END` (extrator, transformador e chunk builder) | Concluído |
| `DEI-20261128-001-RF-BLI-0009` | `ProjectReconstructionService`, `ConfigService`, `StatusService` e `FilesService` | Concluído |
| `DEI-20261128-001-UX-BLI-0010` | Container DI e comandos CLI `config`, `status`, `files`, `cat` e `diff` | Concluído |

---

## 4. Decisões

- Implementado algoritmo de diff por linhas baseado em LCS (`computeLCSDiff`) em Go puro no pacote `internal/shared`, mantendo compatibilidade com o formato de hunk `@@ -a,b +c,d @@` e tolerância de deslocamento de contexto na aplicação de patches.

---

## 5. Alterações Realizadas

- Criados `internal/shared/{diff,parsers,prompt_placeholder_builder,placeholder_pipeline}.go`.
- Criados `internal/application/services/{project_reconstruction_service,config_service,status_service,files_service}.go`.
- Criados `internal/interface/cli/{container,base_commands}.go` e atualizado `root.go`.
- Criadas suítes de teste `shared_sprint2_test.go`, `sprint2_test.go` e `sprint2_cli_test.go`.

---

## 6. Testes, Lint, Build e Cobertura

- `CGO_ENABLED=0 go vet ./...` — passou sem erros.
- `CGO_ENABLED=0 go test ./...` — todos os pacotes passaram (`application/services`, `repositories`, `interface/cli`, `shared`).
- `CGO_ENABLED=0 go build -o bin/mede-cli.exe ./cmd/mede-cli` — sucesso.

---

## 7. Pendências

- Executar a Sprint 3 / Épico 3 no Ciclo 006 (`DEI-20261128-001-RN-BLI-0011` a `0015`).

---

## 8. Insumos para MEDE

- Primeira fatia vertical da v2.0 em Go operacional e testada.
