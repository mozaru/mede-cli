# Memory Stage 010 — v2.1.0: Suporte a Cancelados/Em Andamento no LEG, Replay Causal e Nomenclatura de Artefatos

**Data:** 2026-11-29  
**Ciclo:** 010  
**Status:** Concluído

---

## 1. Contexto do Ciclo

Relato de uso em produção apontou falhas no fluxo de geração do Registro de Entrega (LEG) e na validação causal (`validate` / `mede_validate`):
1. O LEG não possuía seções nem contadores para itens `Cancelado` e `Em andamento`, fazendo o replay manter itens cancelados como `Aguardando` e divergindo dos indicadores em `situacao-atual.md`.
2. O cabeçalho de ciclo do LEG saía um número à frente (`Ciclo 027` em vez de `026`) porque `ComputeCycleNumber` recontava os arquivos `ata-*.md` em disco após a criação da ata na fase 2.
3. Os artefatos históricos eram gerados com `tipo-AAAA-MM-DD-NNN.md` em vez do padrão `tipo-AAAAMMDD-NNN.md`.
4. O `BacklogReplayService.Replay` ignorava tabelas legadas de `## Entregas` sem coluna `Status` e ordenava arquivos por ASCII (`sort.Strings`), quebrando projetos com formatos mistos.

---

## 2. Objetivos

1. Prever, renderizar e contabilizar itens `Cancelado` e `Em andamento` no LEG e no `validate`.
2. Corrigir o número do ciclo usado nas fases após a criação da ata.
3. Padronizar a nomenclatura dos artefatos históricos gerados para `prefixo-AAAAMMDD-NNN.md`.
4. Corrigir o replay e a validação de itens antigos e formatos mistos de arquivo.
5. Lançar a nova minor version **2.1.0** (`cmd/mede-cli/main.go`, `package.json` e `CHANGELOG.md`).

---

## 3. Tarefas Trabalhadas

| ID / Escopo | Descrição | Status |
|---|---|---|
| Ciclo / DB v3 | Persistir `cycleNumber` em `Cycle` e resolver ciclo fixo por fase | Concluído |
| Nomenclatura | Padronizar geração de artefatos históricos para `AAAAMMDD-NNN` | Concluído |
| LEG / Placeholders | Adicionar `TABELA_EM_ANDAMENTO`, `TABELA_CANCELADOS`, `TOTAL_EM_ANDAMENTO`, `TOTAL_CANCELADOS` e coluna `Status` em `TABELA_ENTREGUES` | Concluído |
| Replay / Validate | Ordenação causal por ciclo/data, fallback de `## Entregas` legadas e validação de `Itens cancelados` | Concluído |
| Release 2.1.0 | Atualizar versão para `2.1.0` e `CHANGELOG.md` | Concluído |

---

## 4. Decisões

### DEC-001 — Persistência de `cycleNumber` na tabela `Cycle` (migração v3)
Contexto: `PhaseConversationService` chamava `ComputeCycleNumber` dinamicamente em cada fase, incrementando o número após a fase 2 gravar `ata-*.md`.  
Alternativas avaliadas: (a) subtrair 1 após a fase 2; (b) persistir `cycleNumber` na criação do ciclo e usar fallback por regex no caminho de saída.  
Decisão: Persistir `cycleNumber` na entidade `Cycle` (migração SQLite v3) com fallback em `resolveCycleNumber`.  
Justificativa: Elimina dependência frágil de estado em disco durante o ciclo e preserva compatibilidade com bancos existentes.  
Impactos: `entities.Cycle`, `migrations.go`, `connection_factory.go`, `cycle_repositories.go`, `cycle_service.go`, `phase_conversation_service.go`.  
Riscos: Baixo; bancos pré-existentes recebem `ALTER TABLE` automático via `PRAGMA user_version = 3`.  
Validação: `TestCycleNumberRemainsConsistentAfterAtaCreated`.

### DEC-002 — Blocos determinísticos de `Cancelado` e `Em andamento` no LEG e compatibilidade de replay
Contexto: O template de LEG não registrava transições para `Cancelado` nem `Em andamento`, e tabelas antigas de `## Entregas` não tinham coluna `Status`.  
Decisão: Adicionar `TABELA_EM_ANDAMENTO`, `TABELA_CANCELADOS`, `TOTAL_EM_ANDAMENTO`, `TOTAL_CANCELADOS` e coluna `Status` em `TABELA_ENTREGUES`; atualizar `BacklogReplayService.Replay` para ordenar por ciclo/data normalizada e inferir `Concluído` em tabelas legadas com coluna `Ciclo de Entrega`.  
Justificativa: Mantém retrocompatibilidade com LEGs históricos e torna determinística a reconstrução de cancelamentos e itens em andamento.  
Validação: `TestValidateReplayCancelledInProgressAndLegacyEntregas` e `TestPromptPlaceholderBuilderFull`.

---

## 5. Alterações Realizadas

- `internal/domain/entities/entities.go`, `internal/infrastructure/db/{migrations.go,connection_factory.go}`, `internal/infrastructure/repositories/cycle_repositories.go`: suporte a `CycleNumber`.
- `internal/application/services/{cycle_service.go,phase_conversation_service.go,backlog_services.go}`: resolução de ciclo, nomenclatura `AAAAMMDD-NNN`, replay causal e validação de cancelados.
- `internal/shared/prompt_placeholder_builder.go` e `locales/{pt-BR,en-US}/prompts/{templates,system}/delivery-log.md`: novos blocos e contadores determinísticos no LEG.
- `cmd/mede-cli/main.go`, `package.json`, `CHANGELOG.md`: bump de versão para `2.1.0`.
- `internal/interface/cli/{update_cmd,update_cmd_test}.go` e `cmd/mede-web/main.go`: resolução de `check`/`update` via `https://mede.11tech.com.br/api/releases/latest` e fallback para `https://mede.11tech.com.br/downloads/SHA256SUMS` com suporte a binários diretos.
- Testes atualizados/adicionados em `sprint3_test.go`, `services_coverage_test.go`, `cli_commands_test.go`, `db_test.go`, `shared_coverage_test.go`.

---

## 6. Testes, Lint, Build e Cobertura

- `gofmt -s -w cmd internal locales`
- `CGO_ENABLED=0 go vet ./...`
- `CGO_ENABLED=0 go test -count=1 ./...`
- `CGO_ENABLED=0 go build -o bin/mede-cli.exe ./cmd/mede-cli`

---

## 7. Pendências

- Executar o ciclo MEDE (`mede-cli cycle`, `approve -a`, `validate`, `commit`) para consolidar a documentação da v2.1.0.

---

## 8. Insumos para MEDE

- Nova minor version `2.1.0` com correções estruturais no LEG, nomenclatura `AAAAMMDD-NNN` e validação causal (`validate` / `mede_validate`).
