# Rastreamento Operacional — MEDE-CLI

Este arquivo registra a trilha cronológica verificável de ciclos, decisões, arquivos afetados, comandos executados e evolução do projeto **MEDE-CLI**, conforme exigido pela Seção 14 do `harness.md`.

---

## Ciclo 001 — Kick-off, Baseline Conceitual e Fundação Arquitetural (v0.1.0)

```text
Data/hora: 2026-03-15 a 2026-04-17 (Reconstruído a partir de docs/ e git log)
Solicitação: Concepção do produto MEDE-CLI, criação da baseline documental MEDE e implementação da fundação arquitetural v0.1.0 em TypeScript/Node.js.
Decisões:
- Criação do MEDE-CLI como motor operacional da metodologia MEDE sob licença Apache 2.0 (ADR-2026-03-15-01).
- Evolução documental supervisionada baseada em ciclos causais (mede-cli cycle) e change-sets pendentes com aprovação humana obrigatória.
- Persistência operacional efêmera em .mede/mede.db (SQLite) com reconstrução de estado a partir dos documentos Markdown (situacao-atual.md).
- Arquitetura interna modular desacoplada entre CLI, Cycle Engine, Change-Set Engine, Filesystem Engine, LLM Integration e Reconstruction Engine (ADR-2026-03-15-02).
Arquivos afetados:
- docs/entendimento-inicial.md
- docs/visao-e-escopo.md
- docs/requisitos-funcionais.md
- docs/requisitos-nao-funcionais.md
- docs/modelo-de-dados.md
- docs/situacao-atual.md
- docs/atas-de-reuniao/ata-2026-03-10-entendimento-inicial.md
- docs/atas-de-reuniao/ata-2026-03-15-kick-off.md
- docs/decisoes-arquiteturais/adr-2026-03-15-01-decisoes-iniciais.md
- docs/decisoes-arquiteturais/adr-2026-03-15-02-arquitetura-interna.md
- memory-stage-001.md
Comandos executados:
- npm install && npm run build (commits 444cbbc..ff75dfc)
Resultado: Baseline documental completa e protótipo funcional v0.1.0 entregues.
Pendências: Externalização de prompts, console interativo (REPL), segurança de paths e ampliação da suíte de testes para a v1.0.0.
```

---

## Ciclo 002 — Consolidação da v1.0.0: REPL, Segurança, Prompts Externalizados e Qualidade

```text
Data/hora: 2026-06-02 a 2026-06-05 (Reconstruído a partir de CHANGELOG.md e git log)
Solicitação: Estabilização arquitetural, externalização de prompts multilíngues, adição de REPL e saída --json, proteção contra path traversal e lançamento da v1.0.0.
Decisões:
- Externalização dos 24 prompts e templates metodológicos para locales/pt-BR/prompts/ e locales/en-US/prompts/.
- Implementação de transações atômicas reentrantes no SQLite e versionamento de schema via PRAGMA user_version.
- Implementação de path-safety.ts bloqueando NUL bytes e travessia de diretórios (../).
- Adição de console interativo (REPL), flag global --json e composition root central (src/cli/container.ts).
Arquivos afetados:
- locales/pt-BR/prompts/**, locales/en-US/prompts/**
- src/cli/repl.ts, src/cli/output.ts, src/cli/container.ts, src/cli/error-handler.ts
- src/shared/path-safety.ts, src/shared/retry.ts, src/shared/i18n.ts
- DISTRIBUICAO.md, CONTRIBUTING.md, SECURITY.md, CHANGELOG.md
- docs/atas-de-reuniao/ata-2026-06-04.md, docs/decisoes-arquiteturais/adr-2026-06-04.md, docs/especificacao-manutencao-sistema/esm-2026-06-04.md, docs/log-entregas/leg-2026-06-04.md
- memory-stage-002.md
Comandos executados:
- npm run typecheck && npm run lint && npm run test:coverage && npm run build (commits 79cba70..ef3880c)
Resultado: Release v1.0.0 publicada com 174 testes automatizados passando e pipeline de CI no GitHub Actions.
Pendências: Separar tabelas estruturadas de backlog do conteúdo narrativo enviado à LLM e criar verificador de consistência causal.
```

