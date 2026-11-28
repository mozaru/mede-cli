# Memory Stage 009 — Sprint 6: `update`, Limpeza v1, Empacotamento, Website `mede.11tech.com.br` e CI/CD

**Data:** 2026-11-28  
**Ciclo:** 009  
**Status:** Concluído

---

## 1. Contexto do Ciclo

Execução da Sprint 6 / Épico 6 (`DEI-20261128-001-OP-BLI-0025` a `DEI-20261128-001-NF-BLI-0030`), encerrando definitivamente o código legado v1.x em TypeScript/Node.js, configurando distribuição multiplataforma (GoReleaser + Makefile + wrapper npm), publicando o hotsite oficial `mede.11tech.com.br` (Astro + `cmd/mede-web` em Docker/Traefik/GHCR) e atualizando os workflows de CI/CD e documentação técnica.

---

## 2. Objetivos

1. Implementar `mede-cli update` (`DEI-20261128-001-OP-BLI-0025`).
2. Remover o código legado v1.x em TypeScript/Node.js (`src/`, `tsconfig.json`, `tsdown.config.ts`, `vitest*.ts`, `eslint.config.js`, `.prettierrc*`, `node_modules/`, `dist/`) (`DEI-20261128-001-AR-BLI-0026`).
3. Configurar empacotamento multiplataforma (`.goreleaser.yaml`, `Makefile`, `package.json` v2.0.0 + `bin/mede-cli.js`) (`DEI-20261128-001-OP-BLI-0027`).
4. Construir o website `mede.11tech.com.br` (`website/` + `cmd/mede-web` + `Dockerfile` + `docker-compose.yaml`) com página inicial, manual de utilização, artigos, downloads gratuitos sem login (com captura opcional de nome/e-mail estilo MySQL) e área de doação.
5. Atualizar `.github/workflows/{ci,release,deploy}.yml` (`DEI-20261128-001-OP-BLI-0028`), `readme.md`, `CHANGELOG.md` (`DEI-20261128-001-OP-BLI-0029`) e executar validação final (`DEI-20261128-001-NF-BLI-0030`).

---

## 3. Tarefas Trabalhadas

| ID MEDE | Título | Status |
|---|---|---|
| `DEI-20261128-001-OP-BLI-0025` | Comando `mede-cli update` | Concluído |
| `DEI-20261128-001-AR-BLI-0026` | Remoção do código legado TypeScript/Node.js v1.x | Concluído |
| `DEI-20261128-001-OP-BLI-0027` | Empacotamento multiplataforma (GoReleaser + Makefile + wrapper npm) | Concluído |
| `DEI-20261128-001-OP-BLI-0028` | Workflows CI/CD GitHub Actions e Dockerfile/Compose para `mede.11tech.com.br` | Concluído |
| `DEI-20261128-001-OP-BLI-0029` | Atualização de `readme.md`, `CHANGELOG.md` e website `mede.11tech.com.br` | Concluído |
| `DEI-20261128-001-NF-BLI-0030` | Validação final (`gofmt`, `go vet`, `go test -coverprofile`, cross-build e Astro build) | Concluído |

---

## 4. Decisões

- **Hotsite `mede.11tech.com.br` em imagem Docker multi-stage (`Dockerfile` + `docker-compose.yaml`):** Stage 1 compila o site Astro (`website/dist`, 63 páginas), Stage 2 compila a matriz de binários `mede-cli` v2.0.0 + `SHA256SUMS` + servidor `mede-web` em Go, e Stage 3 (`alpine:3.21` não-root) serve tudo na porta `8080` atrás do Traefik (`proxy`), com endpoint opcional `POST /api/download-leads` persistindo em volume `/app/data` sem exigir login para download.

---

## 5. Alterações Realizadas

- Criados `internal/interface/cli/{update_cmd,update_cmd_test}.go` e `cmd/mede-web/main.go`.
- Criados `.goreleaser.yaml`, `Makefile`, `Dockerfile`, `.dockerignore`, `docker-compose.yaml`, `bin/mede-cli.js` e atualizado `package.json`.
- Criado o portal em `website/` (páginas `index`, `manual`, `download`, `metodologia/artigos` em PT-BR e EN).
- Atualizados `.github/workflows/{ci,release,deploy}.yml`, `readme.md` e `CHANGELOG.md`.
- Removido código legado v1.x (`src/`, configs TS/ESLint/Vitest/Prettier).

---

## 6. Testes, Lint, Build e Cobertura

- `gofmt -s -w cmd internal locales` e `go vet ./...` — sem erros.
- `CGO_ENABLED=0 go test -coverprofile=coverage.out ./...` — todos os 8 pacotes com testes passaram (cobertura global: 41,5% de statements).
- Cross-build Go (`windows/amd64`, `linux/amd64`, `darwin/arm64` + `mede-web`) — compilados sem erros (`mede-cli version 2.0.0`).
- `website/` (`npm install && npm run build`) — 63 páginas estáticas geradas com sucesso em `website/dist/`.

---

## 7. Pendências

- Configurar secrets/vars no repositório GitHub (via `vps-criar_github_secrets.bat`) e executar `vps-create-proj.bat` se ainda não tiver sido provisionado na VPS para o primeiro deploy de `mede.11tech.com.br`.

---

## 8. Insumos para MEDE

- Todas as 30 tarefas de `tarefas.md` (Épicos 1 a 6, Sprints 1 a 6) implementadas e validadas nos Ciclos 004 a 009.
