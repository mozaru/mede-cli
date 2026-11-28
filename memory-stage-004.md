# Memory Stage 004 — Definição Arquitetural e Planejamento do MEDE-CLI v2.0 (Go + MCP `stdio` + Inversão de Controle de LLM)

**Data de abertura:** 2026-11-28  
**Ciclo:** 004  
**Status:** Concluído (Sprint 1 / Épico 1 implementado e validado em Go)

---

## 1. Contexto do Ciclo

A versão 1.x do **MEDE-CLI** (construída em TypeScript/Node.js com `better-sqlite3`) validou com sucesso toda a metodologia MEDE: o pipeline causal de 12 fases (`EXTRACT_BACKLOG` + 11 fases documentais), o motor transacional de `ChangeSets` e `ChangeChunks`, o snapshot com commit/rollback, a separação entre texto narrativo e blocos determinísticos `<!-- BEGIN-* -->` / `<!-- END-* -->` e a auditoria causal via `mede-cli validate`.

Contudo, a operação em projetos reais evidenciou duas limitações estruturais da v1.x:
1. **Atrito de Runtime e Distribuição:** A exigência de Node.js ≥ 20 e compilação nativa C++/Python do `better-sqlite3` dificulta a instalação limpa em diferentes ambientes.
2. **Problema da "Dupla LLM" e Dependência de API Key:** O `mede-cli` é frequentemente acionado por agentes de IA que já estão rodando em uma IDE/CLI autenticada (Claude Code, Cursor, Antigravity, Windsurf, VS Code Copilot, Codex). Exigir que o `mede-cli` possua sua própria `api_key` (ou fluxo OAuth) para chamar uma segunda LLM via HTTP gera custo duplicado, configuração redundante e latência extra.

Para resolver definitivamente ambos os pontos, este ciclo define a **Versão 2.0 do MEDE-CLI**, reescrita integralmente em **Go** no mesmo repositório (encerrando o ciclo de vida da v1.x em Node.js), mantendo todos os comandos, documentos gerados e garantias metodológicas existentes, e introduzindo um **Servidor MCP `stdin/stdout`** e um **Modo Guiado (Inversão de Controle)** que dispensam `api_key`.

---

## 2. Objetivos

1. Documentar todas as decisões arquiteturais e operacionais da versão **2.0** do MEDE-CLI.
2. Preservar 100% da compatibilidade funcional e metodológica da v1.2.1: mesmos comandos CLI, mesmos documentos gerados (`entendimento-inicial.md`, `ata-*`, `adr-*`, `esm-*`, `leg-*`, `requisitos-funcionais.md`, `requisitos-nao-funcionais.md`, `modelo-de-dados.md`, `cronograma.md`, `visao-e-escopo.md`, `readme.md`, `situacao-atual.md`), mesma arquitetura em 5 camadas e mesmo pipeline determinístico `BEGIN-END`.
3. Especificar a arquitetura de **Inversão de Controle (Agent-Guided Mode)** tanto via **MCP `stdio` (`mede-cli mcp`)** quanto via **CLI (`mede-cli cycle` + `mede-cli submit`)**, onde o `mede-cli` orienta a LLM hospedeira com os prompts e a ordem exata das fases enquanto retém 100% da validação, geração de diffs, criação e manutenção dos arquivos.
4. Decompor toda a construção e migração para o MEDE-CLI v2.0 em Go no arquivo `tarefas.md`, seguindo rigorosamente as regras de planejamento e identificação formal da metodologia MEDE (`DEI-20261128-001-<NAT>-BLI-<NNNN>`).

---

## 3. Tarefas Trabalhadas

- Reconstrução documental dos ciclos anteriores (`memory-stage-001.md`, `memory-stage-002.md`, `memory-stage-003.md`) e criação do `rastreamento.md`.
- Definição arquitetural completa do MEDE-CLI v2.0 (registrada nas decisões `DEC-001` a `DEC-006` abaixo).
- Elaboração do plano completo de execução em `tarefas.md` com épicos, sprints, tarefas de até 6h, estimativas, complexidade para LLM e IDs MEDE formais.

---

## 4. Decisões

### DEC-001 — Reescrita Completa em Go no Mesmo Repositório e Encerramento da v1.x (Node/TS)
- **Contexto:** Necessidade de distribuir o `mede-cli` como um binário nativo único, rápido, multiplataforma (Windows, Linux, macOS) e sem dependências de runtime externo (Node.js) ou compilação C++ (`better-sqlite3`).
- **Alternativas avaliadas:**
  1. Manter Node.js/TypeScript e tentar empacotar com `pkg`/Single Executable Applications.
  2. Criar um novo repositório separado ou branch paralela mantendo a v1.x viva.
  3. Reescrever em **Go** (última versão estável) diretamente na branch principal deste repositório, aposentando definitivamente a base TypeScript/Node.js da v1.x.
