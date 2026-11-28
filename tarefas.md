# Plano de Execução — MEDE-CLI v2.0 (Go + MCP `stdio` + Modo Guiado sem API Key)

## Resumo Executivo

- **Número total de épicos:** 6
- **Número total de sprints:** 6 (sprints de 1 semana)
- **Número total de tarefas:** 30
- **Esforço total estimado:** 129 horas
- **Duração estimada:** 6 semanas (considerando 1 desenvolvedor sênior / agente dedicado a ~21,5h efetivas planejadas por semana com margem operacional para revisão, integração e testes)
- **Principais premissas:**
  1. **Morte da v1.x (Node.js/TypeScript) no mesmo repositório:** A versão 2.0 substitui integralmente a árvore TypeScript por **Go** (última versão estável), mantendo a **Arquitetura em 5 Camadas** (`internal/domain`, `internal/application`, `internal/infrastructure`, `internal/interface/{cli,mcp,tui}`, `internal/shared`) e entrypoint em `cmd/mede-cli/main.go`.
  2. **Compatibilidade total de comandos e documentos:** Todos os comandos existentes da CLI (`init`, `cycle`, `status`, `approve`, `reject`, `refine`, `reset`, `retry`, `commit`, `rollback`, `pending`, `apply`, `discard`, `files`, `cat`, `diff`, `validate`, `config`, `llm`, `update`) e todos os 12 passos do ciclo (`EXTRACT_BACKLOG` + 11 documentos: `ata-*`, `adr-*`, `esm-*`, `leg-*`, `requisitos-funcionais.md`, `requisitos-nao-funcionais.md`, `modelo-de-dados.md`, `cronograma.md`, `visao-e-escopo.md`, `readme.md`, `situacao-atual.md`) permanecem idênticos.
  3. **Operação Híbrida de LLM (Com API Key vs. Sem API Key / Modo Guiado):**
     - Quando o projeto possuir provedor `llm` configurado com credenciais válidas (API Key, OAuth, ADC ou Ollama local) e for chamado pela CLI tradicional, o `mede-cli` executa as chamadas HTTP diretamente como na v1.x.
     - Quando executado via **Servidor MCP `stdin/stdout` (`mede-cli mcp`)** ou via **CLI sem API Key (`--guided` / `llm.auth: "agent"` + `mede-cli submit`)**, o `mede-cli` **não chama nenhuma LLM externa**: ele monta o contexto mínimo da fase (`PhaseDependencyPolicy` + compressão de blocos `<!-- BEGIN-* -->` / `<!-- END-* -->`), retorna os prompts (`system` + `user`) e instruções de isolamento de contexto para a LLM hospedeira, e assume 100% da validação, cálculo de coordenadas de diff, injeção de tabelas determinísticas e persistência no SQLite e no filesystem.
  4. **Loop Automático (`approve -a`) no Modo Guiado:** Quando o modo auto-approve estiver ativo sem API Key, cada chamada válida de submissão da LLM (`mede_submit_proposal` no MCP ou `mede-cli submit` na CLI) já aplica os chunks, aprova a fase atual, avança o ciclo e retorna imediatamente o prompt da próxima fase até atingir `AWAITING_COMMIT`.

---

## Estratégia de Execução

- **Ordem adotada:**
  1. Fundação do módulo Go, embutimento dos assets `locales/` via `//go:embed`, entidades/contratos de domínio e camada de infraestrutura SQLite Pure-Go (`modernc.org/sqlite` em modo `WAL` com `busy_timeout=5000`) + Filesystem seguro (`path-safety`).
  2. Primeira fatia vertical funcional logo na Sprint 2: comandos `config`, `init` (reconstrução de estado a partir de `entendimento-inicial.md` e `situacao-atual.md`), `status`, `files`, `cat`, `diff` e motor de diffs/blocos determinísticos `BEGIN-END`.
  3. Núcleo transacional do ciclo (`CycleService` e `PhaseConversationService`), cobrindo snapshot, fases 1 a 12, `pending`/`apply`/`discard`, `approve`/`reject`/`refine`, `commit`/`rollback` e `validate` causal.
  4. Inversão de Controle (Modo Guiado sem API Key), comando `mede-cli submit` e Servidor MCP `stdin/stdout` (`mede-cli mcp`) com suporte ao loop automático `approve -a` e orientação de isolamento de contexto por fase.
  5. Provedores HTTP de LLM opcionais (OpenAI-compatible, Anthropic, Gemini, Ollama, Azure, OAuth/ADC) para o modo autônomo com API Key + interface interativa TUI/REPL com Charmbracelet (`bubbletea` + `lipgloss`).
  6. Remoção definitiva do código legado TypeScript/Node.js, auto-atualização (`mede-cli update`), empacotamento multiplataforma (GoReleaser + wrapper npm), CI/CD e validação E2E completa.
- **Estratégia de entrega vertical:** Cada sprint entrega binários Go compiláveis (`go build ./cmd/mede-cli`) com comandos reais funcionando de ponta a ponta sobre o banco SQLite `.mede/mede.db` e o sistema de arquivos.
- **Estratégia de testes:** Testes unitários e de integração em Go (`go test -race -cover ./...`) criados na mesma tarefa de cada componente, utilizando bancos SQLite em memória ou diretórios temporários isolados (`t.TempDir()`), além de testes E2E da CLI e do servidor MCP `stdio` (simulando cliente JSON-RPC via pipes `stdin/stdout`).
- **Estratégia de ambientes:** Compilação estática com `CGO_ENABLED=0` para Windows, Linux e macOS, com pipeline de verificação reproduzível via GitHub Actions e Docker.

---

## Épico 1 — Fundação Go, Domínio MEDE, Persistência SQLite WAL e Filesystem Seguro

### Objetivo
Estabelecer a fundação arquitetural de 5 camadas em Go, embutir os prompts e traduções (`locales/`) no binário, modelar todas as entidades e contratos do domínio MEDE e implementar a persistência transacional SQLite (`modernc.org/sqlite` em modo `WAL`) e o repositório de arquivos com contenção de caminhos (`path-safety`).

### Valor entregue
Binário único em Go (`mede-cli`) capaz de inicializar o banco `.mede/mede.db` com concorrência segura (`WAL` + `busy_timeout`), carregar configurações `mede.config.json`, resolver prompts multilíngues embutidos e manipular arquivos Markdown com proteção contra path traversal.

### Escopo
- Inicialização do módulo Go (`go.mod`), estrutura de diretórios nas 5 camadas e CLI base com `spf13/cobra` e flag global `--json`.
- Embutimento de `locales/pt-BR` e `locales/en-US` com `embed.FS` e motor de `i18n`.
- Entidades de domínio, enums, parser/validador de `mede.config.json` e interfaces de repositórios/serviços.
- Conexão SQLite Pure-Go (`modernc.org/sqlite`), `PRAGMA journal_mode=WAL`, `PRAGMA busy_timeout=5000`, `UnitOfWork` reentrante e migrations versionadas (`PRAGMA user_version`).
- Implementação de todos os repositórios SQLite e do `FileSystemRepository` com `path-safety`.

### Requisitos atendidos
`RF-001`, `RF-002`, `RF-003`, `RF-021` a `RF-029`, `RF-038`, `RF-039`, `RF-040`, `RF-041`, `RF-042`, `RNF-001`, `RNF-002`, `RNF-009`, `RNF-015`, `RNF-016`, `RNF-021`, `RNF-022`, `RNF-024`, `RNF-025`, `RNF-029`.

### Dependências
Nenhuma.

### Critérios de conclusão
- `go build ./cmd/mede-cli` e `go test -race ./...` executam com sucesso com `CGO_ENABLED=0`.
- Banco `.mede/mede.db` é criado automaticamente com schema v2 completo, modo `WAL` ativo e suporte a leituras/escritas concorrentes.
- Todos os 24 prompts e templates de `locales/` são carregados do binário sem depender de arquivos externos no disco.

---

### Sprint 1 — Fundação em Go, Domínio, Config, Prompts Embutidos e Repositórios SQLite/FS

#### Objetivo
Entregar a espinha dorsal do projeto Go compilável, com domínio, `embed.FS` de prompts/i18n, validação de configuração, banco SQLite em modo `WAL` e repositórios testados.

#### Entregável
Binário `mede-cli` respondendo a `--version`, `--help`, `--json` e camada de infraestrutura (SQLite + Filesystem + Prompts) 100% validada por testes automatizados.

#### Esforço planejado
22 horas.

#### Critérios de conclusão
- Todas as 5 tarefas da Sprint 1 concluídas com testes passando em `go test ./...`.
- Zero dependência de CGO (`CGO_ENABLED=0`).

#### Tarefas

##### `DEI-20261128-001-AR-BLI-0001` Inicializar módulo Go, arquitetura em 5 camadas, Cobra CLI base e presenter `--json`

**Objetivo:**
Criar a estrutura de pacotes Go seguindo as 5 camadas arquiteturais do projeto, configurar o entrypoint `cmd/mede-cli/main.go` com `spf13/cobra`, tratamento global de erros, logger em `stderr` e presenter de saída texto/JSON (`--json`).

**Contexto:**
Na v2.0, o `mede-cli` passa a ser um binário Go que opera tanto como CLI tradicional quanto como servidor MCP `stdio`. O logger deve escrever exclusivamente em `os.Stderr` (controlado por `MEDE_DEBUG` / `MEDE_LOG_LEVEL`) para nunca contaminar o `stdout` quando `--json` ou `mcp` estiverem ativos.

**Descrição:**
1. Inicializar `go.mod` (`github.com/mozaru/mede-cli`) e estruturar os diretórios:
   - `cmd/mede-cli/` (entrypoint)
   - `internal/domain/{entities,enums,interfaces}`
   - `internal/application/services`
   - `internal/infrastructure/{db,repositories,llm}`
   - `internal/interface/{cli,mcp,tui}`
   - `internal/shared`
2. Implementar o comando raiz Cobra com `--version` (incluindo build timestamp), flag global `--json`, presenter de saída (`{"ok":true,"output":...}` / `{"ok":false,"error":...}`) e tratador global de erros com exit code != 0.

**Escopo técnico provável:**
`go.mod`, `cmd/mede-cli/main.go`, `internal/interface/cli/root.go`, `internal/interface/cli/output.go`, `internal/interface/cli/error_handler.go`, `internal/shared/logger.go`.

**Requisitos relacionados:**
`RF-044`, `RF-046`, `RNF-001`, `RNF-017`, `RNF-024`, `RNF-025`, `RNF-029`.

**Dependências:**
Nenhuma.

**Estimativa:** 4 horas

**Complexidade para LLM:** LLM-1 — Estrutura inicial bem definida e contratos de saída `--json` idênticos aos existentes em `src/cli/output.ts`.

**Critérios de aceite:**
- `CGO_ENABLED=0 go build ./cmd/mede-cli` gera o executável sem erros.
- `mede-cli --version` exibe versão `2.0.0` e timestamp de build.
- Flag `--json` formata sucessos e erros no envelope JSON padronizado.
- Logs de diagnóstico são emitidos apenas em `stderr`.

**Testes esperados:**
- Testes unitários para presenter de saída texto/JSON, logger e captura de erros da CLI.

**Validação:**
- Executar `go test ./internal/interface/cli/... ./internal/shared/...` e validar saída do binário.

---

##### `DEI-20261128-001-AR-BLI-0002` Modelar entidades de domínio, enums, interfaces e validação de `mede.config.json`

**Objetivo:**
Portar todas as entidades, enums, modelos de ciclo e interfaces de repositórios/serviços para `internal/domain`, além do parser e validador completo do `mede.config.json` com defaults em `internal/shared`.

**Contexto:**
O domínio do MEDE-CLI é puro e desacoplado de infraestrutura. O schema de `mede.config.json` deve manter compatibilidade total com os campos atuais (`projectName`, `clientName`, `supplierName`, `language`, `docsRoot`, `directories`, `fileNames`, `prefixes`, `shortDescriptionSlug`, `llm`, `prompts`, `systemPrompts`) e adicionar suporte explícito ao modo guiado (`llm.auth: "agent"` ou ausência de bloco `llm`/credenciais).

**Descrição:**
1. Definir structs em `internal/domain/entities`: `Project`, `ProjectConfig`, `Cycle`, `Phase`, `CycleArtifact`, `PhaseConversation`, `PhaseAttachment`, `ChangeSet`, `ChangeChunk`, `BacklogItem`, `BacklogInterventionCounters`, `LlmProfile`, `OperationalEvent`, `MedeConfigModel` e `GuidedPhasePrompt` (struct de orientação para LLM no modo sem API Key).
2. Definir enums em `internal/domain/enums`: `BacklogStatus` (com função `NormalizeStatus`), naturezas (`RF`, `NF`, `RN`, `UX`, `OP`, `AR`), tipos de intervenção (`BLI`, `COR`, `AJU`, `EVO`) e status de ciclo/fase/chunk.
3. Definir as interfaces de repositórios e serviços em `internal/domain/interfaces`.
4. Implementar `ParseMedeConfig` e geração de template default de `mede.config.json` com validação detalhada por campo.

**Escopo técnico provável:**
`internal/domain/entities/*.go`, `internal/domain/enums/*.go`, `internal/domain/interfaces/*.go`, `internal/shared/config_schema.go`.

**Requisitos relacionados:**
`RF-002`, `RF-003`, `RF-039`, `RF-040`, `RF-041`, `RNF-029`.

**Dependências:**
`DEI-20261128-001-AR-BLI-0001`.

**Estimativa:** 4 horas

**Complexidade para LLM:** LLM-1 — Mapeamento direto 1:1 das entidades de `src/domain/` e do schema de `src/shared/mede-config-schema.ts`.

**Critérios de aceite:**
- `ParseMedeConfig` aceita configurações parciais aplicando todos os defaults de diretórios, nomes de arquivos e prefixos.
- `ParseMedeConfig` funciona sem erro quando nenhuma `apiKey` está configurada, habilitando o modo guiado por agente.
- Mensagens de erro de validação indicam exatamente o campo inválido.

**Testes esperados:**
- Testes unitários cobrindo parsing de configuração completa, parcial, sem bloco `llm`, com perfis por fase e com campos inválidos.

**Validação:**
- Executar `go test ./internal/domain/... ./internal/shared/...`.

---

##### `DEI-20261128-001-AR-BLI-0003` Embutir `locales/` via `//go:embed` e implementar provedor de prompts e `i18n`

**Objetivo:**
Embutir todos os arquivos de `locales/pt-BR` e `locales/en-US` dentro do binário Go utilizando `embed.FS`, implementando o serviço de internacionalização (`I18n`) e o `LlmPromptsProvider` com resolução de `{{DIFF_RULES}}` e `{{TEMPLATE}}`.

**Contexto:**
Na v1.x, os prompts e traduções em `locales/` eram lidos do filesystem relativo ao pacote npm. Em Go, embuti-los via `embed.FS` garante que o binário único funcione em qualquer diretório de trabalho sem depender de arquivos externos.

