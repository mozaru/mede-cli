# Memory Stage 001 — Kick-off, Baseline Conceitual e Fundação Arquitetural (v0.1.0)

**Data de referência:** 2026-03-15 a 2026-04-17  
**Ciclo:** 001  
**Status:** Concluído (Reconstruído a partir de `docs/` e histórico Git)

---

## 1. Contexto do Ciclo

Este primeiro ciclo consolidou a concepção e o início formal do desenvolvimento do **MEDE-CLI** como ferramenta de linha de comando para evolução documental causal assistida por LLMs e supervisionada por humanos, baseada na metodologia **MEDE (Metodologia de Evolução Documental Estruturada)**.

Os insumos documentais que originaram este ciclo estão registrados em:
- `docs/entendimento-inicial.md`
- `docs/atas-de-reuniao/ata-2026-03-10-entendimento-inicial.md`
- `docs/atas-de-reuniao/ata-2026-03-15-kick-off.md`
- `docs/decisoes-arquiteturais/adr-2026-03-15-01-decisoes-iniciais.md`
- `docs/decisoes-arquiteturais/adr-2026-03-15-02-arquitetura-interna.md`

---

## 2. Objetivos

1. Formalizar a baseline documental do projeto (`entendimento-inicial.md`, `visao-e-escopo.md`, `requisitos-funcionais.md`, `requisitos-nao-funcionais.md`, `modelo-de-dados.md`, `situacao-atual.md`).
2. Definir o modelo operacional baseado em ciclos causais (`mede-cli cycle`), fases sequenciais e `ChangeSets`/`ChangeChunks` supervisionados.
3. Definir a arquitetura interna desacoplada e a persistência operacional efêmera em `.mede/mede.db` (SQLite) com reconstrução a partir da documentação Markdown.
4. Implementar a versão inicial (v0.1.0) com suporte aos comandos básicos da CLI e provedores de LLM (OpenAI, Anthropic, Ollama, Gemini, Azure).

---

## 3. Tarefas Trabalhadas

| ID | Descrição | Status |
|---|---|---|
| `BL-001` a `BL-011` | Definições conceituais e operacionais fundamentais do MEDE-CLI | Concluído |
| `DOC-001` a `DOC-007` | Produção da documentação baseline completa em `docs/` | Concluído |
| `ARQ-001` a `ARQ-005` | Definição das camadas internas, engine de fases, change-sets, filesystem applier e reconstrução | Concluído |
| `CLI-001` a `CLI-006` | Definição e prototipação dos comandos `status`, `pending`/`apply`/`discard`, `approve`, `reject`, `refine` e `cycle` | Concluído |
| `DB-001` a `DB-003` | Modelagem e implementação do esquema SQLite local em `.mede/mede.db` | Concluído |
| `LLM-001` a `LLM-003` | Interface abstrata de provedores de LLM e adaptadores iniciais (OpenAI, Ollama, Anthropic, Gemini, Azure) | Concluído |
| `CFG-001` a `CFG-002` | Estrutura do `mede.config.json` e sistema de prompts por fase metodológica | Concluído |
| `OSS-001` a `OSS-002` | Estruturação inicial do repositório e licenciamento Apache 2.0 | Concluído |

---

## 4. Decisões

### DEC-001 — Criação do MEDE-CLI com Supervisão Humana Obrigatória via Change-Sets
- **Contexto:** O uso direto e não supervisionado de LLMs gera deriva epistemológica e perda de causalidade entre reuniões, decisões e documentos vivos.
- **Alternativas avaliadas:**
  1. Processo manual de atualização documental.
  2. Ferramenta totalmente automática sem revisão humana.
  3. Copiloto metodológico em CLI baseado em ciclos causais e `ChangeSets` pendentes com aprovação humana obrigatória.