- **Decisão:** Adotar a alternativa 3. A v1.x morre e o repositório passa a abrigar exclusivamente o projeto Go da v2.0, preservando a arquitetura em 5 camadas (`internal/domain`, `internal/application`, `internal/infrastructure`, `internal/interface/{cli,mcp,tui}`, `internal/shared`) e embutindo os assets de `locales/` no binário via `//go:embed`.
- **Justificativa:** Go compila para um único executável estático com inicialização instantânea (< 50ms, atendendo com folga ao `RNF-001`), possui excelente ecossistema para CLI/TUI e permite distribuir tanto binários diretos (GitHub Releases / GoReleaser) quanto manter o wrapper no `npm` (`npm i -g mede-cli`).
- **Impactos:** Substituição de `src/`, `package.json` (de runtime TS) e `tsconfig.json` por `go.mod`, `cmd/mede-cli/main.go` e pacotes em `internal/`.
- **Riscos:** Garantir paridade comportamental nos parsers de Markdown, no algoritmo de diff por linhas e no pipeline `BEGIN-END`.
- **Validação:** Portabilidade completa dos cenários de teste unitários, de integração e E2E da v1.2.1 para `go test ./...`.

### DEC-002 — Operação Híbrida de LLM: Modo Autônomo (Com API Key) vs. Modo Guiado (Sem API Key via MCP `stdio` ou CLI)
- **Contexto:** Quando o `mede-cli` é executado por um agente de IA (via MCP ou terminal), o agente chamador já é uma LLM capaz de processar os prompts metodológicos. Porém, quando um humano executa o `mede-cli` diretamente no terminal sem agente hospedeiro, o suporte a provedores configurados continua útil.
- **Alternativas avaliadas:**
  1. Remover completamente o suporte a chamadas diretas de LLM e operar apenas via MCP.
  2. **Modo Híbrido (Opção B):**
     - **Com `llm` configurado (API Key / OAuth / ADC / Ollama):** O `mede-cli` faz as chamadas HTTP diretamente para o provedor configurado, funcionando de forma 100% autônoma como na v1.x.
     - **Sem API Key (Modo Guiado — MCP `stdio` ou CLI `--guided`):** O `mede-cli` **não chama nenhuma LLM externa**. Ele atua como máquina de estados e orquestrador causal: monta o `systemPrompt`, o `userPrompt` (com os placeholders escalares, tabelas filtradas e documento alvo comprimido via `BEGIN-END`) e os documentos de entrada exigidos pela fase atual, e **devolve esse pacote de instruções para a LLM chamadora** executar e submeter a proposta de volta ao `mede-cli`.
- **Decisão:** Adotar a alternativa 2 (Modo Híbrido).
- **Justificativa:** Elimina a necessidade de `api_key` para 100% dos usuários que usam agentes/IDEs com IA (via MCP `stdio` ou CLI), sem quebrar fluxos legados ou execuções autônomas com chave configurada ou Ollama local.
- **Impactos:**
  - Adição do subcomando `mede-cli mcp` (servidor MCP JSON-RPC 2.0 sobre `stdin/stdout`).
  - Adição do comando `mede-cli submit [-f <arquivo> | --stdin | -c <conteudo>]` na CLI para receber a resposta gerada pela LLM hospedeira quando operando sem API Key via terminal.
  - Detecção automática: se `mede-cli cycle`, `approve`, `refine` ou `retry` forem chamados sem credencial de LLM configurada (ou com `--guided`), o comando prepara a fase e retorna o payload de orientação (`GuidedPhasePrompt`) em texto ou `--json`.
- **Riscos:** Poluição do stdout no modo MCP caso algum log seja impresso fora do protocolo JSON-RPC.
- **Validação:** No modo `mede-cli mcp`, todo log operacional vai estritamente para `stderr` (ou arquivo), reservando `stdout` exclusivamente para frames JSON-RPC 2.0 do protocolo MCP.

### DEC-003 — Isolamento de Contexto por Fase e Orientação de Subagente Efêmero
- **Contexto:** Um ciclo completo da MEDE possui 12 fases internas (`EXTRACT_BACKLOG` + 11 documentos). Se o agente hospedeiro acumular na mesma janela de contexto todas as 12 rodadas de prompts e documentos completos, haverá desperdício severo de tokens e degradação de atenção da LLM.
- **Alternativas avaliadas:**
  1. Deixar o agente hospedeiro acumular todo o histórico na conversa principal.
  2. O próprio `mede-cli` controlar a janela mínima de contexto (via `PhaseDependencyPolicy` + compressão `BEGIN-END`) e incluir no retorno de cada fase uma **diretriz explícita de isolamento de contexto** para o agente chamador.