**Descrição:**
1. Criar pacote de assets embutidos (`locales/embed.go` ou `internal/shared/assets`) exportando `embed.FS` com `locales/pt-BR/**` e `locales/en-US/**`.
2. Implementar `I18n` em `internal/shared/i18n.go` com suporte a troca dinâmica de idioma (`pt-BR`, `en-US`), interpolação de parâmetros `{param}` e fallback seguro.
3. Implementar `LlmPromptsProvider` em `internal/infrastructure/llm/prompts_provider.go` carregando os 13 system prompts, 13 user prompts, templates documentais e fragmento `diff-rules.md` para o idioma configurado no projeto.

**Escopo técnico provável:**
`locales/embed.go`, `internal/shared/i18n.go`, `internal/infrastructure/llm/prompts_provider.go`.

**Requisitos relacionados:**
`RF-040`, `RF-041`, `RNF-022`, `RNF-028`.

**Dependências:**
`DEI-20261128-001-AR-BLI-0002`.

**Estimativa:** 4 horas

**Complexidade para LLM:** LLM-1 — Os arquivos em `locales/` já existem no repositório; basta embuti-los e portar a lógica de substituição de `{{DIFF_RULES}}` e `{{TEMPLATE}}`.

**Critérios de aceite:**
- Todos os prompts de sistema e de usuário (incluindo `extractBacklog`, `meeting`, `architecturalDecisions`, `systemMaintenanceSpecifications`, `deliveryLog`, `functionalRequirements`, `nonFunctionalRequirements`, `dataModel`, `timeline`, `scopeAndVision`, `readme`, `currentState`, `initialUnderstanding`) são resolvidos corretamente em `pt-BR` e `en-US`.
- Placeholders de template (`{{DIFF_RULES}}` e `{{TEMPLATE}}`) são expandidos sem sobras.

**Testes esperados:**
- Testes unitários verificando que nenhum dos 26 prompts em `pt-BR` e `en-US` retorna vazio ou contém `{{TEMPLATE}}` / `{{DIFF_RULES}}` não resolvido.

**Validação:**
- Executar `go test ./internal/shared/... ./internal/infrastructure/llm/...`.

---

##### `DEI-20261128-001-AR-BLI-0004` Implementar fábrica de conexão SQLite Pure-Go (`WAL`), migrations e `UnitOfWork`

**Objetivo:**
Implementar a camada de banco de dados em `internal/infrastructure/db` utilizando `modernc.org/sqlite` (sem CGO), configurada com `WAL`, `busy_timeout=5000`, `foreign_keys=ON`, migrations versionadas via `PRAGMA user_version` e `UnitOfWork` transacional reentrante.

**Contexto:**
Na v2.0, o servidor MCP (`mede-cli mcp`) pode estar aberto continuamente enquanto o usuário ou agente executa comandos CLI (`mede-cli status`, `mede-cli diff`) em paralelo. O modo `WAL` com `busy_timeout` e transações curtas é essencial para evitar bloqueios (`SQLITE_BUSY`), além de manter 100% de compatibilidade com o schema SQLite existente em `.mede/mede.db`.

**Descrição:**
1. Implementar `SqliteConnectionFactory` com suporte a arquivo físico (`.mede/mede.db`) e modo `:memory:` para testes.
2. Aplicar pragmas obrigatórios na abertura de conexão: `PRAGMA foreign_keys = ON;`, `PRAGMA journal_mode = WAL;` (quando em disco) e `PRAGMA busy_timeout = 5000;`.
3. Portar as migrations 1 (schema inicial com todas as tabelas: `Project`, `ProjectConfig`, `LlmProfile`, `Backlog`, `BacklogInterventionCounters`, `Cycle`, `Phase`, `CycleArtifact`, `PhaseConversation`, `PhaseAttachment`, `ChangeSet`, `ChangeChunk`) e 2 (`OperationalEvent`), controladas por `PRAGMA user_version`.
4. Implementar `UnitOfWork` com suporte a transações aninhadas/reentrantes (`Transactional(fn)`).

**Escopo técnico provável:**
`internal/infrastructure/db/connection_factory.go`, `internal/infrastructure/db/migrations.go`, `internal/infrastructure/db/unit_of_work.go`.

**Requisitos relacionados:**
`RF-001`, `RF-038`, `RNF-002`, `RNF-009`, `RNF-010`, `RNF-022`.

**Dependências:**
`DEI-20261128-001-AR-BLI-0002`.

**Estimativa:** 5 horas

**Complexidade para LLM:** LLM-2 — Requer cuidado no gerenciamento de conexão/transação em `database/sql` com `modernc.org/sqlite` para que o `UnitOfWork` compartilhe o `*sql.Tx` ativo entre os repositórios.

**Critérios de aceite:**
- Migrations 1 e 2 executam de forma idempotente e atualizam `PRAGMA user_version` para `2`.
- `UnitOfWork` faz rollback completo de todas as tabelas se qualquer operação dentro do bloco transacional falhar.
- Duas conexões simultâneas no mesmo arquivo `.mede/mede.db` operam sem erro de `database is locked`.

**Testes esperados:**
- Testes unitários e de integração de migrations, commit/rollback de `UnitOfWork` e teste de concorrência com goroutines acessando o mesmo banco SQLite em `t.TempDir()`.

**Validação:**
- Executar `go test -race ./internal/infrastructure/db/...`.

---

##### `DEI-20261128-001-AR-BLI-0005` Implementar repositórios SQLite e `FileSystemRepository` com `path-safety`

**Objetivo:**
Implementar todos os repositórios concretos de persistência SQLite e o `FileSystemRepository` com proteção contra path traversal e NUL bytes.

**Contexto:**
Os serviços de aplicação dependem de contratos limpos de repositório para manipular projetos, ciclos, fases, conversas, anexos, change-sets, change-chunks, backlog, contadores de intervenção, perfis de LLM, eventos operacionais e arquivos no disco.

**Descrição:**
1. Implementar ` internal/shared/path_safety.go`: validação de NUL bytes, `IsPathWithin` e `AssertPathWithin` impedindo escritas fora da raiz do projeto (`../`).
2. Implementar `FileSystemRepository` em `internal/infrastructure/repositories/filesystem_repository.go` (leitura, escrita atômica com criação automática de diretórios pais, exclusão, listagem filtrada por extensão, combinação segura de paths).
3. Implementar os repositórios SQLite em `internal/infrastructure/repositories/`:
   - `ProjectRepository`, `ProjectConfigRepository`, `LlmProfileRepository`
   - `BacklogRepository`, `BacklogInterventionCountersRepository`
   - `CycleRepository`, `PhaseRepository`, `CycleArtifactRepository`
   - `PhaseConversationRepository`, `PhaseAttachmentRepository`
   - `ChangeSetRepository`, `ChangeChunkRepository`
   - `OperationalEventRepository`

**Escopo técnico provável:**
`internal/shared/path_safety.go`, `internal/infrastructure/repositories/*.go`.

**Requisitos relacionados:**
`RF-011`, `RF-012`, `RF-021` a `RF-029`, `RF-042`, `RNF-009`, `RNF-015`, `RNF-016`.

**Dependências:**
`DEI-20261128-001-AR-BLI-0004`.

**Estimativa:** 5 horas

**Complexidade para LLM:** LLM-2 — Queries SQL e regras de retorno já estão especificadas nos repositórios equivalentes da v1.x; exige atenção à fidelidade dos filtros e ordenações (`index ASC`).

**Critérios de aceite:**
- Todos os métodos CRUD dos 13 repositórios SQLite funcionam dentro e fora de transações do `UnitOfWork`.
- `FileSystemRepository` bloqueia qualquer tentativa de escrita com byte NUL ou fora da raiz permitida (`../`).

**Testes esperados:**
- Testes de integração em SQLite `:memory:` para os repositórios e testes em `t.TempDir()` para `FileSystemRepository` e `path_safety`.

**Validação:**
- Executar `go test -race ./internal/infrastructure/repositories/... ./internal/shared/...`.

---

## Épico 2 — Motor de Diffs, Pipeline Determinístico `BEGIN-END`, Reconstrução e Primeira Fatia Vertical CLI

### Objetivo
Implementar o motor de diffs orientados a linhas, o pipeline determinístico de blocos `<!-- BEGIN-* -->` / `<!-- END-* -->` (compressão, transformação de coordenadas de diff e geração determinística de tabelas/indicadores do SQLite), os parsers de Markdown (`entendimento-inicial.md` e `situacao-atual.md`), o serviço de reconstrução de estado e a primeira fatia vertical de comandos da CLI (`config`, `init`, `status`, `files`, `cat`, `diff`).

### Valor entregue
O usuário ou agente já consegue inicializar projetos (`mede-cli config init`, `mede-cli init`), reconstruir integralmente o banco `.mede/mede.db` a partir da pasta `docs/` existente e inspecionar o status e arquivos via CLI (`mede-cli status`, `mede-cli files`, `mede-cli cat`, `mede-cli diff`), com o motor de diffs e placeholders 100% pronto.

### Escopo
- Algoritmo de parsing, validação e aplicação de diffs unificados por linha (`internal/shared/diff.go`).
- Parsers de `situacao-atual.md` e `entendimento-inicial.md`.
- `PromptPlaceholderBuilder`, `PlaceholderBlockExtractor`, `DiffCoordinateTransformer`, `DeterministicChunkBuilder` e `MarkdownDocumentNormalizer`.
- `ProjectReconstructionService`, `ConfigService`, `InitService`, `StatusService` e `FilesService`.
- Comandos Cobra: `config` (`init`, `apply`), `init`, `status`, `files`, `cat`, `diff`.

### Requisitos atendidos
`RF-001`, `RF-002`, `RF-003`, `RF-013`, `RF-023` a `RF-026`, `RF-030`, `RF-036`, `RF-037`, `RF-038`, `RNF-002`, `RNF-003`, `RNF-004`, `RNF-011`, `RNF-012`, `RNF-020`.

### Dependências
Épico 1.

### Critérios de conclusão
- Se o diretório `.mede/` for apagado, rodar `mede-cli status` ou `mede-cli init` reconstrói o banco SQLite indexando todos os itens de `situacao-atual.md` / `entendimento-inicial.md`.
- O pipeline `compressDocument` -> `transformDiffCoordinates` -> `buildDeterministicContent` produz documentos idênticos aos da v1.2.1.

---

### Sprint 2 — Motor de Diff, Pipeline `BEGIN-END`, Reconstrução de Estado e Comandos de Inspeção/Config

#### Objetivo
Entregar toda a inteligência de manipulação documental determinística e a primeira fatia vertical funcional de comandos CLI que operam sobre `docs/` e `.mede/mede.db`.

#### Entregável
Binário `mede-cli` executando `config`, `config init`, `config apply`, `init`, `status`, `files`, `cat` e `diff` de ponta a ponta.

#### Esforço planejado
21 horas.

#### Critérios de conclusão
- Comandos `config`, `init`, `status`, `files`, `cat` e `diff` funcionando em modo texto e `--json`.
- Testes unitários e de integração do pipeline `BEGIN-END` e reconstrução 100% verdes.

#### Tarefas

##### `DEI-20261128-001-RF-BLI-0006` Implementar motor de geração, parsing, validação e aplicação de diffs por linha

**Objetivo:**
Portar o motor de diffs do MEDE-CLI (`parseDiff`, `validateDiffChunks`, `applyDiff`, `generateDiff`) e o normalizador de documentos Markdown (`collapseDuplicateRootDocumentAppend`) para `internal/shared`.

**Contexto:**
O MEDE-CLI utiliza um protocolo próprio de chunks de diff estruturados por localização de linha (ex: `10,15c`, `20a`, `5,8d`, `0a` para arquivo novo) tanto nos prompts enviados à LLM quanto na revisão granular de `ChangeChunks` (`pending`, `apply`, `discard`).

**Descrição:**
1. Implementar `ParseDiff` e `ValidateDiffChunks` em `internal/shared/diff.go`, suportando extração limpa mesmo quando a LLM envolve a saída em blocos de código Markdown.
2. Implementar `ApplyDiff` calculando `newContent`, `addedCount` e `removedCount` considerando o `offset` acumulado dos chunks anteriores.
3. Implementar `GenerateDiff(originalContent, finalContent)` produzindo a lista ordenada de `ChunkModel` para popular os `ChangeChunks` revisáveis.
4. Implementar `CollapseDuplicateRootDocumentAppend` em `internal/shared/markdown_normalizer.go` para evitar duplicação de documento inteiro quando a LLM anexa o documento completo em vez de editar seções.

**Escopo técnico provável:**
`internal/shared/diff.go`, `internal/shared/diff_schema.go`, `internal/shared/markdown_normalizer.go`.

**Requisitos relacionados:**
`RF-009`, `RF-013`, `RF-023`, `RF-024`, `RF-025`, `RF-026`, `RNF-012`, `RNF-020`.

**Dependências:**
`DEI-20261128-001-AR-BLI-0002`.

**Estimativa:** 5 horas

**Complexidade para LLM:** LLM-2 — Algoritmo puramente funcional e determinístico; requer paridade exata de índices base-1 com `src/shared/diff.ts`.

**Critérios de aceite:**
- `ParseDiff`, `ApplyDiff` e `GenerateDiff` passam em todos os casos de inserção, substituição, deleção, arquivo vazio e múltiplos chunks sequenciais com offset.
- Diffs malformados retornam erro de validação claro.

**Testes esperados:**
- Testes unitários extensivos portando todos os cenários de `diff.test.ts`, `diff-schema.test.ts` e `markdown-document-normalizer.test.ts`.

**Validação:**
- Executar `go test -v ./internal/shared/...`.

---

##### `DEI-20261128-001-RF-BLI-0007` Implementar parsers de `situacao-atual.md` e `entendimento-inicial.md` e `PromptPlaceholderBuilder`

**Objetivo:**
Implementar os analisadores sintáticos das tabelas de backlog em `situacao-atual.md` e `entendimento-inicial.md` e o construtor de placeholders escalares e tabelas filtradas (`PromptPlaceholderBuilder`).

**Contexto:**
A reconstrução do estado e a montagem dos prompts dependem da extração de itens de backlog dos documentos Markdown e da geração de placeholders como `##NOME_PROJETO##`, `##CICLO_CORRENTE##`, `##TOTAL_ENTREGUES##`, `##TABELA_SITUACAO_ATUAL##`, `##TABELA_ENTREGUES_CICLO##`, `##TABELA_NOVOS_CICLO##` e `##TABELA_PENDENTES##`.

**Descrição:**
1. Implementar `CurrentStateParser` (`internal/shared/current_state_parser.go`) e `InitialUnderstandingParser` (`internal/shared/initial_understanding_parser.go`) suportando tanto tabelas com IDs formais MEDE (`<DOC>-<AAAAMMDD>-<CICLO>-<NAT>-<TIP>-<NNNN>`) quanto tabelas iniciais.
2. Implementar `PromptPlaceholderBuilder` (`internal/shared/prompt_placeholder_builder.go`) consultando o `BacklogRepository` e metadados do projeto/ciclo para montar todos os placeholders escalares e tabelas Markdown formatadas.

**Escopo técnico provável:**
`internal/shared/current_state_parser.go`, `internal/shared/initial_understanding_parser.go`, `internal/shared/prompt_placeholder_builder.go`.