---

## Ciclo 003 — Evolução Estrutural, Pipeline BEGIN-END, TUI e Releases v1.1.0 a v1.2.1

```text
Data/hora: 2026-06-10 a 2026-06-14 (Reconstruído a partir de CHANGELOG.md e git log)
Solicitação: Evolução estrutural com marcadores BEGIN-END para tabelas determinísticas, fase EXTRACT_BACKLOG, comando mede-cli validate, autenticação OAuth/ADC, TUI e comando update.
Decisões:
- Adoção do pipeline híbrido: compressão de blocos <!-- BEGIN-* --> / <!-- END-* --> antes do envio à LLM (PlaceholderBlockExtractor), transformação de coordenadas de diff (DiffCoordinateTransformer) e geração determinística de tabelas a partir do SQLite (DeterministicChunkBuilder).
- Inclusão da fase EXTRACT_BACKLOG como primeira fase do ciclo (12 fases internas no CycleService) para sincronizar o backlog no SQLite antes das fases documentais.
- Criação do comando mede-cli validate (--strict) com BacklogReplayService e ConsistencyCheckerService.
- Consolidação da arquitetura em 5 camadas (domain, application, infrastructure, cli, shared), TUI em React/Ink, OAuth (Device Code / PKCE) + ADC e comando mede-cli update.
Arquivos afetados:
- src/shared/placeholder-block-extractor.ts, src/shared/diff-coordinate-transformer.ts, src/shared/deterministic-chunk-builder.ts, src/shared/prompt-place-holder-builder.ts
- src/application/services/backlog-sync-service.ts, src/application/services/backlog-replay-service.ts, src/application/services/consistency-checker-service.ts
- src/cli/commands/validate-command.ts, src/cli/commands/update-command.ts, src/cli/tui.tsx
- arquitetura.md, specs.md, CHANGELOG.md
- memory-stage-003.md
Comandos executados:
- npm run typecheck && npm run lint && npm test && npm run build (commits 1f18cea..4f7319a)
Resultado: Releases v1.1.0, v1.1.1, v1.2.0 e v1.2.1 concluídas e validadas.
Pendências: Migração para binário nativo em Go e adição de servidor MCP stdio / modo guiado sem necessidade de API Key (Ciclo 004 / v2.0).
```

---

## Ciclo 004 — Concepção, Arquitetura e Planejamento do MEDE-CLI v2.0 (Go + MCP `stdio` + Modo Guiado)