- **Decisão:** Adotar a alternativa 3 (formalizada no `ADR-2026-03-15-01`).
- **Justificativa:** Preserva a autoridade humana sobre a verdade documental enquanto automatiza a geração e sincronização causal entre artefatos históricos (`ata-*`, `adr-*`, `esm-*`, `leg-*`) e documentos vivos.
- **Impactos:** Toda alteração passa por fila de `ChangeSets` e `ChangeChunks` (`pending`, `apply`, `discard`, `approve`, `reject`, `refine`).
- **Riscos:** Curva de adoção metodológica inicial.
- **Validação:** Fluxo completo do ciclo operacionalizado com snapshot e rollback.

### DEC-002 — Estado Operacional Local Efêmero em `.mede/` (SQLite) e Verdade Documental no Markdown
- **Contexto:** Necessidade de controlar estado transacional do ciclo ativo sem criar dependência permanente de banco de dados externo.
- **Alternativas avaliadas:**
  1. Banco de dados permanente obrigatório.
  2. Estado efêmero em `.mede/mede.db` (SQLite) reconstruível a partir dos arquivos Markdown (`situacao-atual.md` e artefatos históricos).
- **Decisão:** Adotar estado efêmero em `.mede/` com motor de reconstrução (`ProjectReconstructionService`).
- **Justificativa:** Garante portabilidade em repositórios Git e resiliência caso o diretório `.mede/` seja removido.
- **Impactos:** Implementação de `Snapshot` de documentos vivos no início do ciclo para permitir `commit` e `rollback` seguros.
- **Riscos:** Divergência caso documentos vivos sejam editados fora do padrão esperado pelos parsers.
- **Validação:** Testes de reconstrução de estado a partir de `entendimento-inicial.md` e `situacao-atual.md`.

### DEC-003 — Arquitetura Interna Modular e Stack Inicial da v1 (TypeScript / Node.js)
- **Contexto:** Escolha da stack para prototipação rápida e validação do modelo metodológico na primeira versão.
- **Alternativas avaliadas:**
  1. TypeScript + Node.js (`commander`, `better-sqlite3`).
  2. Implementação inicial direta em Go ou Rust.
- **Decisão:** Construir a v1 em TypeScript + Node.js estruturada em motores desacoplados (`ADR-2026-03-15-02`).
- **Justificativa:** Velocidade de validação inicial do produto e distribuição via npm.
- **Impactos:** Criação da estrutura inicial em `src/` e configuração do pacote npm sob licença Apache 2.0.
- **Riscos:** Dependência de compilação nativa do `better-sqlite3` e exigência do runtime Node.js ≥ 20 nas máquinas clientes.
- **Validação:** Build inicial e publicação da estrutura base no repositório (`444cbbc` / `ff75dfc`).

---

## 5. Alterações Realizadas

- Criação da documentação baseline em `docs/` (`entendimento-inicial.md`, `visao-e-escopo.md`, `requisitos-funcionais.md`, `requisitos-nao-funcionais.md`, `modelo-de-dados.md`, `situacao-atual.md`, atas e ADRs de 2026-03-15).
- Implementação inicial do motor de ciclo, fases, change-sets, SQLite local e adaptadores de LLM.

---

## 6. Testes, Lint, Build e Cobertura

- **Build:** `npm run build` (`tsdown`) operacional.
- **Testes:** Estrutura inicial de testes unitários criada para validar o fluxo base.

---

## 7. Pendências

- Externalização e internacionalização completa dos prompts metodológicos.
- Consolidação de console interativo (REPL), flag `--json`, segurança contra path traversal e ampliação da cobertura de testes para lançamento da v1.0.0.

---

## 8. Insumos para MEDE

- Atas: `ata-2026-03-10-entendimento-inicial.md`, `ata-2026-03-15-kick-off.md`.
- ADRs: `adr-2026-03-15-01-decisoes-iniciais.md`, `adr-2026-03-15-02-arquitetura-interna.md`.
- Baseline documental consolidada em `docs/situacao-atual.md`.