- **Decisão:** Adotar a alternativa 2.
- **Justificativa:** O `mede-cli` já sabe exatamente quais documentos cada fase precisa (ex: `requisitos-funcionais.md` recebe apenas `ATA + ADR`; `readme.md` recebe apenas `ATA + ADR + visao-e-escopo.md`). Portanto, a LLM não precisa manter memória das fases anteriores.
- **Impactos:** Cada payload de orientação (`GuidedPhasePrompt`) retornado pelo MCP ou pela CLI inclui:
  - `contextIsolationInstruction`: instrução explícita orientando o agente hospedeiro a processar a fase de forma **stateless/isolada** (preferencialmente delegando a geração do prompt da fase a um subagente efêmero sem histórico anterior, ou descartando o contexto das fases passadas) e submeter apenas a saída estruturada para `mede_submit_proposal` / `mede-cli submit`.
- **Riscos:** Agentes que não suportam subagentes executarem na thread principal.
- **Validação:** Mesmo na thread principal, os prompts retornados pelo `mede-cli` já enviam os documentos comprimidos (`BEGIN-END`), mantendo o payload enxuto.

### DEC-004 — Loop Automático (`approve -a`) Orientado pelo `mede-cli` no Modo sem API Key
- **Contexto:** Quando o usuário ou o `harness.md` aciona `approve -a` (auto-approve), na v1.x com API Key o próprio `mede-cli` fazia um loop `for` interno chamando a LLM para todas as fases seguintes. No modo sem API Key (MCP ou CLI guiada), quem executa a inferência é a LLM externa.
- **Alternativas avaliadas:**
  1. Exigir que a LLM chame `submit`, depois `apply -a`, depois `approve` manualmente em cada uma das 12 fases (36 chamadas de tool).
  2. Quando `autoMode == "APPROVE_ALL"` estiver ativo (via `mede-cli approve -a`, `mede-cli cycle --auto-approve` ou tool MCP `mede_approve` com `all: true`), a própria submissão válida (`mede_submit_proposal` / `mede-cli submit`) **já aplica automaticamente todos os chunks, aprova a fase $N$, avança para a fase $N+1$ e retorna imediatamente o prompt da fase $N+1$** com a instrução imperativa: *"AUTO-LOOP ATIVO: Fase N aprovada e persistida. Execute imediatamente a Fase N+1 abaixo e chame `mede_submit_proposal` até que `cycleStatus` seja `AWAITING_COMMIT`"*.
- **Decisão:** Adotar a alternativa 2.
- **Justificativa:** Reduz o ciclo completo em modo auto-approve para exatamente 1 submissão por fase, mantendo 100% da validação determinística, cálculo de coordenadas `BEGIN-END`, criação de arquivos e persistência no SQLite sob controle estrito do `mede-cli`.
- **Impactos:** `SubmitProposal` verifica `cycle.AutoMode == "APPROVE_ALL"`: se a resposta da LLM passar na validação de schema/diff, o serviço executa `ApplyAll` -> `ApprovePhase` -> `NextPhase` atomicamente e devolve o próximo `GuidedPhasePrompt` (ou o estado final `AWAITING_COMMIT` orientando a rodar `validate` e `commit`).
- **Riscos:** Caso a LLM envie um diff malformado no meio do loop automático, o loop não pode corromper o ciclo.
- **Validação:** Se a validação do diff/JSON falhar no `submit`, o `mede-cli` **não avança a fase**, preserva o estado atual e retorna erro estruturado detalhando a falha de formato para que a LLM corrija e reenvie a mesma fase.

### DEC-005 — Preservação Integral dos Documentos Gerados e do Pipeline Determinístico
- **Contexto:** Garantir que a mudança tecnológica para Go e a adição do MCP não alterem nenhum contrato documental da metodologia MEDE.
- **Alternativas avaliadas:**
  1. Mudar o formato dos documentos ou pedir que a LLM edite os arquivos diretamente.
  2. Manter **exatamente os mesmos documentos gerados**, os mesmos templates em `locales/`, o mesmo formato de diff (`ChangeSet` / `ChangeChunk`) e o mesmo pipeline determinístico (`EXTRACT_BACKLOG`, compressão `BEGIN-END`, `DiffCoordinateTransformer`, `DeterministicChunkBuilder` e `ConsistencyChecker`).
- **Decisão:** Adotar a alternativa 2. A LLM hospedeira **jamais escreve diretamente nos arquivos de `docs/`**; ela apenas devolve a resposta do prompt para o `mede-cli`, que valida, reconstrói os blocos determinísticos `BEGIN-END` a partir do SQLite e grava os arquivos no disco.
- **Justificativa:** Preserva o ativo central do produto: governança metodológica determinística e auditável.
- **Impactos:** Portabilidade fiel de todas as regras de domínio e templates de `locales/pt-BR` e `locales/en-US` para Go.
- **Riscos:** Nenhum.
- **Validação:** Testes de completude documental e validação causal (`mede-cli validate --strict`).