**Requisitos relacionados:**
`RF-036`, `RF-037`, `RNF-007`, `RNF-011`.

**Dependências:**
`DEI-20261128-001-AR-BLI-0005`.

**Estimativa:** 4 horas

**Complexidade para LLM:** LLM-2 — Lógica de parsing de tabelas Markdown e formatação de placeholders bem delimitada em `src/shared/`.

**Critérios de aceite:**
- Parsers extraem corretamente todos os campos (ID, Descrição, Tags, Ata, Origem, Entrega, Status) ignorando linhas separadoras e células vazias (`—`).
- `PromptPlaceholderBuilder.BuildAll` gera todos os placeholders escalares e tabelas filtradas com contagens exatas.

**Testes esperados:**
- Testes unitários para ambos os parsers e para o `PromptPlaceholderBuilder` com banco SQLite `:memory:`.

**Validação:**
- Executar `go test -v ./internal/shared/...`.

---

##### `DEI-20261128-001-AR-BLI-0008` Implementar pipeline determinístico `BEGIN-END` (extrator, transformador de coordenadas e chunk builder)

**Objetivo:**
Implementar `PlaceholderBlockExtractor` (`CompressDocument`), `DiffCoordinateTransformer` (`BuildCompressionMap`, `TransformDiffCoordinates`) e `DeterministicChunkBuilder` (`BuildDeterministicContent`).

**Contexto:**
Conforme decidido no Ciclo 003 e mantido na v2.0 (`DEC-005`), seções delimitadas por `<!-- BEGIN-NOME -->` e `<!-- END-NOME -->` são comprimidas para uma única linha antes de o documento ser enviado à LLM. Quando a LLM devolve o diff sobre o documento comprimido, o `mede-cli` recalcula as coordenadas de linha para o documento original e injeta o conteúdo determinístico atualizado diretamente do SQLite.

**Descrição:**
1. Implementar `CompressDocument` e `ExtractBlocks` em `internal/shared/placeholder_block_extractor.go`.
2. Implementar `BuildCompressionMap` e `TransformDiffCoordinates` em `internal/shared/diff_coordinate_transformer.go`.
3. Implementar `BuildDeterministicContent` em `internal/shared/deterministic_chunk_builder.go` substituindo o conteúdo interno dos blocos `BEGIN-END` registrados (`TABELA_SITUACAO_ATUAL`, `TABELA_ENTREGUES_CICLO`, `TABELA_NOVOS_CICLO`, `TABELA_BACKLOG_INICIAL`, etc.) pelos valores gerados pelo `PromptPlaceholderBuilder`.

**Escopo técnico provável:**
`internal/shared/placeholder_block_extractor.go`, `internal/shared/diff_coordinate_transformer.go`, `internal/shared/deterministic_chunk_builder.go`.

**Requisitos relacionados:**
`RF-009`, `RF-023`, `RF-026`, `RNF-009`, `RNF-012`.

**Dependências:**
`DEI-20261128-001-RF-BLI-0006`, `DEI-20261128-001-RF-BLI-0007`.

**Estimativa:** 4 horas

**Complexidade para LLM:** LLM-2 — Algoritmos puros e determinísticos já validados na base atual; portabilidade direta para Go.

**Critérios de aceite:**
- Documentos com múltiplos blocos `<!-- BEGIN-* -->...<!-- END-* -->` são comprimidos, recebem diffs nas seções narrativas entre os blocos, têm as coordenadas transformadas sem deslocamento incorreto e têm as tabelas internas reconstruídas a partir do SQLite.

**Testes esperados:**
- Testes unitários cobrindo 0, 1 e múltiplos blocos `BEGIN-END`, edições antes, entre e depois dos blocos comprimidos.

**Validação:**
- Executar `go test -v ./internal/shared/...`.

---

##### `DEI-20261128-001-RF-BLI-0009` Implementar `ProjectReconstructionService`, `ConfigService`, `InitService`, `StatusService` e `FilesService`

**Objetivo:**
Implementar os serviços de aplicação responsáveis pela reconstrução automática do banco `.mede/mede.db` a partir do Markdown, gerenciamento de configuração, inicialização do projeto, projeção de status e listagem/leitura/diff de arquivos do ciclo.

**Contexto:**
Estes serviços formam a base operacional que todo comando do `mede-cli` invoca antes de iniciar ou inspecionar um ciclo.

**Descrição:**
1. Implementar `ProjectReconstructionService` (`internal/application/services/project_reconstruction_service.go`): garante que o registro do projeto, a configuração `mede.config.json`, os perfis de LLM e os itens de backlog de `situacao-atual.md` / `entendimento-inicial.md` estejam sincronizados no SQLite mesmo após remoção de `.mede/`.
2. Implementar `ConfigService` (`Execute`, `Init`, `Apply`), `StatusService` (`Generate`), `FilesService` (`List`, `Cat`, `Diff`) e a parte de reconstrução/preparação de `InitService`.

**Escopo técnico provável:**
`internal/application/services/project_reconstruction_service.go`, `internal/application/services/config_service.go`, `internal/application/services/status_service.go`, `internal/application/services/files_service.go`, `internal/application/services/init_service.go`.

**Requisitos relacionados:**
`RF-001`, `RF-002`, `RF-003`, `RF-030`, `RF-036`, `RF-037`, `RF-038`, `RNF-002`, `RNF-011`.

**Dependências:**
`DEI-20261128-001-AR-BLI-0005`, `DEI-20261128-001-RF-BLI-0007`.

**Estimativa:** 4 horas

**Complexidade para LLM:** LLM-2 — Orquestração clara de repositórios SQLite e Filesystem seguindo a lógica existente em `src/application/services/`.

**Critérios de aceite:**
- Deletar `.mede/mede.db` e invocar `ProjectReconstructionService.Reconstruct()` recria o banco com o projeto, configuração e backlog completos.
- `StatusService` formata o relatório completo do ciclo, fase atual, change-sets e ações disponíveis no idioma configurado.
- `FilesService` lista arquivos alterados ou do snapshot (`-b`), exibe conteúdo (`cat [-b]`) e calcula diff unificado contra o snapshot (`diff <file>`).

**Testes esperados:**
- Testes unitários e de integração para `ProjectReconstructionService`, `ConfigService`, `StatusService` e `FilesService`.

**Validação:**
- Executar `go test -race ./internal/application/services/...`.

---

##### `DEI-20261128-001-UX-BLI-0010` Implementar container DI e comandos CLI `config`, `init`, `status`, `files`, `cat` e `diff` (Primeira Fatia Vertical)

**Objetivo:**
Criar o Composition Root (`Container`) em `internal/interface/cli/container.go` e conectar os subcomandos Cobra `config` (`init`, `apply`), `status`, `files [-b]`, `cat <file> [-b]`, `diff <file>` e `init` (modo reconstrução).

**Contexto:**
Completa a primeira fatia vertical funcional de ponta a ponta da v2.0 em Go: CLI -> Container -> Application Services -> SQLite WAL / Filesystem.

**Descrição:**
1. Implementar `Container` instanciando a fábrica SQLite, `UnitOfWork`, repositórios e serviços de aplicação.
2. Registrar no Cobra os subcomandos `status`, `config`, `config init`, `config apply`, `files`, `cat` e `diff` com exatamente as mesmas flags e textos de ajuda da v1.2.1.
3. Garantir que todos os subcomandos respeitem a flag global `--json`.

**Escopo técnico provável:**
`internal/interface/cli/container.go`, `internal/interface/cli/commands/status_cmd.go`, `internal/interface/cli/commands/config_cmd.go`, `internal/interface/cli/commands/files_cmd.go`.

**Requisitos relacionados:**
`RF-001`, `RF-002`, `RF-003`, `RF-030`, `RF-044`, `RNF-001`, `RNF-017`, `RNF-018`.

**Dependências:**
`DEI-20261128-001-AR-BLI-0001`, `DEI-20261128-001-RF-BLI-0009`.

**Estimativa:** 4 horas

**Complexidade para LLM:** LLM-1 — Comandos finos que delegam diretamente aos serviços já testados na tarefa anterior.

**Critérios de aceite:**
- Executar `mede-cli status` e `mede-cli --json status` no diretório do projeto reconstrói `.mede/mede.db` se necessário e imprime o status válido.
- `mede-cli config`, `mede-cli config init`, `mede-cli config apply`, `mede-cli files`, `mede-cli cat` e `mede-cli diff` funcionam de ponta a ponta.

**Testes esperados:**
- Testes E2E de CLI invocando o comando Cobra com banco SQLite e diretório temporário reais.

**Validação:**
- Executar `go test -race ./internal/interface/cli/...` e testar o binário compilado contra a pasta `docs/` do repositório.

---

## Épico 3 — Motor Causal de Ciclo, Fases, Change-Sets, Snapshot e Validação Causal (`validate`)

### Objetivo
Implementar o coração metodológico do MEDE-CLI em Go: sincronização e replay de backlog (`BacklogSyncService`, `BacklogReplayService`, `ConsistencyCheckerService`), gerenciamento de `ChangeSets` e `ChangeChunks` (`ChangesService`), conversação de fase (`PhaseConversationService`) e orquestração transacional do ciclo de 12 fases (`CycleService`), além dos comandos CLI de ciclo e `validate`.

### Valor entregue
Motor transacional completo capaz de abrir ciclos, criar snapshots de documentos vivos, gerenciar as 12 fases sequenciais e suas dependências causais, aplicar/descartar chunks de diff, aprovar/rejeitar/refinar fases, realizar commit/rollback e auditar a consistência causal da documentação com `mede-cli validate [--strict]`.

### Escopo
- `BacklogSyncService`, `BacklogReplayService` e `ConsistencyCheckerService` + comando `mede-cli validate [--strict]`.
- `ChangesService` (`pending [-a]`, `apply [-a]`, `discard [-a]`).
- `PhaseConversationService` (montagem de prompts por fase, integração com pipeline `BEGIN-END`, geração de slugs de descrição curta, aplicação de `EXTRACT_BACKLOG` e sincronização de ESM).
- `CycleService` (`beginInitialization`, `begin`, `createBackupDocs`, `restoreBackup`, `clearCycle`, `cycle`, `approve [-a]`, `reject [-a]`, `refine`, `reset`, `retry`, `commit`, `rollback`).
- Comandos CLI: `validate`, `pending`, `apply`, `discard`, `cycle`, `approve`, `reject`, `refine`, `reset`, `retry`, `commit`, `rollback`.

### Requisitos atendidos
`RF-004` a `RF-020`, `RF-031`, `RF-042`, `RF-043`, `RF-045`, `RF-046`, `RNF-003`, `RNF-004`, `RNF-008`, `RNF-009`, `RNF-010`, `RNF-012`, `RNF-019`, `RNF-026`, `RNF-027`, `RNF-031`, `RNF-032`.

### Dependências
Épico 2.

### Critérios de conclusão
- Ciclo completo (12 fases) executa com provider de LLM mock/guided, preservando a regra especial de rejeição da ATA (que encerra o ciclo) e pulando fases opcionais vazias nas demais etapas.
- `rollback` restaura 100% dos documentos vivos ao snapshot inicial e remove todos os artefatos históricos criados no ciclo.
- `mede-cli validate --strict` valida com precisão o replay causal de `entendimento-inicial.md` + `esm-*` + `leg-*` contra `situacao-atual.md`.

---

### Sprint 3 — Sincronização de Backlog, Validação Causal (`validate`), Change-Sets e Orquestração do Ciclo

#### Objetivo
Entregar os serviços centrais do ciclo metodológico, manipulação de change-chunks e o validador causal `mede-cli validate`.

#### Entregável
Serviços `BacklogSyncService`, `BacklogReplayService`, `ConsistencyCheckerService`, `ChangesService`, `PhaseConversationService` e `CycleService` implementados e conectados aos comandos da CLI.

#### Esforço planejado
23 horas.

#### Critérios de conclusão
- Todos os comandos de ciclo, chunks e validação operando na CLI com cobertura de testes unitários e E2E.

#### Tarefas

##### `DEI-20261128-001-RN-BLI-0011` Implementar `BacklogSyncService`, `BacklogReplayService`, `ConsistencyCheckerService` e comando `mede-cli validate`

**Objetivo:**
Implementar a sincronização de extrações de backlog no SQLite, o motor de replay causal de `entendimento-inicial.md` + `esm-*` + `leg-*` e o verificador de consistência contra `situacao-atual.md`, expondo o comando `mede-cli validate [--strict]`.

**Contexto:**
O comando `mede-cli validate` é exigido pelo `harness.md` antes de qualquer `mede-cli commit`. Ele reconstrói a história causal de todos os itens de backlog e compara com a tabela e indicadores vigentes em `situacao-atual.md`.

**Descrição:**
1. Implementar `BacklogSyncService` (`internal/application/services/backlog_sync_service.go`) com parsing do JSON de `EXTRACT_BACKLOG`, geração de IDs imutáveis `<DOC>-<AAAAMMDD>-<CICLO>-<NAT>-<TIP>-<NNNN>` usando `BacklogInterventionCounters` e sincronização a partir de ESM aplicado.
2. Implementar `BacklogReplayService` (`internal/application/services/backlog_replay_service.go`) reproduzindo cronologicamente `entendimento-inicial.md`, `esm-*` e `leg-*`.
3. Implementar `ConsistencyCheckerService` (`internal/application/services/consistency_checker_service.go`) verificando itens ausentes, divergências de status, IDs duplicados e indicadores numéricos (`Itens concluídos`, `Itens em andamento`, `Itens pendentes`).
4. Conectar o subcomando `mede-cli validate [--strict]` em `internal/interface/cli/commands/validate_cmd.go`.

**Escopo técnico provável:**
`internal/application/services/backlog_sync_service.go`, `internal/application/services/backlog_replay_service.go`, `internal/application/services/consistency_checker_service.go`, `internal/interface/cli/commands/validate_cmd.go`.

**Requisitos relacionados:**
`RF-037`, `RF-042`, `RNF-012`, `RNF-027`.

**Dependências:**
`DEI-20261128-001-RF-BLI-0007`, `DEI-20261128-001-UX-BLI-0010`.

**Estimativa:** 5 horas

**Complexidade para LLM:** LLM-2 — Regras de replay e verificação de indicadores já estão completamente especificadas em `backlog-replay-service.ts` e `consistency-checker-service.ts`.

**Critérios de aceite:**
- `mede-cli validate` detecta qualquer divergência entre o replay histórico e `situacao-atual.md`, incluindo contadores de resumo analítico incorretos ou IDs duplicados.
- Com `--strict`, o comando retorna exit code != 0 quando `ok == false`.

**Testes esperados:**
- Testes unitários de `BacklogSyncService`, `BacklogReplayService` e `ConsistencyCheckerService` + teste de comando `validate`.

**Validação:**
- Executar `go test -race ./internal/application/services/... ./internal/interface/cli/...`.

---

##### `DEI-20261128-001-RF-BLI-0012` Implementar `PhaseConversationService` (montagem de contexto causal, processamento de proposta e slugs)

