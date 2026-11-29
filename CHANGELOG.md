# Changelog

Todas as mudanças notáveis deste projeto são documentadas neste arquivo.

O formato segue [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/),
e o projeto adota [Versionamento Semântico](https://semver.org/lang/pt-BR/).

## [Não lançado]

## [2.1.0] - 2026-11-29

### Adicionado
- **Suporte completo a itens `Cancelado` e `Em andamento` no LEG:** Adicionados os blocos determinísticos `TABELA_EM_ANDAMENTO`, `TABELA_CANCELADOS`, `TOTAL_EM_ANDAMENTO` e `TOTAL_CANCELADOS` em `PromptPlaceholderBuilder` e nos templates de Delivery Log (`pt-BR` e `en-US`), além da coluna `Status` em `TABELA_ENTREGUES`.
- **Validação de indicador de cancelados:** `ConsistencyCheckerService.checkIndicators` agora valida também `Itens cancelados` quando presente em `situacao-atual.md`.
- **Endpoint `/api/releases/latest` no `mede-web`:** O servidor do hotsite `https://mede.11tech.com.br/` passa a expor metadados da release mais recente a partir de `downloads/SHA256SUMS`.

### Corrigido
- **Comandos `check` e `update` com erro HTTP 404:** `update_cmd.go` agora consulta `https://mede.11tech.com.br/api/releases/latest` e faz fallback automático para `https://mede.11tech.com.br/downloads/SHA256SUMS` (com suporte a download e verificação SHA-256 dos binários diretos) e GitHub Releases.
- **Cabeçalho de ciclo do LEG um número à frente:** Persistência de `cycleNumber` na entidade `Cycle` (migração SQLite v3 + fallback em `PhaseConversationService.resolveCycleNumber`), impedindo incremento do número do ciclo após a geração da ATA na fase 2.
- **Nomenclatura de artefatos históricos:** `CycleService.Begin` e `BacklogSyncService.ApplyExtraction` padronizados para o formato `prefixo-AAAAMMDD-NNN` sem hífens na data, conforme especificação MEDE.
- **Replay e validação de itens antigos (`validate` / `mede_validate`):**
  - `BacklogReplayService.Replay` agora ordena arquivos históricos (`esm` e `leg`) por número de ciclo e data normalizada (suportando `AAAAMMDD`, `AAAA-MM-DD` e sufixos `-slug`).
  - Tabelas legadas de `## Entregas` em `leg-*.md` sem coluna `Status` (identificadas por `Ciclo de Entrega` / `Delivery Cycle`) inferem status `Concluído` durante o replay.
  - Alinhamento de `countPending` e `BuildCurrentStateIndicators` para contabilizar `Aguardando formalização` junto aos itens pendentes.

## [2.0.0] - 2026-11-28

### Alterado (Breaking Change — Migração para Go)
- Reescrita completa do MEDE-CLI em **Go** (binário único estático com `CGO_ENABLED=0`), encerrando o ciclo de vida da base TypeScript/Node.js v1.x e eliminando a dependência de Node.js e compilação nativa C++ (`better-sqlite3`).
- Persistência SQLite Pure-Go (`modernc.org/sqlite`) com `PRAGMA journal_mode=WAL` e `PRAGMA busy_timeout=5000` para concorrência segura entre o servidor MCP e a CLI.
- Prompts e traduções (`locales/`) embutidos no próprio binário via `//go:embed`.
- TUI nativa em terminal usando Charmbracelet (`bubbletea` + `lipgloss`) e CLI via `spf13/cobra`.

### Adicionado
- **Servidor MCP `stdin/stdout` (`mede-cli mcp`):** Expõe 20 tools, 3 resources e 2 prompts da metodologia MEDE via JSON-RPC 2.0 sobre `stdio`.
- **Inversão de Controle (Modo Guiado sem API Key):** Quando operado via MCP ou CLI sem credenciais externas (`--guided` ou ausência de API Key), o `mede-cli` monta o contexto causal mínimo da fase, devolve os prompts e diretivas de isolamento de contexto para a LLM hospedeira e realiza toda a validação, cálculo de diffs, reconstrução de blocos `BEGIN-END` e manutenção de arquivos. Suporta loop automático em `approve -a` e `mede_submit_proposal(autoApprove=true)`.
- **Comando `mede-cli submit`:** Recebe a proposta gerada pela LLM hospedeira via `-f`, `--stdin` ou `-c`.
- **Comando `mede-cli mcp install`:** Registra automaticamente o servidor MCP e skills nos agentes instalados na máquina (Claude, Cursor, Antigravity, VS Code).
- **Prioridade de ambiente `.env.mede`:** Carrega `.env.mede` prioritariamente sobre `.env`, além de suportar `--env-file` na CLI e `envFile` no `mede.config.json`.
- **Hotsite Oficial (`mede.11tech.com.br`):** Portal Astro + servidor Go (`cmd/mede-web`) em container Docker com página inicial, manual de utilização, artigos científicos, downloads gratuitos sem login (com captura opcional de nome/e-mail estilo MySQL) e área de doação.

## [1.2.1] - 2026-06-14

### Corrigido
- Correção de 4 vulnerabilidades de segurança (1 moderada, 3 altas) através da atualização de dependências (`tsx`, `esbuild`, `brace-expansion` e `flatted`).
- Remoção de dependência circular acidental de `mede-cli` em seu próprio `package.json`.

## [1.2.0] - 2026-06-14

### Adicionado
- Novo comando `update` (`mede-cli update`) para verificar e realizar a auto-atualização do pacote global via npm registry, mostrando a versão de origem e a versão de destino.

## [1.1.1] - 2026-06-14

### Corrigido
- Correção de vaziamento de endpoint: Impede que o endpoint padrão da OpenAI vaze para outros provedores de LLM como Gemini, Anthropic e Ollama em perfis secundários.
- Correção de sintaxe no template padrão de configuração (`mede.config.json`).

### Adicionado
- Dashboard completo de LLM: O comando `llm` agora exibe o status de todos os provedores suportados, indicando se estão configurados e se as respectivas chaves de API estão presentes, além de listar todos os perfis e rotas de LLM ativas.
- Aumento do limite padrão de retentativas da LLM para 5 (totalizando 6 tentativas) para dar maior estabilidade a modelos menores.

## [1.1.0] - 2026-06-12

### Adicionado
- Autenticação avançada para LLMs (`llm.auth`):
  - Suporte a OAuth interativo para Azure, Google/Vertex (Device Code Flow) e OpenRouter (PKCE Flow com callback local).
  - Suporte a Application Default Credentials (ADC) para autenticação automática sem chaves salvas.
  - Novos comandos `mede-cli llm login` e `mede-cli llm logout` com armazenamento seguro das chaves no cofre local (`~/.mede/keys.json`).
- Suporte a Slugs de descrição curta (`shortDescriptionSlug`):
  - Configuração opcional no `mede.config.json` para adicionar sufixos de identificação (slugs) nos nomes de artefatos históricos (ex: `ata-AAAAMMDD-NNN-sprint-001.md`).
- Validação expandida:
  - O comando `validate` agora valida as estatísticas dos ciclos, conferindo se os totais e cálculos batem com o backlog físico do projeto.
- Internacionalização de constantes e strings:
  - Centralização e padronização de textos e constantes operacionais utilizando o motor de `I18n` para suporte robusto a múltiplos idiomas configurados no projeto.

### Alterado
- Refatoração Arquitetural e Nomenclatura da CLI:
  - Reorganização final de toda a base de código na estrutura de 5 camadas recomendada (`cli`, `application`, `domain`, `infrastructure`, `shared`).
  - Renomeação de todos os arquivos de controle sob `src/cli/commands/` de `*-handler.ts` para `*-command.ts`.
  - Renomeação das classes CLI de `*Handler` para `*Command` (ex: `CycleHandler` -> `CycleCommand`).
  - Atualização completa de todas as importações, injeção de dependências (`container.ts`), runners e testes unitários/E2E para usar a nova nomenclatura.

## [1.0.0] - 2026-06-05

### Adicionado
- Console interativo (REPL): executar `mede-cli` sem argumentos abre uma sessão
  interativa que reaproveita os mesmos comandos (`buildProgram` compartilhado
  entre a CLI one-shot e o console). Built-ins `help`/`exit`; erros e `--help`
  não encerram a sessão. Comandos explícitos seguem one-shot.
- Flag global `--json`: emite a saída dos comandos e os erros em JSON
  (`{ "ok": true, "output": ... }` / `{ "ok": false, "error": ... }`) para
  consumo por scripts. Apresentador centralizado em `src/cli/output.ts`.
- Tratamento de erro global na CLI: falhas viram mensagem amigável e código de
  saída diferente de zero (variável `MEDE_DEBUG` mostra o stack completo).
- Transações atômicas nas operações multi-passo do ciclo (`begin`,
  `beginInitialization`, `createBackupDocs`, `clearCycle`).
- Validação de configuração com Zod (`mede.config.json`) e da resposta de diff
  da LLM, com mensagens de erro por campo.
- Versionamento de schema do SQLite via `PRAGMA user_version` com migrations
  incrementais idempotentes.
- Retry com backoff exponencial para erros transitórios da LLM e logger com
  níveis controlado por `MEDE_DEBUG`/`MEDE_LOG_LEVEL`.
- Composition root central (`src/cli/container.ts`) eliminando a injeção de
  dependências duplicada nos handlers.
- Ferramental de qualidade: ESLint (flat config), Prettier e CI no GitHub
  Actions (typecheck, lint, testes e build).
- Cobertura de testes ampliada para repositórios, transações, parsers, schemas
  e fluxo de ciclo com um provedor de LLM falso.
- Documentação de distribuição: seção de instalação no `readme.md` (requisitos,
  instalação global, `npx`, build a partir do código-fonte) e guia de publicação
  para mantenedores em `DISTRIBUICAO.md` (empacotamento, fluxo de release,
  versionamento e checklist).

### Segurança
- Utilitário de contenção de caminho (`src/shared/path-safety.ts`):
  `isPathWithin`/`assertPathWithin` e rejeição de NUL bytes. O
  `FileSystemRepository` passa a recusar NUL bytes em todas as operações de
  escrita e, quando raízes permitidas são configuradas, bloqueia escritas que
  escapem da árvore do projeto (travessia `../`). Padrão sem raízes preserva o
  comportamento atual.
- `SECURITY.md` com política de divulgação responsável.

### Alterado
- Prompts da metodologia externalizados como assets versionados em `prompts/`
  (`fragments/diff-rules.md`, `templates/*.md`, `system/*.md` com placeholders
  `{{DIFF_RULES}}`/`{{TEMPLATE}}`, `user/*.md`), carregados em runtime por
  `llm-prompts-provider.ts` (antes um único arquivo de ~3.250 linhas com os
  textos embutidos em código). A API pública (24 constantes exportadas) não
  mudou; `prompts/` é publicado no pacote npm.

### Qualidade
- Todo o código-fonte passa em `prettier --check` e `eslint` sem erros nem
  warnings. `.prettierignore` alinhado ao escopo do ESLint (ignora `src-prisma`
  e `src-old`); warnings residuais (`any`, variáveis/imports não usados, blocos
  e funções vazias) eliminados sem alterar comportamento.
- Medição de cobertura (`@vitest/coverage-v8`) com `all: true` e limites mínimos
  que falham o CI em caso de regressão (`npm run test:coverage`); o CI passa a
  rodar a suíte com cobertura.
- Testes do núcleo `CycleService` (snapshot/`begin`, `rollback`, `commit`) —
  a garantia central da metodologia — e do `FileSystemRepository`/`path-safety`.
- Teste end-to-end pela camada de comando da CLI (`CycleHandler`/`ChangesHandler`
  → container → serviços → SQLite + filesystem, só o provedor de LLM é falso):
  `cycle`, `apply`→`approve`, `reject -a`→`commit` e `rollback`. Cobertura geral
  subiu de ~29% para ~53% das linhas; 174 testes no total.
- Governança OSS: `CONTRIBUTING.md`, templates de issue e de pull request.
- Padronização de idioma (pt-BR): descrições e textos de ajuda de todos os
  comandos da CLI e mensagens de erro voltadas ao usuário nos serviços, antes
  misturados com inglês e com typos.

### Corrigido
- Métodos de escrita dos repositórios agora reportam corretamente se uma linha
  foi alterada (`result.changes > 0`) em vez de retornar `true` fixo.
- `ChangeChunkRepository.getCurrent` consultava o status com casing errado
  (`awaitingApproval`) e nunca encontrava o chunk pendente.
- Campo `files` do `package.json` referenciava `README.md`, mas o arquivo é
  `readme.md`; em filesystems case-sensitive (Linux/CI) o README era omitido do
  pacote publicado.

### Unificado
- A versão exibida pela CLI passa a ser lida do `package.json` (fonte única).

## [0.1.0] - 2025

- Versão inicial: estrutura do ciclo metodológico, providers de LLM
  (OpenAI/Anthropic/Ollama/Gemini/Azure), persistência SQLite e comandos da CLI.