### DEC-006 — Stack Técnica em Go: SQLite Pure-Go (`WAL`), Cobra e Charmbracelet (Bubble Tea + Lipgloss)
- **Contexto:** Escolha das bibliotecas Go para substituir `commander`, `React/Ink` e `better-sqlite3` sem introduzir dependência de CGO e garantindo acesso concorrente seguro entre o servidor MCP `stdio` (processo contínuo) e comandos CLI avulsos no terminal.
- **Alternativas avaliadas:**
  1. `mattn/go-sqlite3` (exige CGO e compilador C) + CLI manual.
  2. `modernc.org/sqlite` (Go puro, zero CGO) + `spf13/cobra` (CLI) + `charmbracelet/bubbletea` & `lipgloss` (TUI e REPL).
- **Decisão:** Adotar a alternativa 2, configurando toda conexão SQLite em `.mede/mede.db` com:
  - `PRAGMA foreign_keys = ON;`
  - `PRAGMA journal_mode = WAL;`
  - `PRAGMA busy_timeout = 5000;`
- **Justificativa:** `modernc.org/sqlite` permite cross-compilation pura (`CGO_ENABLED=0`) para Windows, Linux e macOS; o modo `WAL` com `busy_timeout` garante que o daemon MCP `stdio` e o terminal do usuário operem simultaneamente sobre `.mede/mede.db` sem erro de `SQLITE_BUSY`; `cobra` e `bubbletea`/`lipgloss` são o padrão da indústria em Go para CLIs e TUIs modernas.
- **Impactos:** Definição da árvore de dependências no `go.mod` e arquitetura de portas e adaptadores em `internal/`.
- **Riscos:** Tamanho do binário com `modernc.org/sqlite` (~15-20MB, totalmente aceitável para CLI moderna).
- **Validação:** Testes de concorrência SQLite (múltiplas conexões simultâneas lendo/escrevendo em `.mede/mede.db`) e build multiplataforma com `CGO_ENABLED=0`.

---

## 5. Alterações Realizadas Neste Momento do Ciclo

1. Criação de `memory-stage-001.md` (reconstrução histórica do Ciclo 001 — Kick-off e v0.1.0).
2. Criação de `memory-stage-002.md` (reconstrução histórica do Ciclo 002 — Consolidação da v1.0.0).
3. Criação de `memory-stage-003.md` (reconstrução histórica do Ciclo 003 — Pipeline `BEGIN-END`, `validate`, TUI e releases v1.1.0 a v1.2.1).
4. Criação de `rastreamento.md` consolidando os Ciclos 001 a 004.
5. Criação deste `memory-stage-004.md` formalizando a concepção e todas as decisões da v2.0.
6. Criação de `tarefas.md` com o plano completo de execução para a construção/migração da v2.0 em Go com IDs MEDE formais.
7. **Implementação da Sprint 1 / Épico 1 (`DEI-20261128-001-AR-BLI-0001` a `0005`):**
   - `go.mod`, `go.sum`, `cmd/mede-cli/main.go`, `locales/embed.go`.
   - `internal/domain/{entities,enums,interfaces}` e `internal/shared/{logger,path_safety,i18n,config_schema}.go`.
   - `internal/infrastructure/llm/prompts_provider.go` (carregamento via `//go:embed`).
   - `internal/infrastructure/db/{connection_factory,migrations,unit_of_work}.go` (`modernc.org/sqlite`, `WAL`, `busy_timeout=5000`).
   - `internal/infrastructure/repositories/{filesystem,project,backlog,cycle}_repositories*.go`.
   - `internal/interface/cli/{root,output,error_handler}.go`.

---

## 6. Testes, Lint, Build e Cobertura

- `CGO_ENABLED=0 go vet ./...` — passou sem erros.
- `CGO_ENABLED=0 go test ./...` — todos os 5 pacotes de teste passaram (`db`, `llm`, `repositories`, `cli`, `shared`), incluindo testes de concorrência WAL e `UnitOfWork` rollback.
- `CGO_ENABLED=0 go build -o bin/mede-cli.exe ./cmd/mede-cli` — binário compilado e validado (`mede-cli version 2.0.0`).

---

## 7. Pendências

- Executar a Sprint 2 / Épico 2 no Ciclo 005 (`DEI-20261128-001-RF-BLI-0006` a `0010`).

---

## 8. Insumos para MEDE

- Decisões `DEC-001` a `DEC-006` deste documento (insumo direto para geração da futura ATA e ADR da v2.0 no fechamento do ciclo).
- Plano de execução detalhado em `tarefas.md`.