**Objetivo:**
Implementar o serviço que prepara o contexto documental mínimo de cada fase (`PhaseDependencyPolicy` + compressão `BEGIN-END`), processa a proposta gerada pela LLM (transformação de coordenadas de diff + injeção determinística `BEGIN-END` + criação de `ChangeSet`/`ChangeChunks`), aplica/descarta chunks e gera slugs opcionais de descrição curta.

**Contexto:**
Para suportar tanto o modo autônomo (com API Key) quanto o modo guiado (MCP `stdio` / CLI sem API Key), o `PhaseConversationService` deve separar claramente a **preparação do prompt da fase (`PreparePhasePrompt`)** do **processamento da resposta da LLM (`ProcessPhaseResponse`)**. Quando houver provider HTTP ativo, `SendMessage` apenas encadeia `PreparePhasePrompt` -> chamada HTTP -> `ProcessPhaseResponse`. Quando estiver em modo guiado, `PreparePhasePrompt` devolve o pacote para a LLM chamadora, e `ProcessPhaseResponse` é acionado quando a LLM submete a resposta!

**Descrição:**
1. Implementar `PreparePhasePrompt(project, config, phase, customPrompt, attachments)`:
   - Persiste anexos da fase (`PhaseAttachment`).
   - Calcula número do ciclo (`total de atas + 1`, com 3 dígitos) e data de referência.
   - Monta placeholders com `PromptPlaceholderBuilder`.
   - Carrega apenas os documentos de entrada definidos em `phase.InputFiles` e comprime o documento alvo com `CompressDocument` (`BEGIN-END`).
   - Retorna a struct `GuidedPhasePrompt` contendo `PhaseIndex`, `PhaseCount`, `PhaseName`, `PromptName`, `TargetFile`, `SystemPrompt`, `UserPrompt`, `InputDocs`, `CompressedOutputDoc`, `ExpectedFormat` (`"json_extract_backlog"` para fase 1 ou `"mede_line_diff"` para fases 2 a 12) e `ContextIsolationInstruction`.
2. Implementar `ProcessPhaseResponse(project, config, phase, rawResponseText)`:
   - Registra as mensagens em `PhaseConversation`.
   - Se `phase.PromptName == "extractBacklog"`, valida o JSON contra `ExtractBacklogResponseSchema` e salva o artefato `extractBacklogRaw`.
   - Nas demais fases, faz `ParseDiff` + `ValidateDiffChunks`, transforma coordenadas (`TransformDiffCoordinates`), aplica em memória, reconstrói blocos determinísticos (`BuildDeterministicContent`), normaliza duplicações, atualiza indicadores de `currentState`, gera os `ChangeChunks` finais e persiste o `ChangeSet` e `ChangeChunks` com status `AWAITING_APPROVAL`.
   - Resolve `shortDescriptionSlug` para artefatos históricos quando configurado.
3. Implementar `Apply`, `ApplyAll`, `Discard`, `DiscardAll` e `ApplyExtractBacklog`.

**Escopo técnico provável:**
`internal/application/services/phase_conversation_service.go`.

**Requisitos relacionados:**
`RF-007`, `RF-009` a `RF-020`, `RF-034`, `RF-040`, `RNF-004`, `RNF-009`, `RNF-026`, `RNF-027`.

**Dependências:**
`DEI-20261128-001-AR-BLI-0008`, `DEI-20261128-001-RN-BLI-0011`.

**Estimativa:** 6 horas

**Complexidade para LLM:** LLM-2 — A separação em `PreparePhasePrompt` e `ProcessPhaseResponse` torna o fluxo limpo, testável sem rede e compartilhado entre o modo com API Key e o modo MCP/Guiado.

**Critérios de aceite:**
- `PreparePhasePrompt` monta exatamente os mesmos insumos causais por fase e comprime os blocos `BEGIN-END` do documento de saída.
- `ProcessPhaseResponse` valida o formato da resposta, transforma coordenadas de diff, injeta tabelas determinísticas do SQLite e cria o `ChangeSet` e `ChangeChunks`.
- `Apply`, `ApplyAll`, `Discard` e `DiscardAll` atualizam corretamente o offset acumulado, o status dos chunks, o arquivo no disco e os eventos operacionais.

**Testes esperados:**
- Testes unitários e de integração cobrindo `PreparePhasePrompt`, `ProcessPhaseResponse` (incluindo `EXTRACT_BACKLOG`, artefatos históricos vazios como ESM/ADR sem mudança, documentos vivos com blocos `BEGIN-END` e slugs) e aplicação/descarte de chunks.

**Validação:**
- Executar `go test -race ./internal/application/services/...`.

---

##### `DEI-20261128-001-RF-BLI-0013` Implementar `ChangesService` e comandos CLI `pending`, `apply` e `discard`

**Objetivo:**
Implementar o `ChangesService` para listagem e resolução granular de `ChangeChunks` pendentes e expor os comandos Cobra `pending [-a]`, `apply [-a]` e `discard [-a]`.

**Contexto:**
No nível de `trecho-diff`, o usuário ou agente inspeciona os chunks pendentes da fase atual (`mede-cli pending [-a]`) e decide aplicar (`mede-cli apply [-a]`) ou descartar (`mede-cli discard [-a]`) cada alteração antes de aprovar a fase.

**Descrição:**
1. Implementar `ChangesService` (`internal/application/services/changes_service.go`) com os métodos `Pending(all bool)`, `Apply(all bool)` e `Discard(all bool)`.
2. Formatar a exibição de cada chunk pendente (`[index] fileName`, localização da linha, status e conteúdo do diff) utilizando `I18n`.
3. Implementar os comandos Cobra `pending`, `apply` e `discard` em `internal/interface/cli/commands/changes_cmd.go`.

**Escopo técnico provável:**
`internal/application/services/changes_service.go`, `internal/interface/cli/commands/changes_cmd.go`.

**Requisitos relacionados:**
`RF-011`, `RF-012`, `RF-013`, `RF-014`, `RF-015`, `RF-016`, `RF-017`, `RNF-003`, `RNF-004`, `RNF-020`.

**Dependências:**
`DEI-20261128-001-RF-BLI-0012`.

**Estimativa:** 4 horas

**Complexidade para LLM:** LLM-1 — Serviço enxuto que delega a aplicação/descarte de chunks ao `PhaseConversationService` e projeta o status.

**Critérios de aceite:**
- `mede-cli pending` mostra o trecho-diff corrente; `mede-cli pending -a` lista todos os trechos do change-set atual.
- `mede-cli apply` e `mede-cli apply -a` aplicam o(s) trecho(s) e, ao concluir o último chunk, transitam a fase para `AWAITING_APPROVAL`.
- `mede-cli discard` e `mede-cli discard -a` descartam o(s) trecho(s) e transitam a fase para `AWAITING_APPROVAL` quando não restarem chunks pendentes.

**Testes esperados:**
- Testes unitários de `ChangesService` e testes de comando CLI para `pending`, `apply` e `discard`.

**Validação:**
- Executar `go test -race ./internal/application/services/... ./internal/interface/cli/...`.

---

##### `DEI-20261128-001-RF-BLI-0014` Implementar `CycleService` (snapshot, 12 fases, approve, reject, refine, reset, retry, commit, rollback)

**Objetivo:**
Implementar o `CycleService` em `internal/application/services/cycle_service.go` orquestrando o ciclo inicial (`beginInitialization` — 3 fases) e o ciclo evolutivo (`begin` — 12 fases), snapshot de documentos vivos, transições de fase, regra de rejeição crítica da ATA, `commit` e `rollback`.

**Contexto:**
O `CycleService` controla toda a máquina de estados do ciclo MEDE dentro de transações atômicas (`UnitOfWork`). Ele deve operar de forma transparente tanto quando existe um `LlmProvider` HTTP configurado (executando a chamada automaticamente ao iniciar/avançar de fase) quanto quando opera em modo guiado sem API Key (deixando a fase preparada em estado `AWAITING_LLM_SUBMISSION` e retornando as instruções e prompts para a LLM chamadora).

**Descrição:**
1. Implementar `CreateBackupDocs`, `RestoreBackup` e `ClearCycle` com atomicidade transacional.
2. Implementar `BeginInitialization` (fases: `EXTRACT_BACKLOG`, `GENERATE_README`, `GENERATE_INITIAL_UNDERSTANDING`) e `Begin` (fases 1 a 12: `EXTRACT_BACKLOG`, `GENERATE_MEETING`, `GENERATE_ADR`, `GENERATE_ESM`, `GENERATE_DELIVERY_LOG`, `UPDATE_FUNCTIONAL_REQUIREMENTS`, `UPDATE_NON_FUNCTIONAL_REQUIREMENTS`, `UPDATE_DATA_MODEL`, `UPDATE_TIMELINE`, `UPDATE_SCOPE_AND_VISION`, `UPDATE_PROJECT_README`, `UPDATE_CURRENT_STATE`), calculando o número do ciclo pela contagem de atas existentes + 1.
3. Implementar `Cycle`, `Approve(all bool)`, `Reject(all bool)`, `Refine(prompt, files)`, `Reset`, `Retry`, `Commit` e `Rollback`.
4. Garantir a regra metodológica da ATA: rejeitar a fase `GENERATE_MEETING` (`ATA`) restaura o backup e encerra o ciclo imediatamente; rejeitar qualquer outra fase apenas descarta a proposta daquela fase e avança para a próxima.

**Escopo técnico provável:**
`internal/application/services/cycle_service.go`.

**Requisitos relacionados:**
`RF-004` a `RF-008`, `RF-014` a `RF-019`, `RF-031`, `RF-042`, `RF-043`, `RNF-009`, `RNF-010`, `RNF-026`.

**Dependências:**
`DEI-20261128-001-RF-BLI-0012`, `DEI-20261128-001-RF-BLI-0013`.

**Estimativa:** 5 horas

**Complexidade para LLM:** LLM-2 — Máquina de estados bem documentada e já implementada em `src/application/services/cycle-service.ts`.

**Critérios de aceite:**
- Snapshot inicial copia todos os documentos vivos e marca `entendimento-inicial.md` como `FROZEN`.
- `Commit` limpa os registros transacionais do ciclo mantendo todas as alterações aprovadas no disco.
- `Rollback` restaura todos os documentos vivos a partir do backup e apaga do disco os artefatos históricos (`ata-*`, `adr-*`, `esm-*`, `leg-*`) criados durante o ciclo.
- Numeração do ciclo (`001`, `002`, ...) é calculada deterministicamente pela contagem de arquivos `ata-*` existentes.

**Testes esperados:**
- Testes unitários e de integração cobrindo numeração de ciclo, snapshot, `commit`, `rollback`, rejeição na ATA vs. rejeição em outras fases, `approve` individual e `approve -a`.

**Validação:**
- Executar `go test -race ./internal/application/services/...`.

---

##### `DEI-20261128-001-UX-BLI-0015` Conectar comandos CLI do ciclo (`cycle`, `approve`, `reject`, `refine`, `reset`, `retry`, `commit`, `rollback`)

**Objetivo:**
Registrar e implementar os controladores Cobra para todos os comandos de controle de ciclo (`cycle`, `approve`, `reject`, `refine`, `reset`, `retry`, `commit`, `rollback`) e atualizar `init -p -f` para suportar o ciclo de inicialização documental.

**Contexto:**
Expõe na interface de linha de comando todas as operações do `CycleService`, mantendo 100% de compatibilidade de flags (`-p/--prompt`, `-f/--file` repetível ou separado por `;`, `-a/--all`) e formato de saída (texto e `--json`).

**Descrição:**
1. Implementar `internal/interface/cli/commands/cycle_cmd.go` e atualizar `init_cmd.go`.
2. Suportar múltiplos arquivos em `-f/--file` tanto por repetição da flag (`-f a.md -f b.md`) quanto separados por ponto-e-vírgula (`-f "a.md;dir;b.md"`).
3. Integrar feedback de progresso em `stderr` (quando não estiver em modo `--json`) e saída final padronizada pelo presenter.

**Escopo técnico provável:**
`internal/interface/cli/commands/cycle_cmd.go`, `internal/interface/cli/commands/init_cmd.go`, `internal/interface/cli/root.go`.

**Requisitos relacionados:**
`RF-004`, `RF-014` a `RF-019`, `RF-044`, `RF-045`, `RNF-017`, `RNF-018`, `RNF-019`.

**Dependências:**
`DEI-20261128-001-RF-BLI-0014`.

**Estimativa:** 3 horas

**Complexidade para LLM:** LLM-1 — Controladores finos ligando flags Cobra aos métodos do `CycleService`.

**Critérios de aceite:**
- Todos os comandos de ciclo (`cycle`, `approve`, `reject`, `refine`, `reset`, `retry`, `commit`, `rollback`, `init`) estão registrados na CLI com as mesmas opções da v1.2.1.
- Cenários E2E de ciclo completo (`cycle` -> `apply -a` -> `approve -a` -> `validate` -> `commit` e `cycle` -> `rollback`) passam integralmente.

**Testes esperados:**
- Testes E2E de CLI cobrindo ciclo completo, aprovação em lote, rejeição e rollback.

**Validação:**
- Executar `go test -race ./internal/interface/cli/...`.

---

## Épico 4 — Inversão de Controle (Modo Guiado sem API Key) e Servidor MCP `stdin/stdout`

### Objetivo
Implementar a grande inovação da versão 2.0: o **Modo Guiado por Agente (Inversão de Controle sem API Key)** tanto via **Servidor MCP `stdin/stdout` (`mede-cli mcp`)** quanto via **CLI (`mede-cli submit` e `--guided`)**, onde o `mede-cli` não chama a LLM, mas orienta a LLM hospedeira com os prompts exatos de cada fase, a ordem de execução, a diretriz de isolamento de contexto por fase e o loop automático (`approve -a`), mantendo toda a validação, cálculo de diffs, criação e manutenção dos arquivos sob responsabilidade exclusiva do `mede-cli`.

### Valor entregue
Qualquer agente compatível com MCP (Claude Code, Cursor, Antigravity, Windsurf, VS Code, Zed) ou agente operando via terminal bash pode executar ciclos MEDE completos sem precisar configurar `OPENAI_API_KEY`, OAuth ou pagar uma segunda LLM externa.

### Escopo
- Serviço de orquestração guiada (`GuidedCycleOrchestrator` / extensão do `CycleService`) com estado `AWAITING_LLM_SUBMISSION`, instruções de isolamento de contexto (subagente efêmero) e loop automático em `approve -a`.
- Comando CLI `mede-cli submit [-f <arquivo> | --stdin | -c <conteudo>]` e flag `--guided` (ativada automaticamente quando não há API Key configurada).
- Servidor MCP JSON-RPC 2.0 sobre `stdin/stdout` (`mede-cli mcp`) implementando o protocolo oficial Model Context Protocol (`initialize`, `tools/list`, `tools/call`, `prompts/list`, `prompts/get`, `resources/list`, `resources/read`).
- Suite completa de MCP Tools do MEDE-CLI (`mede_status`, `mede_init`, `mede_cycle_start`, `mede_get_phase_prompt`, `mede_submit_proposal`, `mede_pending`, `mede_apply`, `mede_discard`, `mede_approve`, `mede_reject`, `mede_refine`, `mede_reset`, `mede_validate`, `mede_commit`, `mede_rollback`, `mede_files`, `mede_diff`, `mede_cat`).

