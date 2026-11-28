# Memory Stage 003 — Evolução Estrutural, Pipeline Determinístico BEGIN-END, TUI e Releases v1.1.0 a v1.2.1

**Data de referência:** 2026-06-10 a 2026-06-14  
**Ciclo:** 003  
**Status:** Concluído (Reconstruído a partir de `CHANGELOG.md` e histórico Git `1f18cea..4f7319a`)

---

## 1. Contexto do Ciclo

Durante o uso real da v1.0.0, diagnosticaram-se três problemas estruturais:
1. A LLM tendia a resumir ou truncar tabelas grandes de backlog quando enviadas no contexto do documento.
2. Dados estruturados dinâmicos misturados com texto narrativo consumiam tokens excessivos e geravam alucinações de IDs.
3. Ausência de um verificador formal que provasse a consistência causal entre `entendimento-inicial.md`, `esm-*`, `leg-*` e `situacao-atual.md`.

Além disso, o ciclo abrangeu a reorganização final nas 5 camadas arquiteturais, autenticação OAuth/ADC, TUI com React/Ink, comando `validate` e comando `update` (até a release `v1.2.1`).

---

## 2. Objetivos

1. Separar conteúdo narrativo (responsabilidade da LLM) de conteúdo estruturado/tabelas (responsabilidade determinística da aplicação) por meio de blocos `<!-- BEGIN-NOME -->` / `<!-- END-NOME -->`.
2. Introduzir a fase `EXTRACT_BACKLOG` como fase 1 do ciclo para extrair JSON estruturado de intervenções de backlog e sincronizar com o SQLite (`BacklogSyncService`).
3. Implementar o comando `mede-cli validate` (`BacklogReplayService` + `ConsistencyCheckerService`) para replay causal de entregas e auditoria de `situacao-atual.md`.
4. Consolidar autenticação avançada (`oauth` Device Code e PKCE, `adc`), multi-profile LLM dashboard, TUI (`src/cli/tui.tsx`) e auto-atualização (`mede-cli update`).

---

## 3. Tarefas Trabalhadas

| ID / Commit | Descrição | Status |
|---|---|---|
| `T01` (`308ef50`) | Adição de `projectName`, `clientName`, `supplierName` ao schema `mede.config.json` | Concluído |
| `T02` (`bca2e35`) | Placeholders escalares de metadados e estatísticas do ciclo no `PromptPlaceholderBuilder` | Concluído |
| `T03` (`f8932bf`) | Placeholders de tabelas filtradas de backlog (`entregues`, `pendentes`, `novos_ciclo`) | Concluído |
| `T04` (`f3bba7d`) | `PlaceholderBlockExtractor` e compressor de documentos antes do envio à LLM | Concluído |
| `T05` (`27bde8d`) | `DiffCoordinateTransformer` para recalcular coordenadas de diff do documento comprimido para o original | Concluído |
| `T06` (`468dfa8`) | `DeterministicChunkBuilder` com registro de placeholders estruturados | Concluído |
| `T07` (`5e85194`) | Integração do pipeline `BEGIN-END` na orquestração de `PhaseConversationService.sendMessage` | Concluído |
| `T08` (`bcaddcb`) | Marcadores `BEGIN-END` adicionados aos templates de `leg`, `situacao-atual` e `entendimento-inicial` | Concluído |
| `T09` (`0d29777`) | Fase `EXTRACT_BACKLOG` adicionada como primeira fase de cada ciclo | Concluído |
| `T10` (`da559dc`) | Comando `mede-cli validate` para verificação de consistência causal do backlog | Concluído |
| `v1.1.0-ARCH` | Reorganização final nas 5 camadas (`cli`, `application`, `domain`, `infrastructure`, `shared`) e renomeação `*-command.ts` | Concluído |
| `v1.1.1-LLM` | Dashboard `mede-cli llm`, correção de vazamento de endpoint entre perfis e 5 retries padrão | Concluído |
| `v1.2.0-UPD` | Comando `mede-cli update` e correções de vulnerabilidades de dependências npm (`v1.2.1`) | Concluído |

---

## 4. Decisões