```text
Data/hora: 2026-11-28T17:22:00-03:00
Solicitação: Reconstruir rastreamento.md e memory-stage-001..003.md a partir de docs/ e histórico do projeto; abrir novo ciclo (memory-stage-004.md) com a definição completa e decisões arquiteturais do MEDE-CLI v2.0 em Go com suporte a MCP stdin/stdout e operação guiada sem API Key; e gerar tarefas.md com IDs MEDE formais para toda a migração/construção da v2.0.
Decisões:
- DEC-001: Encerramento definitivo da base v1.x (Node.js/TypeScript) no mesmo repositório e reescrita completa da v2.0 em Go (última versão estável), mantendo a arquitetura em 5 camadas (domain, application, infrastructure, interface [cli, mcp, tui/repl], shared).
- DEC-002: Operação híbrida de LLM — (a) modo autônomo com API Key/OAuth/ADC/Ollama mantendo o comportamento atual; e (b) modo guiado sem API Key (Inversão de Controle via MCP stdio `mede-cli mcp` e via CLI `mede-cli cycle` + `mede-cli submit`), no qual o mede-cli monta o contexto mínimo por fase (PhaseDependencyPolicy + compressão BEGIN-END), devolve os prompts e a ordem de execução para a LLM hospedeira, orienta isolamento de contexto por fase e assume 100% da validação, cálculo de diffs, criação e manutenção dos arquivos.
- DEC-003: Suporte a loop automático (`approve -a`) no modo guiado sem API Key, onde cada submissão válida da fase N já aprova, aplica e retorna o prompt da fase N+1 até a fase 12 (`UPDATE_CURRENT_STATE`).
- DEC-004: Adoção de `modernc.org/sqlite` (Go puro, zero CGO) com `PRAGMA journal_mode=WAL` e `busy_timeout=5000` para concorrência segura entre o processo MCP stdio e comandos CLI no terminal, além de `spf13/cobra` (CLI), `charmbracelet/bubbletea` + `lipgloss` (TUI/REPL) e `//go:embed` para embutir `locales/`.
Arquivos afetados:
- memory-stage-001.md (criado — reconstrução histórica)
- memory-stage-002.md (criado — reconstrução histórica)
- memory-stage-003.md (criado — reconstrução histórica)
- memory-stage-004.md (criado — ciclo ativo da v2.0)
- rastreamento.md (criado)
- tarefas.md (criado — plano completo de execução da v2.0 com IDs MEDE)
Comandos executados:
- CGO_ENABLED=0 go mod tidy; go vet ./...; go test ./...; go build -o bin/mede-cli.exe ./cmd/mede-cli; ./bin/mede-cli.exe --version
Resultado: Ciclo 004 (Sprint 1 / Épico 1 — DEI-20261128-001-AR-BLI-0001 a 0005) concluído e validado com sucesso.
Pendências: Iniciar Ciclo 005 (Sprint 2 / Épico 2 — Motor de Diff, Pipeline BEGIN-END, Reconstrução e CLI Base).
```

---

## Ciclo 005 — Sprint 2: Motor de Diff, Pipeline `BEGIN-END`, Reconstrução e CLI Base

```text
Data/hora: 2026-11-28T17:53:00-03:00
Solicitação: Executar Sprint 2 / Épico 2 (DEI-20261128-001-RF-BLI-0006 a DEI-20261128-001-UX-BLI-0010).
Decisões:
- Motor de diff por linhas baseado em LCS implementado em Go puro em internal/shared/diff.go.
- Container DI centralizado em internal/interface/cli/container.go com abertura/fechamento curto de conexão WAL por comando.
Arquivos afetados:
- internal/shared/{diff,parsers,prompt_placeholder_builder,placeholder_pipeline,shared_sprint2_test}.go
- internal/application/services/{project_reconstruction_service,config_service,status_service,files_service,sprint2_test}.go
- internal/interface/cli/{container,base_commands,root,sprint2_cli_test}.go
- memory-stage-005.md
Comandos executados:
- CGO_ENABLED=0 go vet ./...; go test ./...; go build -o bin/mede-cli.exe ./cmd/mede-cli
Resultado: Sprint 2 concluída com todos os testes passando e primeira fatia vertical CLI operacional.
Pendências: Iniciar Ciclo 006 (Sprint 3 / Épico 3 — Validação Causal, Change-Sets e CycleService).
```

---

## Ciclo 006 — Sprint 3: Validação Causal, Change-Sets e CycleService

```text
Data/hora: 2026-11-28T17:56:00-03:00
Solicitação: Executar Sprint 3 / Épico 3 (DEI-20261128-001-RN-BLI-0011 a DEI-20261128-001-UX-BLI-0015).
Decisões:
- Separação entre PreparePhasePrompt e ProcessPhaseResponse para unificar execução autônoma e guiada.
Arquivos afetados:
- internal/application/services/{backlog_services,changes_service,phase_conversation_service,cycle_service,sprint3_test}.go
- internal/interface/cli/{cycle_commands,container,root}.go
- memory-stage-006.md
Comandos executados:
- CGO_ENABLED=0 go vet ./...; go test ./...; go build -o bin/mede-cli.exe ./cmd/mede-cli
Resultado: Sprint 3 concluída com todos os testes passando (incluindo rejeição de ATA e validate --strict).
Pendências: Iniciar Ciclo 007 (Sprint 4 / Épico 4 — Modo Guiado, Submit e Servidor MCP stdio).
```

---

## Ciclo 007 — Sprint 4: Modo Guiado, `mede-cli submit` e Servidor MCP `stdin/stdout`

```text
Data/hora: 2026-11-28T17:58:00-03:00
Solicitação: Executar Sprint 4 / Épico 4 (DEI-20261128-001-AR-BLI-0016 a DEI-20261128-001-NF-BLI-0020).
Decisões:
- Servidor MCP JSON-RPC 2.0 stdio implementado em Go puro (internal/interface/mcp) expondo 20 tools, 3 resources e 2 prompts.
- Comando mede-cli submit e loop automático via mede_submit_proposal(autoApprove=true) validados em E2E de 12 fases sem API Key.
Arquivos afetados:
- internal/interface/mcp/{protocol,server,tools,mcp_e2e_test}.go
- internal/interface/cli/{submit_cmd,mcp_cmd,root}.go
- cmd/mede-cli/main.go
- memory-stage-007.md
Comandos executados:
- CGO_ENABLED=0 go vet ./...; go test ./...; go build -o bin/mede-cli.exe ./cmd/mede-cli
Resultado: Sprint 4 concluída com E2E MCP de 12 fases e concorrência WAL aprovados.
Pendências: Iniciar Ciclo 008 (Sprint 5 / Épico 5 — Provedores HTTP LLM, OAuth/Vault e TUI Bubble Tea).
```

---

## Ciclo 008 — Sprint 5: Provedores HTTP LLM, OAuth/Vault, REPL, TUI Bubble Tea, `.env.mede` e `mcp install`

```text
Data/hora: 2026-11-28T18:01:00-03:00
Solicitação: Executar Sprint 5 / Épico 5 (DEI-20261128-001-RF-BLI-0021 a DEI-20261128-001-UX-BLI-0024), suporte prioritário a .env.mede / --env-file / envFile e comando mede-cli mcp install.
Decisões:
- Implementados provedores HTTP (OpenAI/OpenRouter, Anthropic, Gemini, Ollama, Azure), SecretVault AES-256-GCM, REPL e TUI com Charmbracelet Bubble Tea + Lipgloss.
- Carregamento de ambiente priorizando .env.mede > .env (com suporte a --env-file e envFile no mede.config.json).
- Comando mede-cli mcp install para registrar MCP e skills em Claude, Cursor, Antigravity e VS Code.
Arquivos afetados:
- internal/shared/{retry_and_crypto,env,env_test}.go
- internal/infrastructure/llm/{providers,providers_test}.go
- internal/application/services/llm_and_tui_services.go
- internal/interface/cli/{llm_cmd,repl,repl_test,mcp_install,mcp_install_test,container,mcp_cmd,root}.go
- internal/interface/tui/{model,model_test}.go
- memory-stage-008.md
Comandos executados:
- CGO_ENABLED=0 go vet ./...; go test ./...; go build -o bin/mede-cli.exe ./cmd/mede-cli
Resultado: Sprint 5 concluída com 100% dos testes passando em todos os pacotes.
Pendências: Iniciar Ciclo 009 (Sprint 6 / Épico 6 — mede-cli update, remoção do legado v1, empacotamento, Website mede.11tech.com.br, Docker e CI/CD).
```

---

## Ciclo 009 — Sprint 6: `update`, Limpeza v1, Empacotamento, Website `mede.11tech.com.br` e CI/CD

```text
Data/hora: 2026-11-28T18:06:00-03:00
Solicitação: Executar Sprint 6 / Épico 6 (DEI-20261128-001-OP-BLI-0025 a 0030), construir o website mede.11tech.com.br (página inicial, manual, artigos, download livre com form opcional estilo MySQL e área de doação) e configurar Docker/Traefik/GHCR CI/CD.
Decisões:
- Remoção completa da árvore legada TypeScript/Node.js v1.x.
- Portal mede.11tech.com.br empacotado em Dockerfile multi-stage (Astro + matriz Go + mede-web) com docker-compose.yaml para Traefik (rede proxy) e workflows ci.yml, release.yml e deploy.yml.
Arquivos afetados:
- internal/interface/cli/{update_cmd,update_cmd_test,root}.go
- cmd/mede-web/main.go
- .goreleaser.yaml, Makefile, package.json, bin/mede-cli.js
- Dockerfile, .dockerignore, docker-compose.yaml
- .github/workflows/{ci,release,deploy}.yml
- website/** (63 páginas estáticas geradas)
- readme.md, CHANGELOG.md, memory-stage-009.md
Comandos executados:
- gofmt -s -w cmd internal locales; go vet ./...; CGO_ENABLED=0 go test -coverprofile=coverage.out ./...; cross-build Go; npm run build (website)
Resultado: Todos os 6 ciclos (30 tarefas) da v2.0 implementados, testados e validados com sucesso.
Pendências: Provisionamento inicial na VPS via vps-create-proj.bat / vps-criar_github_secrets.bat (se ainda não executado).
```

---

## Ajustes no site — temas e abertura da Metodologia

```text
Data/hora: 2026-11-28, fuso America/Sao_Paulo
Solicitação: Corrigir contraste dos botões, adicionar temas e eliminar a tela de espera da Metodologia.
Decisões: Tema do sistema por padrão e preferência local. A entrada da Metodologia renderiza o primeiro capítulo usando o mesmo componente das páginas de capítulo.
Arquivos afetados: website/src, website/test/methodology.test.mjs, tarefas.md.
Comandos executados: npm --prefix website run build; node --test website/test/methodology.test.mjs; git diff --check; smoke em Chromium via Playwright sobre o build servido por Astro.
Resultado: 63 páginas geradas, 2 testes de regressão aprovados, troca e persistência do tema verificadas, contraste do botão medido em 6,78:1 e sete rotas verificadas a 320 px.
Pendências: Publicação em produção. Site sem scripts configurados de lint ou cobertura. Nenhum ciclo MEDE foi iniciado ou encerrado.
```

## Logo da 11Tech no rodapé — 2026-11-28

O rodapé passou a usar `11Tech_Rosto.svg` nas cores originais. O build gerou 63 páginas, e o HTML em português e inglês foi verificado para confirmar o SVG e a ausência do filtro de branqueamento. Os dois testes existentes passaram. Alteração local, sem ciclo MEDE.

---

## Correções de bugs do LEG, replay/validate e nomenclatura de artefatos — 2026-11-29

```text
Data/hora: 2026-11-29T09:20:00-03:00
Solicitação: Corrigir problemas relatados no mede-cli/MCP (LEG sem suporte a Cancelado e Em andamento, cabeçalho de ciclo do LEG um número à frente, nomenclatura tipo-AAAA-MM-DD-NNN.md vs AAAAMMDD-NNN, e mede_validate falhando em itens antigos).
Decisões:
- Persistido `cycleNumber` na entidade `Cycle` (migração SQLite v3 + fallback em `PhaseConversationService.resolveCycleNumber`) para evitar incremento após geração da ata no mesmo ciclo.
- Padronizados nomes de artefatos históricos gerados por `CycleService.Begin` e referências em `BacklogSyncService` para `AAAAMMDD-NNN`.
- Adicionados blocos determinísticos `TABELA_EM_ANDAMENTO`, `TABELA_CANCELADOS`, `TOTAL_EM_ANDAMENTO`, `TOTAL_CANCELADOS` e coluna `Status` em `TABELA_ENTREGUES` nos templates e `PromptPlaceholderBuilder`, alinhando `countPending` com `aguardando formalizacao`.
- Atualizado `BacklogReplayService.Replay` para ordenar arquivos históricos por número de ciclo/data normalizada (suportando `AAAAMMDD`, `AAAA-MM-DD` e `-slug`), inferir `Concluído` em tabelas legadas de `## Entregas` sem coluna `Status`, e validar `Itens cancelados` em `ConsistencyCheckerService`.
Arquivos afetados:
- internal/domain/entities/entities.go
- internal/infrastructure/db/{migrations.go,connection_factory.go,db_test.go}
- internal/infrastructure/repositories/cycle_repositories.go
- internal/application/services/{cycle_service.go,phase_conversation_service.go,backlog_services.go,services_coverage_test.go,sprint3_test.go}
- internal/shared/{prompt_placeholder_builder.go,shared_coverage_test.go}
- internal/interface/cli/cli_commands_test.go
- locales/{pt-BR,en-US}/prompts/templates/delivery-log.md
- locales/pt-BR/prompts/system/delivery-log.md
Comandos executados:
- gofmt -s -w cmd internal locales
- CGO_ENABLED=0 go vet ./...
- CGO_ENABLED=0 go test -count=1 ./...
- CGO_ENABLED=0 go build -o bin/mede-cli.exe ./cmd/mede-cli
Resultado: Todos os pacotes passaram sem falhas (`go test -count=1 ./...`) e o binário `bin/mede-cli.exe` foi compilado com sucesso.
Pendências: Nenhuma.
```

---

## Ciclo 010 — Release v2.1.0 (tentativa de execução do ciclo MEDE) — 2026-11-29

```text
Data/hora: 2026-11-29T09:22:00-03:00
Solicitação: Gerar nova minor version (2.1.0) com memory-stage-010.md, atualização de CHANGELOG.md e execução de ciclo MEDE.
Decisões:
- Versão incrementada para 2.1.0 em cmd/mede-cli/main.go e package.json.
- CHANGELOG.md atualizado com a seção [2.1.0] - 2026-11-29.
- Criado memory-stage-010.md com o detalhamento técnico e decisões do ciclo.
Arquivos afetados:
- cmd/mede-cli/main.go
- package.json
- CHANGELOG.md
- memory-stage-010.md
- bin/mede-cli.exe
Comandos executados:
- gofmt -s -w cmd internal locales
- CGO_ENABLED=0 go vet ./...
- CGO_ENABLED=0 go test -count=1 ./...
- CGO_ENABLED=0 go build -o bin/mede-cli.exe ./cmd/mede-cli
- mede-cli cycle -p "encerramos uma entrega; todos os elementos realizados nesta entrega estão no arquivo em anexo" -f memory-stage-010.md
- mede-cli status
- mede-cli rollback
Resultado: Build e testes 100% aprovados; execução automática do ciclo MEDE falhou com HTTP 401 (`invalid_api_key`) no provedor configurado; realizado `mede-cli rollback` para não deixar ciclo aberto inconsistente.
Pendências: Configurar API key válida no ambiente (ou executar o ciclo em modo guiado) e rodar `mede-cli cycle ...`, `mede-cli approve -a`, `mede-cli validate` e `mede-cli commit`.
```

---

## Correção de `check` e `update` contra `https://mede.11tech.com.br/` — 2026-11-29

```text
Data/hora: 2026-11-29T09:28:40-03:00
Solicitação: Corrigir erro HTTP 404 em `mede-cli check` e `mede-cli update` apontando para `https://mede.11tech.com.br/`.
Decisões:
- `update_cmd.go` atualizado para consultar `https://mede.11tech.com.br/api/releases/latest`, com fallback automático para `https://mede.11tech.com.br/downloads/SHA256SUMS` (e suporte a download/verificação SHA-256 de binários diretos `mede-cli-<ver>-<os>-<arch>[.exe]`) e GitHub Releases.
- `cmd/mede-web/main.go` atualizado para expor `GET /api/releases/latest` a partir de `downloads/SHA256SUMS`.
Arquivos afetados:
- internal/interface/cli/{update_cmd,update_cmd_test}.go
- cmd/mede-web/main.go
- CHANGELOG.md, memory-stage-010.md
Comandos executados:
- gofmt -s -w cmd internal locales
- CGO_ENABLED=0 go vet ./...
- CGO_ENABLED=0 go test -count=1 ./...
- CGO_ENABLED=0 go build -o bin/mede-cli.exe ./cmd/mede-cli
- .\bin\mede-cli.exe check
Resultado: Todos os testes passaram; `.\bin\mede-cli.exe check` consultou `https://mede.11tech.com.br/downloads/SHA256SUMS` com sucesso (HTTP 200).
Pendências: Publicar a imagem/release 2.1.0 no servidor para que `SHA256SUMS` passe a anunciar `2.1.0`.
```

---

## Desativação do GitHub Pages — 2026-11-29

```text
Data/hora: 2026-11-29T09:40:45-03:00
Solicitação: Impedir publicação do site no GitHub Pages e remover o build automático do Jekyll que falhava no push.
Decisões:
- Desativado o GitHub Pages no repositório `mozaru/mede-cli` via API (`DELETE /repos/mozaru/mede-cli/pages`).
- Removido `.github/workflows/deploy-pages.yml` (o site oficial permanece publicado apenas via `deploy.yml` em `https://mede.11tech.com.br/`).
Arquivos afetados:
- .github/workflows/deploy-pages.yml (removido)
- rastreamento.md
Comandos executados:
- gh api -X DELETE repos/mozaru/mede-cli/pages
- git rm .github/workflows/deploy-pages.yml
Resultado: GitHub Pages desativado e workflow removido.
Pendências: Nenhuma.
```

---

## Atualização da versão para `2.1.0` no website, Dockerfile e `deploy.yml` — 2026-11-29

```text
Data/hora: 2026-11-29T09:49:10-03:00
Solicitação: Atualizar a versão exibida e empacotada no site (`https://mede.11tech.com.br/`) de `2.0.0` para `2.1.0`.
Decisões:
- Atualizadas as páginas `website/src/pages/download.astro` e `website/src/pages/en/download.astro`, além de `Dockerfile` (`ARG VERSION=2.1.0`) e `.github/workflows/deploy.yml` (`VERSION=2.1.0`).
Arquivos afetados:
- website/src/pages/download.astro
- website/src/pages/en/download.astro
- Dockerfile
- .github/workflows/deploy.yml
- rastreamento.md
Comandos executados:
- npm --prefix website run build
- node --test website/test/methodology.test.mjs
- git add -A; git commit ...; git push
Resultado: 63 páginas geradas com sucesso e 2 testes aprovados; commit e push enviados para acionar o deploy da v2.1.0 na VPS.
Pendências: Acompanhar a conclusão do workflow `deploy.yml` no GitHub Actions.
```

---

## Academia & Manual Multi-Página do MEDE-CLI — 2026-11-29

```text
Data/hora: 2026-11-29T11:03:00-03:00
Solicitação: Transformar o manual de utilização em uma academia completa multi-página com guia passo a passo, casos de uso reais, exemplos de comandos, configuração MCP e referência completa.
Decisões:
- Criada a coleção Astro `manual` em `website/src/content/manual/{pt-BR,en}/` com 10 módulos progressivos por idioma e navegação anterior/próximo (`ManualSidebar.astro` + `ManualArticle.astro`).
- Atualizado `Header.astro` para exibir `MEDE-CLI v2.1`.
Arquivos afetados:
- website/src/content.config.ts
- website/src/components/{Header.astro,ManualSidebar.astro,ManualArticle.astro}
- website/src/pages/{manual.astro,manual/[...slug].astro,en/manual.astro,en/manual/[...slug].astro}
- website/src/content/manual/pt-BR/01-instalacao.md .. 10-referencia-comandos.md
- website/src/content/manual/en/01-instalacao.md .. 10-referencia-comandos.md
- rastreamento.md
Comandos executados:
- npm --prefix website run build
- node --test website/test/methodology.test.mjs
Resultado: 83 páginas estáticas geradas com sucesso (20 novas rotas do manual em PT-BR e EN) e 2/2 testes aprovados.
Pendências: Realizar commit e push quando desejar publicar no hotsite.
```