### Requisitos atendidos
`RF-004` a `RF-029`, `RF-034`, `RF-044`, `RF-045`, `RF-046`, `RNF-009`, `RNF-013`, `RNF-014`, `RNF-022`, `RNF-023`, `RNF-026`, `RNF-027`, `DEC-002`, `DEC-003`, `DEC-004`, `DEC-005`.

### Dependências
Épico 3.

### Critérios de conclusão
- Executar um ciclo completo de 12 fases via MCP `stdio` ou via CLI sem nenhuma variável `*_API_KEY` definida gera exatamente os mesmos 11 documentos em `docs/`, passa em `mede-cli validate --strict` e finaliza com `commit`.
- Quando `approve -a` (`autoApprove: true`) é acionado no modo guiado, cada submissão válida da fase $N$ já aplica os diffs, aprova a fase $N$, avança para a fase $N+1$ e devolve o prompt da fase $N+1$ na mesma resposta para a LLM continuar o loop automaticamente.

---

### Sprint 4 — Modo Guiado sem API Key, Loop Automático Orientado, `mede-cli submit` e Servidor MCP `stdio`

#### Objetivo
Entregar a máquina de estados guiada sem API Key, o comando `mede-cli submit` e o servidor MCP `stdin/stdout` (`mede-cli mcp`) com todas as tools, resources e prompts da metodologia MEDE.

#### Entregável
Servidor MCP `mede-cli mcp` e fluxo CLI guiado (`mede-cli cycle` -> `mede-cli submit` -> `mede-cli approve -a`) funcionando de ponta a ponta sem API Key.

#### Esforço planejado
21 horas.

#### Critérios de conclusão
- Cliente MCP de teste conduz um ciclo MEDE completo via `stdin/stdout` do início (`mede_cycle_start`) ao `mede_validate` e `mede_commit` sem nenhuma chamada externa de LLM pelo `mede-cli`.

#### Tarefas

##### `DEI-20261128-001-AR-BLI-0016` Implementar máquina de estados do Modo Guiado (Inversão de Controle), isolamento de contexto e loop automático `approve -a`

**Objetivo:**
Expandir o `CycleService` e o `PhaseConversationService` para operar no modo **Agent-Guided (sem API Key)**, gerando o contrato `GuidedPhasePrompt` com instruções de isolamento de contexto e executando o avanço automático em loop quando `autoMode == "APPROVE_ALL"`.

**Contexto:**
No modo guiado (`DEC-002`, `DEC-003`, `DEC-004`), o `mede-cli` não chama a LLM: ele entrega o prompt montado (`systemPrompt` + `userPrompt` + documentos de entrada da `PhaseDependencyPolicy` + documento de saída comprimido com `BEGIN-END`) para a LLM que o chamou. Para não poluir a janela de contexto da LLM ao longo das 12 fases, o `mede-cli` inclui instruções explícitas para o agente executar cada fase com contexto isolado (ex: subagente stateless) e, quando `approve -a` estiver ativo, avança automaticamente a cada submissão válida.

**Descrição:**
1. Implementar detector `IsGuidedMode(config, forceGuidedFlag)`: retorna `true` quando `--guided` é passado, quando o comando vem do servidor MCP, quando `config.Llm.Auth == "agent"` ou quando a variável de ambiente `apiKeyEnv` não está definida e não há credencial OAuth/ADC ativa.
2. Quando `IsGuidedMode` for `true`, ao iniciar uma fase (`cycle`, `init`, `approve`, `reject`, `refine`, `retry`):
   - A fase entra no status `AWAITING_LLM_SUBMISSION`.
   - O `mede-cli` monta e retorna o `GuidedPhasePrompt` contendo:
     - Metadados da fase (`phaseIndex`, `phaseCount`, `phaseName`, `targetFile`, `autoMode`).
     - `executionDirective`: instrução passo a passo dizendo à LLM como gerar a proposta, qual formato retornar (`JSON` para `EXTRACT_BACKLOG` ou `MEDE Line Diff` para as fases documentais) e qual tool/comando chamar (`mede_submit_proposal` no MCP ou `mede-cli submit` na CLI).
     - `contextIsolationDirective`: *"IMPORTANTE: O mede-cli já injetou neste prompt todos os documentos necessários para esta fase. Não acumule o histórico das fases anteriores: se o seu ambiente suportar subagentes, delegue a geração desta fase para um subagente efêmero (stateless) enviando apenas `systemPrompt`, `userPrompt`, `inputDocs` e `compressedOutputDoc`, e submeta a resposta retornada."*
     - `autoLoopDirective` (quando `autoMode == "APPROVE_ALL"`): *"LOOP AUTOMÁTICO ATIVO (`approve -a`): Assim que você submeter a proposta desta fase, o mede-cli irá validá-la, aplicá-la e retornar imediatamente o prompt da próxima fase. Continue executando e submetendo cada fase em loop até que o status do ciclo seja `AWAITING_COMMIT`."*
3. Implementar `SubmitPhaseProposal(rawContent string, autoApprove bool)`:
   - Chama `PhaseConversationService.ProcessPhaseResponse`.
   - Se a validação do diff/JSON falhar, **não avança a fase** e retorna erro descritivo orientando a LLM a corrigir o formato e reenviar.
   - Se `autoApprove` for `true` ou `cycle.AutoMode == "APPROVE_ALL"`, executa automaticamente `ApplyAll` -> `ApplyExtractBacklog` -> `ApprovePhase` -> `NextPhase` e, se o ciclo ainda estiver `OPEN`, já retorna o `GuidedPhasePrompt` da fase seguinte (ou o status `AWAITING_COMMIT` quando a 12ª fase terminar).

**Escopo técnico provável:**
`internal/application/services/cycle_service.go`, `internal/application/services/phase_conversation_service.go`, `internal/domain/entities/guided_prompt_entity.go`.

**Requisitos relacionados:**
`RF-004`, `RF-007`, `RF-009`, `RF-014`, `RF-016`, `RF-034`, `RNF-009`, `RNF-014`, `RNF-023`, `RNF-026`.

**Dependências:**
`DEI-20261128-001-RF-BLI-0014`.

**Estimativa:** 5 horas

**Complexidade para LLM:** LLM-2 — Lógica central da v2.0 com regras de transição e contratos totalmente definidos nas decisões `DEC-002` a `DEC-005`.

**Critérios de aceite:**
- Sem API Key configurada, `CycleService.Cycle()` não falha por falta de chave; ele abre o ciclo, cria o snapshot e retorna o `GuidedPhasePrompt` da Fase 1 (`EXTRACT_BACKLOG`).
- `SubmitPhaseProposal` valida o payload, cria os `ChangeChunks`, reconstrói blocos determinísticos `BEGIN-END` e, quando em modo `APPROVE_ALL`, já persiste o arquivo e devolve o prompt da Fase 2 (`GENERATE_MEETING`), seguindo até a Fase 12 (`UPDATE_CURRENT_STATE`).
- Uma submissão inválida (diff corrompido ou JSON inválido) é rejeitada sem alterar o estado da fase, permitindo nova submissão imediata.

**Testes esperados:**
- Testes unitários e de integração simulando o ciclo guiado passo a passo (modo manual fase a fase e modo loop automático `APPROVE_ALL` das 12 fases).

**Validação:**
- Executar `go test -race ./internal/application/services/...`.

---

##### `DEI-20261128-001-UX-BLI-0017` Implementar comando CLI `mede-cli submit` e flag `--guided` para operação via terminal sem API Key

**Objetivo:**
Adicionar à CLI o comando `mede-cli submit` (aceitando arquivo `-f`, `--stdin` ou `-c/--content` e flag `-a/--auto-approve`) e a flag `--guided` nos comandos de ciclo para permitir que agentes operando via terminal bash conduzam o ciclo completo sem API Key.

**Contexto:**
Mesmo quando um agente de IA é invocado via terminal bash (sem cliente MCP configurado), ele pode rodar `mede-cli cycle -p "..."`, ler o prompt impresso na saída, gerar a resposta e enviá-la via `mede-cli submit -f resposta.txt` (ou via pipe `stdin`).

**Descrição:**
1. Implementar o comando `mede-cli submit` em `internal/interface/cli/commands/submit_cmd.go` com as opções:
   - `-f, --file <path>`: lê a proposta da LLM a partir de um arquivo;
   - `--stdin`: lê a proposta da LLM via `os.Stdin`;
   - `-c, --content <text>`: recebe a proposta diretamente como argumento;
   - `-a, --all`: ativa o modo `APPROVE_ALL` já aplicando, aprovando a fase atual e retornando o prompt da próxima fase.
2. Adicionar flag `--guided` aos comandos `cycle`, `init`, `approve`, `reject`, `refine` e `retry` (além do fallback automático para modo guiado quando não houver API Key configurada).
3. Formatar a exibição do `GuidedPhasePrompt` de forma clara tanto em texto legível quanto em `--json`.

**Escopo técnico provável:**
`internal/interface/cli/commands/submit_cmd.go`, `internal/interface/cli/commands/cycle_cmd.go`, `internal/interface/cli/output.go`.

**Requisitos relacionados:**
`RF-004`, `RF-009`, `RF-014`, `RF-016`, `RF-044`, `RNF-014`, `RNF-017`, `RNF-023`.

**Dependências:**
`DEI-20261128-001-UX-BLI-0015`, `DEI-20261128-001-AR-BLI-0016`.

**Estimativa:** 4 horas

**Complexidade para LLM:** LLM-1 — Comando CLI simples que lê arquivo/stdin e invoca `SubmitPhaseProposal`.

**Critérios de aceite:**
- Rodar `mede-cli --json cycle -p "evento"` sem API Key retorna JSON estruturado com `guidedPrompt` da fase atual.
- Rodar `mede-cli submit -f proposta.txt -a` aplica a proposta, avança a fase e já retorna o `guidedPrompt` da próxima fase.

**Testes esperados:**
- Testes E2E de CLI executando um ciclo completo sem API Key usando `cycle` + `submit -a` + `validate` + `commit`.

**Validação:**
- Executar `go test -race ./internal/interface/cli/...`.

---

##### `DEI-20261128-001-AR-BLI-0018` Implementar transporte e protocolo base do Servidor MCP `stdin/stdout` (`mede-cli mcp`)

**Objetivo:**
Implementar o servidor Model Context Protocol (MCP) sobre JSON-RPC 2.0 via `stdin/stdout` em `internal/interface/mcp` e expô-lo através do comando `mede-cli mcp`.

**Contexto:**
O protocolo MCP sobre `stdio` utiliza mensagens JSON-RPC 2.0 delimitadas por quebra de linha (`\n`) em `os.Stdin` e `os.Stdout`. Nenhum byte fora do JSON-RPC pode ser escrito em `os.Stdout`.

**Descrição:**
1. Implementar o motor JSON-RPC 2.0 `stdio` em `internal/interface/mcp/server.go` com leitura assíncrona linha a linha de `io.Reader` (`os.Stdin`) e escrita sincronizada em `io.Writer` (`os.Stdout`), direcionando logs internos para `os.Stderr`.
2. Implementar os handlers base da especificação MCP:
   - `initialize` (negociação de `protocolVersion`, `capabilities: { tools: {}, prompts: {}, resources: {} }` e `serverInfo: { name: "mede-cli", version: "2.0.0" }`)
   - `notifications/initialized`
   - `ping`
   - `tools/list` e roteador `tools/call`
   - `prompts/list` e `prompts/get`
   - `resources/list` e `resources/read`
3. Registrar o subcomando `mede-cli mcp` no Cobra (`internal/interface/cli/commands/mcp_cmd.go`).

**Escopo técnico provável:**
`internal/interface/mcp/server.go`, `internal/interface/mcp/protocol.go`, `internal/interface/cli/commands/mcp_cmd.go`.

**Requisitos relacionados:**
`RF-044`, `RF-046`, `RNF-001`, `RNF-021`, `RNF-022`.

**Dependências:**
`DEI-20261128-001-AR-BLI-0016`.

**Estimativa:** 4 horas

**Complexidade para LLM:** LLM-2 — Protocolo JSON-RPC 2.0 sobre `stdio` do MCP é enxuto e padronizado; não exige dependências externas pesadas.

**Critérios de aceite:**
- `mede-cli mcp` responde corretamente ao handshake `initialize`, `ping`, `tools/list`, `prompts/list` e `resources/list` seguindo a especificação MCP.
- Erros de protocolo ou parâmetros inválidos retornam códigos JSON-RPC padrão (`-32700`, `-32600`, `-32601`, `-32602`, `-32603`).
- `stdout` emite exclusivamente frames JSON-RPC válidos.

**Testes esperados:**
- Testes unitários usando `bytes.Buffer` / `io.Pipe` para validar o handshake MCP, chamadas válidas, método inexistente e JSON malformado.

**Validação:**
- Executar `go test -race ./internal/interface/mcp/...`.

---

##### `DEI-20261128-001-RF-BLI-0019` Implementar todas as MCP Tools, Prompts e Resources de governança MEDE no servidor MCP

**Objetivo:**
Registrar e implementar todas as tools, prompts e resources do MEDE-CLI no servidor MCP (`internal/interface/mcp/tools.go`, `prompts.go`, `resources.go`), permitindo que a LLM hospedeira opere qualquer comando do `mede-cli` via MCP.

**Contexto:**
A LLM que consome o servidor MCP precisa de tools com JSON Schemas claros e descrições autoexplicativas que ensinem a ordem correta do ciclo (`mede_cycle_start` -> `mede_submit_proposal` -> `mede_approve` -> ... -> `mede_validate` -> `mede_commit`).

**Descrição:**
1. Implementar as **MCP Tools** em `internal/interface/mcp/tools.go`:
   - `mede_status`: retorna o status operacional atual, fase ativa e próximas ações recomendadas.
   - `mede_config_init` / `mede_config_get`: cria ou inspeciona o `mede.config.json`.
   - `mede_init`: inicia o ciclo fundacional (baseline) ou reconstrói o banco `.mede/mede.db`, devolvendo o prompt da primeira fase.
   - `mede_cycle_start`: inicia um novo ciclo evolutivo (`prompt`, `files`, `autoApprove`), cria o snapshot e devolve o `GuidedPhasePrompt` da Fase 1 (`EXTRACT_BACKLOG`) com instruções de isolamento de contexto.
   - `mede_get_phase_prompt`: retorna novamente o `GuidedPhasePrompt` da fase atual caso a LLM precise consultá-lo.
   - `mede_submit_proposal`: recebe a resposta gerada pela LLM (`content`, `autoApprove`), valida deterministicamente, reconstrói blocos `BEGIN-END`, gera os `ChangeChunks` e, se `autoApprove` estiver ativo, já aprova a fase e devolve o `GuidedPhasePrompt` da próxima fase em loop.
   - `mede_pending`, `mede_apply`, `mede_discard`: inspeciona, aplica ou descarta `ChangeChunks` individualmente ou em lote (`all: true`).
   - `mede_approve`, `mede_reject`, `mede_refine`, `mede_reset`: aprova, rejeita, adiciona instrução de refinamento ou reseta a fase atual, devolvendo o próximo `GuidedPhasePrompt` quando aplicável.
   - `mede_files`, `mede_cat`, `mede_diff`: lista arquivos modificados/snapshot, lê conteúdo e exibe diff.
   - `mede_validate`: executa a verificação de consistência causal (`strict`).
   - `mede_commit`, `mede_rollback`: finaliza o ciclo mantendo as alterações ou restaura integralmente o snapshot inicial.