### DEC-001 — Pipeline Híbrido: Compressão `BEGIN-END` + Rebasing de Diff + Chunks Determinísticos
- **Contexto:** Enviar tabelas completas de backlog para a LLM causava truncamento de linhas e alto consumo de tokens.
- **Alternativas avaliadas:**
  1. Aumentar `maxTokens` e reforçar prompts pedindo para não resumir tabelas.
  2. Comprimir blocos `<!-- BEGIN-* -->...<!-- END-* -->` antes de enviar à LLM, transformar as coordenadas do diff retornado (`DiffCoordinateTransformer`) e injetar as tabelas diretamente do SQLite (`DeterministicChunkBuilder`).
- **Decisão:** Adotar a alternativa 2.
- **Justificativa:** Garante 100% de precisão nos IDs e tabelas do backlog, reduz drasticamente o consumo de tokens e mantém os chunks determinísticos revisáveis no mesmo `ChangeSet`.
- **Impactos:** Criação de `placeholder-block-extractor.ts`, `diff-coordinate-transformer.ts` e `deterministic-chunk-builder.ts`.
- **Riscos:** Complexidade no cálculo de offset de linhas quando há múltiplos blocos comprimidos.
- **Validação:** Testes unitários dedicados para extração, transformação de coordenadas e integração no `PhaseConversationService`.

### DEC-002 — Fase `EXTRACT_BACKLOG` e Validação Causal (`mede-cli validate`)
- **Contexto:** Necessidade de extrair formalmente itens criados/alterados no ciclo antes de gerar os documentos derivados e auditar a integridade de `situacao-atual.md`.
- **Alternativas avaliadas:**
  1. Extrair backlog apenas via regex após a geração dos documentos Markdown.
  2. Adicionar `EXTRACT_BACKLOG` como fase 1 do ciclo (totalizando 12 fases internas no `CycleService`, sendo a fase 1 de indexação estruturada e as fases 2 a 12 os 11 documentos da metodologia) e criar `mede-cli validate` com replay causal.
- **Decisão:** Adotar a alternativa 2.
- **Justificativa:** Permite que todos os placeholders estatísticos e tabelas filtradas já estejam atualizados no SQLite antes da geração da ATA, ESM, LEG e Situação Atual, além de permitir auditoria determinística via `mede-cli validate [--strict]`.
- **Impactos:** `CycleService.begin` passa a registrar 12 fases (`EXTRACT_BACKLOG` + 11 fases documentais); criação de `BacklogReplayService` e `ConsistencyCheckerService`.
- **Riscos:** JSON inválido retornado pela LLM na fase `EXTRACT_BACKLOG`.
- **Validação:** Schema Zod (`ExtractBacklogResponseSchema`) com fallback seguro e testes em `consistency-checker-service.test.ts` e `backlog-replay-service.test.ts`.

---

## 5. Alterações Realizadas

- Implementação completa das tarefas `T01` a `T10` do plano de evolução estrutural.
- Reorganização das 5 camadas em `src/` e adição da TUI (`src/cli/tui.tsx`) e trilha de auditoria (`OperationalEvent`).
- Lançamento das versões `1.1.0`, `1.1.1`, `1.2.0` e `1.2.1`.

---

## 6. Testes, Lint, Build e Cobertura

- **Testes:** Suíte expandida com testes unitários, integração e E2E para todos os novos serviços (`backlog-replay`, `backlog-sync`, `consistency-checker`, `deterministic-chunk-builder`, `diff-coordinate-transformer`, `tui`).
- **Build & Lint:** Pipeline limpa sem warnings no `tsdown`, `eslint` e `tsc --noEmit`.

---

## 7. Pendências

- O runtime em Node.js + `better-sqlite3` ainda exige Node ≥ 20 e toolchain nativa em ambientes sem binário pré-compilado.
- O uso do `mede-cli` dentro de agentes de IA (Claude Code, Cursor, Antigravity, VS Code) exige configuração duplicada de `api_key`/OAuth e realiza chamadas externas de LLM redundantes, quando o próprio agente hospedeiro já possui uma LLM ativa. (Motivação para a **v2.0 em Go + MCP `stdio`**).

---

## 8. Insumos para MEDE

- `CHANGELOG.md` (versões `1.1.0` a `1.2.1`).
- `arquitetura.md` e `specs.md`.
