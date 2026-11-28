# Memory Stage 002 — Consolidação da v1.0.0: REPL, Segurança, Prompts Externalizados e Qualidade

**Data de referência:** 2026-06-02 a 2026-06-05  
**Ciclo:** 002  
**Status:** Concluído (Reconstruído a partir de `CHANGELOG.md`, `docs/` e histórico Git)

---

## 1. Contexto do Ciclo

Ciclo dedicado à maturação técnica, segurança, testes de integração/E2E e empacotamento para o lançamento oficial da versão **v1.0.0** do MEDE-CLI, além da publicação do site institucional/metodológico estático em Astro e registros de evolução em `docs/` (ciclo de 2026-06-04).

---

## 2. Objetivos

1. Externalizar os prompts metodológicos do código-fonte para arquivos versionados por idioma (`locales/pt-BR/prompts/` e `locales/en-US/prompts/`).
2. Adicionar console interativo (REPL), saída estruturada `--json` para automação/scripts e composition root central (`container.ts`).
3. Garantir transações atômicas no SQLite, migrations via `PRAGMA user_version` e proteção contra path traversal (`path-safety.ts`).
4. Elevar a cobertura de testes unitários e E2E da CLI e publicar a release `v1.0.0`.

---

## 3. Tarefas Trabalhadas

| ID / Referência | Descrição | Status |
|---|---|---|
| `v1.0.0-REPL` | Console interativo (REPL) compartilhando `buildProgram` com a CLI one-shot | Concluído |
| `v1.0.0-JSON` | Flag global `--json` e apresentador centralizado em `src/cli/output.ts` | Concluído |
| `v1.0.0-PROMPTS` | Externalização de 24 prompts e templates para `locales/<lang>/prompts/` | Concluído |
| `v1.0.0-DB-TX` | Transações atômicas no `CycleService` e migrations versionadas via `PRAGMA user_version` | Concluído |
| `v1.0.0-SEC` | Contenção de caminhos (`path-safety.ts`), rejeição de NUL bytes e `SECURITY.md` | Concluído |
| `v1.0.0-AUTH-PREP` | Fundação das estratégias de autenticação de LLM (API Key, OAuth Device Code/PKCE, ADC) | Concluído |
| `v1.0.0-QA` | Padronização ESLint + Prettier, GitHub Actions CI e 174 testes automatizados | Concluído |
| `v1.0.0-DOCS` | Criação de `DISTRIBUICAO.md`, `CONTRIBUTING.md` e artefatos de ciclo de 2026-06-04 | Concluído |

---

## 4. Decisões

### DEC-001 — Externalização de Prompts e Internacionalização (`locales/`)
- **Contexto:** Os prompts metodológicos estavam embutidos em um único arquivo TypeScript de ~3.250 linhas, dificultando manutenção e suporte multilíngue.
- **Alternativas avaliadas:**
  1. Manter strings hardcoded no código.
  2. Externalizar para arquivos Markdown estruturados (`system/`, `user/`, `templates/`, `fragments/`) por locale (`pt-BR`, `en-US`).
- **Decisão:** Externalizar todos os prompts para `locales/` com substituição de placeholders (`{{DIFF_RULES}}`, `{{TEMPLATE}}`).
- **Justificativa:** Desacopla a evolução dos prompts metodológicos do código compilado e viabiliza múltiplos idiomas.
- **Impactos:** `llm-prompts-provider.ts` passa a carregar os templates do diretório `locales/`.
- **Riscos:** Arquivos de `locales/` precisarem estar presentes no pacote distribuído.
- **Validação:** Testes de carregamento de prompts e validação do pacote npm (`DISTRIBUICAO.md`).

### DEC-002 — Transacionalidade SQLite e Segurança de Filesystem (`path-safety`)
- **Contexto:** Operações multi-passo do ciclo (`begin`, `createBackupDocs`, `clearCycle`) e escritas no disco precisavam de garantias contra corrupção parcial e travessia de diretório (`../`).
- **Alternativas avaliadas:**
  1. Operações de banco avulsas sem Unit of Work transacional.
  2. Bloco `transactional()` reentrante apoiado em `UnitOfWork` e validação `assertPathWithin` no `FileSystemRepository`.
- **Decisão:** Implementar transações reentrantes no SQLite e contenção estrita de caminhos em todas as escritas de arquivo.
- **Justificativa:** Atende aos requisitos não funcionais `RNF-009` (persistência transacional) e `RNF-015`/`RNF-016` (execução local segura).
- **Impactos:** Todas as mutações de ciclo tornam-se atômicas e caminhos maliciosos ou com NUL bytes são bloqueados.
- **Riscos:** Nenhum.
- **Validação:** Suíte de testes de `CycleService` (snapshot, rollback, commit) e `path-safety.test.ts`.

---

## 5. Alterações Realizadas

- Implementação de `src/cli/repl.ts`, `src/cli/output.ts`, `src/cli/container.ts`, `src/shared/path-safety.ts`, `src/shared/retry.ts`.
- Externalização dos prompts em `locales/pt-BR/prompts/` e `locales/en-US/prompts/`.
- Criação de `DISTRIBUICAO.md`, `CONTRIBUTING.md`, `SECURITY.md` e `CHANGELOG.md`.

---

## 6. Testes, Lint, Build e Cobertura

- **Format & Lint:** `prettier --check` e `eslint` sem erros ou warnings.
- **Testes:** 174 testes passando (unitários + E2E da camada de comando da CLI com SQLite e filesystem reais).
- **Cobertura:** Elevada de ~29% para ~53% das linhas com `@vitest/coverage-v8`.

---

## 7. Pendências

- Evitar que a LLM resuma ou corrompa tabelas grandes de backlog durante a geração de documentos vivos e criar validação determinística de consistência causal.

---

## 8. Insumos para MEDE

- `CHANGELOG.md` (seção `[1.0.0] - 2026-06-05`).
- Artefatos em `docs/` datados de `2026-06-04` (`ata-2026-06-04.md`, `adr-2026-06-04.md`, `esm-2026-06-04.md`, `leg-2026-06-04.md`).