2. Implementar **MCP Resources** (`mede://status`, `mede://config`, `mede://phase/current-prompt`) e **MCP Prompts** (`mede-run-cycle`, `mede-execute-current-phase`) que já entregam o prompt pronto para o cliente MCP.

**Escopo técnico provável:**
`internal/interface/mcp/tools.go`, `internal/interface/mcp/prompts.go`, `internal/interface/mcp/resources.go`.

**Requisitos relacionados:**
`RF-001` a `RF-031`, `RF-036`, `RF-044`, `RNF-026`, `RNF-027`.

**Dependências:**
`DEI-20261128-001-AR-BLI-0018`.

**Estimativa:** 5 horas

**Complexidade para LLM:** LLM-2 — Mapeamento direto das chamadas dos serviços (`CycleService`, `ChangesService`, `StatusService`, `FilesService`, `ConsistencyCheckerService`) para os handlers MCP.

**Critérios de aceite:**
- `tools/list` anuncia todas as 18 tools com schemas de entrada JSON Schema Draft-07 válidos.
- Qualquer tool chamada abre uma conexão curta ao SQLite `WAL`, executa a operação via serviço de aplicação e retorna `content: [{ type: "text", text: ... }]` (e `isError: true` em caso de falha de validação).

**Testes esperados:**
- Testes unitários para cada tool MCP, resource e prompt.

**Validação:**
- Executar `go test -race ./internal/interface/mcp/...`.

---

##### `DEI-20261128-001-NF-BLI-0020` Implementar testes E2E do Servidor MCP `stdio` e concorrência simultânea MCP + CLI

**Objetivo:**
Validar de ponta a ponta um ciclo completo de 12 fases conduzido exclusivamente via servidor MCP `stdin/stdout` (em modo passo a passo e em modo auto-loop `autoApprove: true`), incluindo validação de acesso concorrente da CLI ao `.mede/mede.db` enquanto o servidor MCP está ativo.

**Contexto:**
Garante que o fluxo principal da v2.0 funciona exatamente como especificado pelo usuário: sem `api_key`, o `mede-cli` no modo MCP orienta a LLM chamadora fase a fase, valida os diffs/JSONs submetidos, cria e mantém todos os arquivos em `docs/` e suporta comandos CLI concorrentes sem travar o SQLite.

**Descrição:**
1. Criar cliente MCP de teste em Go que inicia o servidor MCP conectado via `io.Pipe` (e também via subprocesso `exec.Command("mede-cli", "mcp")`).
2. Executar cenário E2E 1 (Auto-Loop): `mede_cycle_start(autoApprove: true)` -> loop de 12 chamadas `mede_submit_proposal` (onde cada resposta da tool já entrega o prompt da próxima fase) -> `mede_validate(strict: true)` -> `mede_commit`.
3. Executar cenário E2E 2 (Revisão granular e Rollback): `mede_cycle_start` -> `mede_submit_proposal` -> `mede_pending` -> `mede_apply` -> `mede_approve` -> `mede_rollback`, verificando que todos os documentos vivos voltaram ao estado original e os históricos foram removidos.
4. Executar cenário E2E 3 (Concorrência MCP + CLI): enquanto o processo `mede-cli mcp` está com ciclo aberto, executar `mede-cli status` e `mede-cli files` em paralelo no mesmo diretório do projeto.

**Escopo técnico provável:**
`internal/interface/mcp/mcp_e2e_test.go`.

**Requisitos relacionados:**
`RF-004` a `RF-029`, `RNF-009`, `RNF-010`, `RNF-012`, `RNF-031`.

**Dependências:**
`DEI-20261128-001-UX-BLI-0017`, `DEI-20261128-001-RF-BLI-0019`.

**Estimativa:** 3 horas

**Complexidade para LLM:** LLM-2 — Teste de integração/E2E automatizado cobrindo o fluxo completo da v2.0.

**Critérios de aceite:**
- Todos os 3 cenários E2E passam sem flakiness e com detector de race condition (`-race`) ativo.
- Todos os 11 documentos gerados no ciclo E2E via MCP são idênticos aos gerados pelo fluxo clássico.

**Testes esperados:**
- Suíte E2E `mcp_e2e_test.go`.

**Validação:**
- Executar `go test -race -v ./internal/interface/mcp/...`.

---

## Épico 5 — Provedores HTTP de LLM (Modo Autônomo com API Key / OAuth / ADC) e Interface TUI / REPL Charmbracelet

### Objetivo
Completar o modo híbrido (`DEC-002`) implementando em Go os provedores HTTP de LLM (OpenAI / OpenAI-compatible, Anthropic, Gemini, Ollama, Azure OpenAI) com retry exponencial e autenticação (`apiKey`, `oauth` Device Code / PKCE com cofre local `~/.mede/keys.json` AES-GCM, e `adc`), os comandos `mede-cli llm` (`test`, `login`, `logout`) e a experiência interativa de terminal (REPL e TUI moderna com Charmbracelet `bubbletea` + `lipgloss`).

### Valor entregue
Usuários que desejarem rodar o `mede-cli` de forma autônoma com `api_key`, OAuth, ADC ou Ollama local continuam tendo 100% das capacidades da v1.2.1, além de uma TUI/REPL nativa em Go muito mais rápida e leve que a antiga TUI em React/Ink.

### Escopo
- Clientes HTTP em Go para OpenAI/OpenRouter, Anthropic, Gemini, Ollama e Azure OpenAI + retry com backoff exponencial.
- Cofre criptografado `~/.mede/keys.json` (`AES-256-GCM`), fluxos OAuth (Device Code e PKCE com callback local), estratégia ADC e comandos `mede-cli llm`, `mede-cli llm test`, `mede-cli llm login`, `mede-cli llm logout`.
- Console interativo REPL (`mede-cli --repl`) e TUI interativa com `charmbracelet/bubbletea` e `charmbracelet/lipgloss` quando `mede-cli` é executado sem argumentos em um TTY.

### Requisitos atendidos
`RF-032`, `RF-033`, `RF-034`, `RF-035`, `RF-044`, `RF-045`, `RNF-005`, `RNF-013`, `RNF-017`, `RNF-018`, `RNF-019`, `RNF-023`.

### Dependências
Épico 3 e Épico 4.

### Critérios de conclusão
- Todos os 5 provedores de LLM e os 3 modos de autenticação (`apiKey`, `oauth`, `adc`) + modo `agent` (MCP/Guiado) são exibidos no dashboard `mede-cli llm` e possuem testes com `httptest.Server`.
- Executar `mede-cli` sem argumentos em um terminal interativo abre a TUI Bubble Tea; `mede-cli --repl` abre o console interativo REPL.

---

### Sprint 5 — Provedores de LLM, Autenticação OAuth/ADC/Vault e TUI/REPL com Bubble Tea

#### Objetivo
Entregar a camada de integração HTTP de LLMs para o modo autônomo e as interfaces interativas TUI e REPL em Go.

#### Entregável
Comandos `mede-cli llm` (`test`, `login`, `logout`), REPL e TUI Bubble Tea funcionando e testados.

#### Esforço planejado
20 horas.

#### Critérios de conclusão
- Suíte de testes dos provedores HTTP (`httptest.Server`), cofre criptográfico, OAuth e ViewModel da TUI/REPL 100% passando.

#### Tarefas

##### `DEI-20261128-001-RF-BLI-0021` Implementar adaptadores HTTP de provedores de LLM (OpenAI, Anthropic, Gemini, Ollama, Azure) e Retry

**Objetivo:**
Implementar em `internal/infrastructure/llm` a interface `LlmProvider`, a `LlmProviderFactory`, o resolvedor de perfis por fase (`LlmConfigResolver`), o utilitário de retry com backoff exponencial e os 5 clientes HTTP nativos em Go.

**Contexto:**
Quando o usuário configura uma `api_key` (ou Ollama local), o `mede-cli` realiza a chamada HTTP diretamente sem precisar de SDKs pesados, usando `net/http` padrão do Go com timeout configurável e até 5 retentativas com backoff exponencial para erros transitórios ou falhas de formato de diff.

**Descrição:**
1. Implementar `WithRetry` em `internal/shared/retry.go` com backoff exponencial e jitter.
2. Implementar `LlmConfigResolver` em `internal/shared/llm_config_resolver.go` resolvendo perfis por fase metodológica sem vazar o endpoint padrão da OpenAI para outros provedores.
3. Implementar os provedores em `internal/infrastructure/llm/`:
   - `OpenAiLlmProvider` (suportando OpenAI, OpenRouter e qualquer endpoint `openai-compatible`)
   - `AnthropicLlmProvider`
   - `GeminiLlmProvider`
   - `OllamaLlmProvider`
   - `AzureOpenAiLlmProvider`
4. Implementar `LlmProviderFactory` instanciando o provedor correto para cada fase.

**Escopo técnico provável:**
`internal/shared/retry.go`, `internal/shared/llm_config_resolver.go`, `internal/infrastructure/llm/*.go`.

**Requisitos relacionados:**
`RF-032`, `RF-033`, `RF-034`, `RF-035`, `RNF-005`, `RNF-022`, `RNF-023`.

**Dependências:**
`DEI-20261128-001-AR-BLI-0003`.

**Estimativa:** 5 horas

**Complexidade para LLM:** LLM-2 — Payloads JSON de chat completions de cada provedor já estão mapeados em `src/infrastructure/llm/*-provider.ts`; em Go são chamadas `net/http` diretas e fáceis de testar com `httptest.NewServer`.

**Critérios de aceite:**
- Cada provedor monta os headers, endpoint e payload JSON corretos e extrai o texto da resposta.
- Erros HTTP 429 / 5xx disparam retry automático com backoff exponencial.
- Perfis secundários de Gemini, Anthropic e Ollama usam seus respectivos endpoints padrão quando o endpoint não é sobrescrito no perfil.

**Testes esperados:**
- Testes unitários com `httptest.NewServer` para os 5 provedores, `LlmConfigResolver` e `WithRetry`.

**Validação:**
- Executar `go test -race ./internal/infrastructure/llm/... ./internal/shared/...`.

---

##### `DEI-20261128-001-NF-BLI-0022` Implementar cofre de segredos (`~/.mede/keys.json`), estratégias OAuth (Device Code / PKCE), ADC e comandos `mede-cli llm`

**Objetivo:**
Portar o cofre criptografado de credenciais (`SecretVault` com AES-256-GCM), as estratégias de autenticação `apiKey`, `oauth` (Device Code para Azure/Google e PKCE com servidor local de callback para OpenRouter), `adc` (Application Default Credentials) e `agent` (Modo Guiado/MCP), além dos comandos `mede-cli llm`, `mede-cli llm test`, `mede-cli llm login` e `mede-cli llm logout`.

**Contexto:**
Mantém compatibilidade com todos os modos de autenticação introduzidos na v1.1.0 e adiciona ao dashboard `mede-cli llm` a indicação clara de quando o projeto está operando em **Modo Guiado / MCP (Sem API Key)**.

**Descrição:**
1. Implementar `Crypto` e `SecretVault` (`internal/shared/crypto.go`, `internal/shared/secret_vault.go`) lendo e gravando credenciais cifradas em `~/.mede/keys.json` com permissão restrita (`0600`).
2. Implementar `OAuthDeviceCodeFlow`, `OpenRouterPkceFlow` (servidor HTTP local temporário na porta `callbackPort` padrão 8765) e `AdcAuthStrategy` em `internal/infrastructure/llm/`.
3. Implementar `LlmService` (`internal/application/services/llm_service.go`) exibindo o dashboard completo de provedores, perfis por fase e status do modo MCP/Guiado, além de `Test`, `Login` e `Logout`.
4. Conectar os subcomandos Cobra `llm`, `llm test -p`, `llm login` e `llm logout` em `internal/interface/cli/commands/llm_cmd.go`.

**Escopo técnico provável:**
`internal/shared/crypto.go`, `internal/shared/secret_vault.go`, `internal/infrastructure/llm/auth*.go`, `internal/application/services/llm_service.go`, `internal/interface/cli/commands/llm_cmd.go`.

**Requisitos relacionados:**
`RF-032`, `RF-033`, `RNF-013`, `RNF-014`.

**Dependências:**
`DEI-20261128-001-RF-BLI-0021`.

**Estimativa:** 5 horas

**Complexidade para LLM:** LLM-2 — Fluxos OAuth e cofre AES-GCM já estão desenhados na base atual e utilizam apenas a biblioteca padrão `crypto/aes`, `crypto/cipher` e `net/http` do Go.

**Critérios de aceite:**
- `mede-cli llm` exibe a tabela de provedores suportados, as rotas de perfil por fase e indica se o modo ativo é `Autonomous (API Key / OAuth / ADC)` ou `Agent-Guided (MCP / No API Key Required)`.
- `mede-cli llm login` e `mede-cli llm logout` salvam e removem tokens cifrados no cofre local.
- `mede-cli llm test -p "..."` executa um prompt isolado quando há provedor configurado.

**Testes esperados:**
- Testes unitários para `Crypto`, `SecretVault`, fluxos OAuth simulados com `httptest.NewServer`, `AdcAuthStrategy` e `LlmService`.

**Validação:**
- Executar `go test -race ./internal/shared/... ./internal/infrastructure/llm/... ./internal/application/services/...`.

---

##### `DEI-20261128-001-UX-BLI-0023` Implementar console interativo REPL (`mede-cli --repl`) e `TuiViewModelService`

**Objetivo:**
Implementar a sessão REPL interativa (`mede-cli --repl` ou fallback quando não for TTY interativo de TUI) e o serviço `TuiViewModelService` que projeta o estado completo do ciclo, fases, chunks de diff e backlog para a TUI.

**Contexto:**
Na v1.x, `repl.ts` permitia digitar comandos interativamente (`mede> status`, `mede> cycle -p "..."`, `mede> approve`, `mede> exit`) reaproveitando a mesma árvore de comandos da CLI, enquanto `tui-view-model-service.ts` alimentava a interface visual de terminal.

**Descrição:**
1. Implementar o parser de linha de comando com suporte a argumentos entre aspas e o loop REPL em `internal/interface/cli/repl.go`, reaproveitando o comando raiz Cobra sem encerrar o processo em caso de erro ou `--help`.
2. Implementar `TuiViewModelService` em `internal/application/services/tui_viewmodel_service.go` agregando metadados do projeto, ciclo ativo, lista das 12 fases com status, chunk de diff corrente, contadores de backlog e últimos eventos operacionais.

**Escopo técnico provável:**
`internal/interface/cli/repl.go`, `internal/application/services/tui_viewmodel_service.go`.

**Requisitos relacionados:**
`RF-030`, `RF-044`, `RF-045`, `RNF-017`, `RNF-018`, `RNF-019`.

**Dependências:**
`DEI-20261128-001-UX-BLI-0015`.

**Estimativa:** 4 horas

**Complexidade para LLM:** LLM-1 — REPL utiliza `bufio.Scanner` sobre `stdin` despachando para a instância Cobra; `TuiViewModelService` é uma projeção de leitura sobre os repositórios existentes.

**Critérios de aceite:**
- `mede-cli --repl` abre o prompt `mede> `, executa qualquer comando da CLI, suporta `help`, `exit` e `quit`, e não derruba a sessão quando um comando retorna erro.
- `TuiViewModelService` retorna o snapshot completo do estado visual do projeto com ciclo aberto ou fechado.

**Testes esperados:**
- Testes unitários da sessão REPL (simulando `stdin`/`stdout` com buffers) e do `TuiViewModelService`.

**Validação:**
- Executar `go test -race ./internal/interface/cli/... ./internal/application/services/...`.

---

##### `DEI-20261128-001-UX-BLI-0024` Implementar TUI interativa em Go com Charmbracelet (`bubbletea` + `lipgloss`)

**Objetivo:**
Implementar a Interface Gráfica de Terminal (TUI) do MEDE-CLI v2.0 utilizando `github.com/charmbracelet/bubbletea` e `github.com/charmbracelet/lipgloss` em `internal/interface/tui`, acionada quando `mede-cli` é executado sem argumentos em um terminal interativo (TTY).

**Contexto:**
Conforme decidido (`DEC-006`), a TUI em React/Ink da v1.x é substituída por Charmbracelet (`bubbletea` + `lipgloss`), eliminando React do binário e oferecendo um painel visual rápido para navegar pelas fases do ciclo, visualizar diffs coloridos, aplicar/descartar chunks (`a`/`d`), aprovar/rejeitar fases (`A`/`R`), validar (`v`), commitar (`c`) ou fazer rollback (`x`).

**Descrição:**
1. Implementar o `tea.Model` (`Init`, `Update`, `View`) em `internal/interface/tui/model.go` alimentado pelo `TuiViewModelService`.
2. Renderizar com `lipgloss`:
   - Cabeçalho com nome do projeto, idioma, modo de LLM (`Agent-Guided MCP` ou provedor ativo) e status do ciclo;
   - Painel lateral com as 12 fases do ciclo e indicadores visuais de progresso (`PENDING`, `REFINING`, `AWAITING_APPROVAL`, `APPROVED`, `REJECTED`);
   - Painel central exibindo o diff colorido do `ChangeChunk` atual (ou o `GuidedPhasePrompt` quando aguardando submissão da LLM) e resumo do backlog;
   - Rodapé com atalhos de teclado e linha de comando integrada (`:` para digitar comandos como `cycle -p "..."` ou `refine -p "..."`).
3. Integrar no `root.go`: quando `len(os.Args) == 1`, se `stdout` for TTY, inicia a TUI Bubble Tea; caso contrário, inicia o REPL.

**Escopo técnico provável:**
`internal/interface/tui/model.go`, `internal/interface/tui/styles.go`, `internal/interface/cli/root.go`.

**Requisitos relacionados:**
`RF-013`, `RF-030`, `RF-044`, `RF-045`, `RNF-017`, `RNF-018`, `RNF-019`, `RNF-020`.

**Dependências:**
`DEI-20261128-001-UX-BLI-0023`.

**Estimativa:** 6 horas

**Complexidade para LLM:** LLM-2 — Arquitetura Elm (`Model-Update-View`) do Bubble Tea é modular e testável enviando mensagens `tea.KeyMsg` diretamente ao método `Update`.

**Critérios de aceite:**
- A TUI renderiza sem panic em qualquer estado do projeto (sem ciclo, em refinamento de chunk, aguardando aprovação de fase, aguardando submissão de LLM ou aguardando commit).
- Teclas de atalho para aplicar/descartar chunk, aprovar/rejeitar fase, alternar abas e sair (`q` / `Ctrl+C`) funcionam e atualizam o `ViewModel`.

**Testes esperados:**
- Testes unitários do `tea.Model` enviando `tea.KeyMsg` e validando as transições de estado e a string renderizada por `View()`.

**Validação:**
- Executar `go test -race ./internal/interface/tui/...`.

---

## Épico 6 — Auto-Atualização (`update`), Remoção do Legado v1.x, Distribuição Multiplataforma, CI/CD e Documentação v2.0

### Objetivo
Implementar o comando `mede-cli update` para o binário Go, remover definitivamente todo o código legado TypeScript/Node.js da v1.x do repositório, configurar o empacotamento multiplataforma (binários estáticos para Windows, Linux e macOS + wrapper npm compatível com `npm i -g mede-cli`), atualizar o pipeline de CI/CD no GitHub Actions e atualizar a documentação técnica (`readme.md`, `arquitetura.md`, `specs.md`, `DISTRIBUICAO.md`, `CHANGELOG.md` e skill `mede-cli`).

### Valor entregue
Repositório 100% limpo em Go, com CI/CD moderno, distribuição multiplataforma pronta para release v2.0.0 e documentação operacional e skills atualizadas para orientar agentes a usarem o `mede-cli` v2.0 via MCP `stdio` ou CLI sem necessidade de API Key.

### Escopo
- Comando `mede-cli update` verificando releases e atualizando o binário/pacote.
- Remoção de `src/`, `node_modules/`, `dist/`, `tsconfig.json`, `tsdown.config.ts`, `vitest*.ts`, `eslint.config.js` e limpeza do repositório para a árvore Go definitiva.
- Configuração de build e distribuição multiplataforma (`.goreleaser.yaml`, `Makefile` / scripts de build e wrapper `package.json` leve para manter `npm i -g mede-cli` funcional).
- Atualização dos workflows do GitHub Actions (`.github/workflows/`) segundo a skill `stack-moderna`.
- Atualização de `readme.md`, `arquitetura.md`, `specs.md`, `specs-alt.md`, `CLAUDE.md`, `DISTRIBUICAO.md`, `CHANGELOG.md` e `.agents/skills/mede-cli/SKILL.md`.
- Execução da bateria final de validação, cobertura, smoke test do binário e atualização de `rastreamento.md` e `memory-stage-004.md`.

### Requisitos atendidos
`RNF-001`, `RNF-021`, `RNF-022`, `RNF-030`, `RNF-031`, `DEC-001`.

### Dependências
Épicos 1 a 5.

### Critérios de conclusão
- Nenhum código TypeScript/Node.js da v1.x resta em `src/`.
- `go vet ./...`, `golangci-lint` (ou `go test -race -cover ./...`) e builds cruzados (`GOOS=windows`, `GOOS=linux`, `GOOS=darwin`) compilam com zero warnings.
- Documentação e skill `.agents/skills/mede-cli/SKILL.md` refletem o uso do binário Go e do servidor MCP `mede-cli mcp`.

---

### Sprint 6 — Comando `update`, Limpeza do Legado v1.x, Build Multiplataforma, CI/CD e Documentação v2.0

#### Objetivo
Concluir a transição definitiva do repositório para Go v2.0.0, validar qualidade, cobertura e distribuição multiplataforma e atualizar toda a documentação operacional.

#### Entregável
MEDE-CLI v2.0.0 pronto para release, repositório limpo apenas com a stack Go, CI/CD atualizado e documentação sincronizada.

#### Esforço planejado
22 horas.

#### Critérios de conclusão
- Todas as 6 tarefas da Sprint 6 concluídas, cobertura global de testes validada e binário `mede-cli` v2.0.0 homologado nos modos CLI, REPL, TUI e MCP `stdio`.

#### Tarefas

##### `DEI-20261128-001-OP-BLI-0025` Implementar comando `mede-cli update` para verificação e atualização de versão na v2.0

**Objetivo:**
Implementar o comando `mede-cli update` em Go, consultando a versão mais recente publicada (GitHub Releases / npm registry) e executando a atualização automática para o ambiente do usuário.

**Contexto:**
Preserva o comando `mede-cli update` introduzido na v1.2.0, adaptado para atualizar o binário Go (ou o pacote global npm caso tenha sido instalado via wrapper npm).

**Descrição:**
1. Implementar `UpdateService` / `UpdateCommand` em `internal/interface/cli/commands/update_cmd.go`.
2. Consultar a última versão estável disponível com timeout seguro, comparar com a versão atual (`2.0.0`) usando SemVer e exibir versão de origem e versão de destino.
3. Suportar substituição segura do binário / atualização global informando o resultado em modo texto e `--json`.

**Escopo técnico provável:**
`internal/interface/cli/commands/update_cmd.go`.

**Requisitos relacionados:**
`RF-044`, `RNF-021`.

**Dependências:**
`DEI-20261128-001-UX-BLI-0010`.

**Estimativa:** 3 horas

**Complexidade para LLM:** LLM-1 — Funcionalidade autocontida e facilmente testável com `httptest.NewServer`.

**Critérios de aceite:**
- `mede-cli update` identifica quando já está na versão mais recente e quando há nova versão disponível.
- Falhas de rede retornam mensagem amigável sem travar a CLI.

**Testes esperados:**
- Testes unitários simulando respostas de registro de versão (já atualizado, nova versão disponível, erro HTTP).

**Validação:**
- Executar `go test -race ./internal/interface/cli/...`.

---

##### `DEI-20261128-001-AR-BLI-0026` Remover código legado TypeScript/Node.js da v1.x e higienizar árvore do repositório

**Objetivo:**
Remover definitivamente o código-fonte e configurações de build da v1.x em TypeScript/Node.js (`src/`, `tsconfig.json`, `tsdown.config.ts`, `vitest*.ts`, `eslint.config.js`, `.prettierrc.json`, `package-lock.json`), consolidando o repositório exclusivamente em Go.

**Contexto:**
Conforme definido pelo usuário (`"no mesmo repositorio, a v1 morre, entao nao precisa manter em outro branch, a v1.0 a partir de agora, morreu"`), após todas as funcionalidades e testes da v1.2.1 estarem portados e passando em Go, a árvore antiga deve ser removida para evitar código morto e ambiguidade.

**Descrição:**
1. Verificar que todos os testes equivalentes de `src/**/*.test.ts` estão cobertos pelos pacotes `internal/**/*_test.go`.
2. Remover o diretório `src/` e arquivos de ferramental TypeScript (`tsconfig.json`, `tsdown.config.ts`, `vitest.config.ts`, `vitest.integration.config.ts`, `eslint.config.js`, `.prettierrc.json`, `.prettierignore`).
3. Atualizar `.gitignore` para artefatos Go (`bin/`, `dist/`, `coverage.out`, `.mede/`) mantendo `locales/` e `docs/` intactos.

**Escopo técnico provável:**
Remoção de `src/**` e arquivos de build TS; atualização de `.gitignore`.

**Requisitos relacionados:**
`RNF-022`, `RNF-029`, `DEC-001`.

**Dependências:**
`DEI-20261128-001-NF-BLI-0020`, `DEI-20261128-001-UX-BLI-0024`, `DEI-20261128-001-OP-BLI-0025`.

**Estimativa:** 3 horas

**Complexidade para LLM:** LLM-1 — Limpeza direta de arquivos legados com verificação de `git status` e `go test ./...`.

**Critérios de aceite:**
- Diretório `src/` e configs de TypeScript removidos.
- `go build ./cmd/mede-cli` e `go test -race ./...` continuam executando com 100% de sucesso usando `locales/` e `docs/`.

**Testes esperados:**
- Execução completa de `go test -race ./...` após a remoção.

**Validação:**
- Conferir árvore de arquivos na raiz e rodar `go test ./...`.

---

##### `DEI-20261128-001-OP-BLI-0027` Configurar empacotamento multiplataforma (GoReleaser + Makefile + wrapper npm v2.0.0)

**Objetivo:**
Configurar a compilação cruzada estática (`CGO_ENABLED=0`) do `mede-cli` v2.0.0 para Windows (`amd64`, `arm64`), Linux (`amd64`, `arm64`) e macOS (`amd64`, `arm64`) com checksums SHA-256 via `.goreleaser.yaml`, `Makefile` e manter um `package.json` leve de distribuição npm para que `npm i -g mede-cli` continue funcionando como esperado pelo `harness.md`.

**Contexto:**
Seguindo a skill `app-desktop-console` e a seção 16 do `harness.md` (`npm i -g mede-cli` / binário direto), o projeto em Go deve produzir binários estáticos prontos para GitHub Releases e também permitir instalação via npm sem exigir compilação C++ na máquina do usuário.

**Descrição:**
1. Criar `.goreleaser.yaml` configurando builds `CGO_ENABLED=0` para `linux`, `windows`, `darwin` (`amd64` e `arm64`), injeção de `-ldflags "-s -w -X main.version={{.Version}} -X main.buildTime={{.Date}}"`, arquivos `.tar.gz`/`.zip` e `checksums.txt` (`sha256`).
2. Criar `Makefile` com alvos padronizados: `format` (`gofmt`), `lint` (`go vet`), `test`, `coverage`, `build` e `build-all`.
3. Configurar o wrapper de distribuição npm (`package.json` v2.0.0 + script `bin/mede-cli.js`) que resolve/executa o binário Go compilado da plataforma.

**Escopo técnico provável:**
`.goreleaser.yaml`, `Makefile`, `package.json`, `bin/mede-cli.js`.

**Requisitos relacionados:**
`RNF-001`, `RNF-021`, `RNF-022`.

**Dependências:**
`DEI-20261128-001-AR-BLI-0026`.

**Estimativa:** 4 horas

**Complexidade para LLM:** LLM-2 — Configuração padrão de distribuição de CLIs em Go (GoReleaser + npm binary wrapper).

**Critérios de aceite:**
- Cross-build local com `GOOS=windows GOARCH=amd64`, `GOOS=linux GOARCH=amd64` e `GOOS=darwin GOARCH=arm64` gera os binários estáticos sem erros.
- Alvos do `Makefile` (`format`, `lint`, `test`, `coverage`, `build`) funcionam conforme o padrão do `harness.md`.

**Testes esperados:**
- Smoke test executando o binário compilado (`mede-cli --version`, `mede-cli --json status`, `mede-cli --help`).

**Validação:**
- Executar `go build` para os 3 sistemas operacionais alvo e validar o binário local.

---

##### `DEI-20261128-001-OP-BLI-0028` Atualizar pipelines de CI/CD no GitHub Actions e Dockerfile para Go (Stack Moderna)

**Objetivo:**
Atualizar os workflows do GitHub Actions (`.github/workflows/`) e configuração de containerização (se existente) para a stack Go moderna, utilizando as últimas actions estáveis (`actions/checkout@v4`, `actions/setup-go@v5`, `golangci/golangci-lint-action@v6`, `goreleaser/goreleaser-action@v6`) conforme a skill `stack-moderna`.

**Contexto:**
O CI atual do repositório foi desenhado para Node.js (`npm ci`, `npm run typecheck`, `npm test`). Com a v2.0 em Go, o CI deve validar formatação (`gofmt`), análise estática (`go vet` / `golangci-lint`), testes com race detector e cobertura (`go test -race -coverprofile=coverage.out ./...`) e build multiplataforma.

**Descrição:**
1. Inspecionar e atualizar `.github/workflows/` para usar Go estável atual (`go-version-file: 'go.mod'`), cache nativo do `actions/setup-go@v5`, verificação de formatação, `go vet ./...`, testes com cobertura e matriz de build (`ubuntu-latest`, `windows-latest`, `macos-latest`).
2. Configurar job de release automatizada com GoReleaser disparado por tags `v*`.

**Escopo técnico provável:**
`.github/workflows/*.yml`.

**Requisitos relacionados:**
`RNF-021`, `RNF-031`.

**Dependências:**
`DEI-20261128-001-OP-BLI-0027`.

**Estimativa:** 3 horas

**Complexidade para LLM:** LLM-1 — Configuração declarativa de GitHub Actions seguindo as diretrizes da skill `stack-moderna`.

**Critérios de aceite:**
- Workflows YAML válidos, usando apenas versões estáveis modernas de actions e validando lint, testes, cobertura e build em Go.

**Testes esperados:**
- Validação sintática dos arquivos YAML de workflow e execução local dos mesmos comandos do pipeline.

**Validação:**
- Executar localmente todos os comandos definidos nos steps do workflow.

---

##### `DEI-20261128-001-OP-BLI-0029` Atualizar documentação técnica (`readme.md`, `arquitetura.md`, `specs.md`, `DISTRIBUICAO.md`, `CHANGELOG.md`) e skill `mede-cli`

**Objetivo:**
Atualizar toda a documentação técnica da raiz do repositório e a skill `.agents/skills/mede-cli/SKILL.md` para refletir a arquitetura em Go da v2.0, o servidor MCP `stdin/stdout` (`mede-cli mcp`), o modo guiado sem API Key (`mede-cli submit` / `--guided`) e os guias de configuração em clientes MCP (Claude Code, Cursor, Antigravity, VS Code).

**Contexto:**
Conforme a Seção 12 do `harness.md`, a documentação operacional deve acompanhar toda mudança arquitetural relevante, sem editar diretamente os documentos vivos de `docs/` fora de um ciclo MEDE (os documentos de `docs/` são governados pelo próprio `mede-cli`).

**Descrição:**
1. Atualizar `readme.md` na raiz com:
   - Nova arquitetura v2.0 em Go (binário único sem dependência de Node.js ou compilador C++);
   - Seção completa de **Uso como Servidor MCP (`mede-cli mcp`) sem API Key**, com exemplos de configuração JSON para Claude Desktop / Claude Code, Cursor, Antigravity e VS Code;
   - Seção do **Modo Guiado via CLI (`mede-cli cycle` + `mede-cli submit`)** e do loop automático (`approve -a`);
   - Manutenção da seção de uso autônomo com `api_key`, `oauth`, `adc` e Ollama.
2. Atualizar `arquitetura.md`, `specs.md`, `specs-alt.md`, `CLAUDE.md`, `DISTRIBUICAO.md` e `CHANGELOG.md` (adicionando a entrada `[2.0.0]`).
3. Atualizar `.agents/skills/mede-cli/SKILL.md` substituindo a chamada antiga via `node ".../dist/cli/index.mjs"` e leitura de `.chave.txt` pelo uso direto do binário `mede-cli` e das tools do servidor MCP `mede-cli mcp` sem necessidade de API Key.

**Escopo técnico provável:**
`readme.md`, `arquitetura.md`, `specs.md`, `specs-alt.md`, `CLAUDE.md`, `DISTRIBUICAO.md`, `CHANGELOG.md`, `.agents/skills/mede-cli/SKILL.md`.

**Requisitos relacionados:**
`RF-044`, `RNF-017`, `RNF-018`.

**Dependências:**
`DEI-20261128-001-OP-BLI-0027`, `DEI-20261128-001-OP-BLI-0028`.

**Estimativa:** 5 horas

**Complexidade para LLM:** LLM-1 — Documentação técnica direta baseada nas implementações já concluídas nas sprints anteriores.

**Critérios de aceite:**
- Todos os documentos técnicos da raiz e a skill `mede-cli` descrevem com precisão os comandos, a árvore Go de 5 camadas, o servidor MCP `stdio` e o fluxo sem API Key.
- Nenhuma referência obsoleta a `better-sqlite3` ou `dist/cli/index.mjs` permanece nas instruções operacionais da v2.0.

**Testes esperados:**
- Revisão documental cruzada contra os comandos de `mede-cli --help` e `tools/list` do servidor MCP.

**Validação:**
- Verificar links e consistência entre `readme.md`, `arquitetura.md`, `specs.md` e `.agents/skills/mede-cli/SKILL.md`.

---

##### `DEI-20261128-001-NF-BLI-0030` Executar validação final de cobertura, smoke test E2E (CLI + MCP) e fechamento do Ciclo 004 no MEDE-CLI v2.0

**Objetivo:**
Executar a bateria completa de qualidade exigida pelo `harness.md` (formatação, lint, testes unitários/integração/E2E, cobertura ≥ 70% global / ≥ 85% no domínio, build do binário `mede-cli`) e utilizar o próprio **MEDE-CLI v2.0 em modo Guiado/MCP (sem API Key)** para rodar o ciclo documental do Ciclo 004 (`memory-stage-004.md`), atualizando `rastreamento.md`.

**Contexto:**
Valida na prática ("dogfooding") a nova versão 2.0 em Go sem API Key: o próprio agente usa o `mede-cli` v2.0 recém-compilado para processar o `memory-stage-004.md`, validar a consistência causal (`mede-cli validate`) e registrar todas as evidências em `rastreamento.md`.

**Descrição:**
1. Executar `gofmt -s -w .`, `go vet ./...`, `go test -race -coverprofile=coverage.out ./...` e `go tool cover -func=coverage.out`, garantindo o cumprimento das metas de cobertura do `harness.md`.
2. Compilar o binário final `mede-cli` (`mede-cli.exe` no Windows) e validar `mede-cli --version`, `mede-cli status`, `mede-cli validate` e `mede-cli mcp`.
3. Atualizar `memory-stage-004.md` e `rastreamento.md` com todos os comandos executados, resultados reais de cobertura e status final de todas as 30 tarefas.

**Escopo técnico provável:**
`memory-stage-004.md`, `rastreamento.md`.

**Requisitos relacionados:**
`RNF-001` a `RNF-032`.

**Dependências:**
`DEI-20261128-001-OP-BLI-0029`.

**Estimativa:** 4 horas

**Complexidade para LLM:** LLM-1 — Execução de comandos de verificação, aferição de cobertura e registro factual no `memory-stage-004.md` e `rastreamento.md`.

**Critérios de aceite:**
- Todos os pacotes Go compilam e passam nos testes sem warnings e com cobertura dentro da meta do `harness.md`.
- Binário `mede-cli` v2.0.0 executa comandos CLI e responde ao protocolo MCP `stdio` com sucesso.
- `memory-stage-004.md` e `rastreamento.md` estão 100% atualizados com as saídas reais dos comandos.

**Testes esperados:**
- Suíte completa `go test -race -cover ./...` e smoke test real do binário `mede-cli`.

**Validação:**
- Conferir saída de `go tool cover -func=coverage.out` e `mede-cli --version`.

---

## Resumo de Estimativas

### Esforço por Sprint

| Sprint | Nome | Tarefas | Esforço Planejado |
|---|---|---:|---:|
| **Sprint 1** | Fundação em Go, Domínio, Config, Prompts Embutidos e Repositórios SQLite/FS | 5 (`0001` a `0005`) | 22 horas |
| **Sprint 2** | Motor de Diff, Pipeline `BEGIN-END`, Reconstrução de Estado e Comandos de Inspeção/Config | 5 (`0006` a `0010`) | 21 horas |
| **Sprint 3** | Sincronização de Backlog, Validação Causal (`validate`), Change-Sets e Orquestração do Ciclo | 5 (`0011` a `0015`) | 23 horas |
| **Sprint 4** | Modo Guiado sem API Key, Loop Automático Orientado, `mede-cli submit` e Servidor MCP `stdio` | 5 (`0016` a `0020`) | 21 horas |
| **Sprint 5** | Provedores de LLM, Autenticação OAuth/ADC/Vault e TUI/REPL com Bubble Tea | 4 (`0021` a `0024`) | 20 horas |
| **Sprint 6** | Comando `update`, Limpeza do Legado v1.x, Build Multiplataforma, CI/CD e Documentação v2.0 | 6 (`0025` a `0030`) | 22 horas |
| **Total** | **6 Sprints** | **30 tarefas** | **129 horas** |

*(Nota: A soma exata das 30 tarefas individuais é de **129 horas**, distribuídas equilibradamente entre 20h e 23h por sprint ao longo de 6 semanas).*

### Esforço por Épico

| Épico | Nome | Sprints | Tarefas | Esforço Total |
|---|---|---|---:|---:|
| **Épico 1** | Fundação Go, Domínio MEDE, Persistência SQLite WAL e Filesystem Seguro | Sprint 1 | 5 | 22 horas |
| **Épico 2** | Motor de Diffs, Pipeline Determinístico `BEGIN-END`, Reconstrução e Primeira Fatia Vertical CLI | Sprint 2 | 5 | 21 horas |
| **Épico 3** | Motor Causal de Ciclo, Fases, Change-Sets, Snapshot e Validação Causal (`validate`) | Sprint 3 | 5 | 23 horas |
| **Épico 4** | Inversão de Controle (Modo Guiado sem API Key) e Servidor MCP `stdin/stdout` | Sprint 4 | 5 | 21 horas |
| **Épico 5** | Provedores HTTP de LLM (Modo Autônomo com API Key / OAuth / ADC) e Interface TUI / REPL Charmbracelet | Sprint 5 | 4 | 20 horas |
| **Épico 6** | Auto-Atualização (`update`), Remoção do Legado v1.x, Distribuição Multiplataforma, CI/CD e Documentação v2.0 | Sprint 6 | 6 | 22 horas |
| **Total** | **6 Épicos** | **Sprints 1 a 6** | **30** | **129 horas** |

---

## Distribuição de Complexidade para LLM

| Classificação | Quantidade de Tarefas | Percentual |
|---|---:|---:|
| **LLM-1 (Simples)** | 12 | 40,0% |
| **LLM-2 (Moderada)** | 18 | 60,0% |
| **LLM-3 (Complexa)** | 0 | 0,0% |
| **LLM-4 (Alta complexidade)** | 0 | 0,0% |
| **LLM-5 (Decisão ou investigação)** | 0 | 0,0% |
| **Total (`LLM-1 + LLM-2`)** | **30** | **100,0%** |

> **Destaque sobre a decomposição:** Todas as decisões arquiteturais e de design abertas (que seriam `LLM-4` ou `LLM-5`) foram previamente resolvidas e formalizadas junto ao usuário no `memory-stage-004.md` (`DEC-001` a `DEC-006`). Tarefas potencialmente amplas (como o `PhaseConversationService`, o servidor MCP e a camada SQLite) foram subdivididas em tarefas menores de até 6 horas (`LLM-1` e `LLM-2`), garantindo que qualquer agente ou desenvolvedor consiga executá-las sequencialmente sem precisar redesenhar a solução.

---

## Dependências Críticas

1. **`DEI-20261128-001-AR-BLI-0004` (SQLite Pure-Go `WAL` e `UnitOfWork`):** Fundação de persistência obrigatória para todos os repositórios e para a coexistência sem bloqueios entre o processo MCP `stdio` e comandos CLI concorrentes.
2. **`DEI-20261128-001-RF-BLI-0006` e `DEI-20261128-001-AR-BLI-0008` (Motor de Diff por Linha + Pipeline Determinístico `BEGIN-END`):** Núcleo algorítmico que garante que a geração documental na v2.0 produza exatamente os mesmos artefatos e tabelas determinísticas da v1.2.1.
3. **`DEI-20261128-001-RF-BLI-0012` e `DEI-20261128-001-AR-BLI-0016` (Separação `PreparePhasePrompt` / `ProcessPhaseResponse` e Máquina de Estados Guiada):** Habilita simultaneamente o modo autônomo (com API Key), o modo guiado via CLI (`mede-cli submit`) e o servidor MCP `stdin/stdout` (`mede-cli mcp`).

---

## Riscos do Planejamento

1. **Paridade de indexação base-1 no motor de diffs e transformação de coordenadas `BEGIN-END`:**
   - *Mitigação:* Portar integralmente os casos de teste existentes em `diff.test.ts`, `diff-coordinate-transformer.test.ts` e `deterministic-chunk-builder.test.ts` nas tarefas `0006` e `0008` antes de integrar no `CycleService`.
2. **Poluição acidental do `stdout` durante a execução do servidor MCP `stdio`:**
   - *Mitigação:* Desde a tarefa `0001`, o logger do sistema é estritamente vinculado a `os.Stderr`, e a tarefa `0018` valida via testes automatizados que `os.Stdout` no modo `mede-cli mcp` contém exclusivamente mensagens JSON-RPC 2.0 válidas.
3. **Bloqueio de arquivo SQLite (`SQLITE_BUSY`) no Windows quando MCP e CLI rodam juntos:**
   - *Mitigação:* Configurar `PRAGMA journal_mode = WAL;` e `PRAGMA busy_timeout = 5000;` na fábrica de conexões (tarefa `0004`) e abrir/fechar conexões por operação de tool MCP em vez de manter transações abertas enquanto aguarda a LLM pensar.

---

## Cobertura do Escopo

- **Requisitos Funcionais (`RF-001` a `RF-046`):** 100% cobertos pelas tarefas `0001` a `0025`.
- **Requisitos Não Funcionais (`RNF-001` a `RNF-032`):** 100% cobertos, incluindo tempo de inicialização instantâneo com binário nativo Go (`RNF-001`), transacionalidade SQLite (`RNF-009`), reconstrução sem `.mede/` (`RNF-011`), contenção de path traversal (`RNF-015`/`RNF-016`), proteção de credenciais (`RNF-013`), portabilidade Windows/Linux/macOS (`RNF-021`) e operação 100% offline/sem chamadas externas no modo guiado (`RNF-014`/`RNF-023`).
- **Novas Capacidades da v2.0 (`DEC-001` a `DEC-006` do `memory-stage-004.md`):**
  - Reescrita em Go em 5 camadas e remoção do legado v1.x: cobertas nos Épicos 1, 2, 3 e 6.
  - Servidor MCP `stdin/stdout` (`mede-cli mcp`) com 18 tools, resources e prompts: coberto no Épico 4 (`0018`, `0019`, `0020`).
  - Inversão de controle sem API Key, isolamento de contexto por fase e loop automático em `approve -a`: cobertos no Épico 4 (`0016`, `0017`, `0019`).
  - Operação híbrida mantendo suporte opcional a API Key / OAuth / ADC / Ollama + TUI/REPL Charmbracelet: coberta no Épico 5 (`0021` a `0024`).
- **Lacunas identificadas:** Nenhuma lacuna de escopo identificada.

## Manutenção do site

- **Concluído** — Melhorar o contraste dos botões e oferecer tema automático, claro e escuro com preferência persistida.
- **Concluído** — Renderizar o primeiro capítulo diretamente na entrada da Metodologia em português e inglês, eliminando a espera do redirecionamento.

- **Concluído** — Restaurar as cores originais do rosto da 11Tech no rodapé.
