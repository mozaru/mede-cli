---
title: "6. Criando um Novo Ciclo (cycle)"
order: 6
description: "Como iniciar um ciclo evolutivo de 12 etapas com mede-cli cycle, arquivos históricos vs vivos e blocos determinísticos."
---

# 6. Criando um Novo Ciclo (`cycle`)

Cada entrega, sprint, reunião ou marco relevante do projeto gera um **ciclo MEDE** (`mede-cli cycle`). Ao iniciar um ciclo, o MEDE-CLI tira um **snapshot de segurança** de todos os documentos vivos e conduz 12 etapas causais em sequência.

---

## 6.1 Iniciando o Ciclo

```bash
# Modo padrão (chama LLM configurada e para para revisão a cada etapa)
mede-cli cycle -p "Encerramos a entrega da sprint 4 com login OAuth e cancelamento de convites" -f memory-stage-004.md

# Modo automático de aprovação (avança todas as etapas sem pausar)
mede-cli cycle -p "Entrega sprint 4" -f memory-stage-004.md -a

# Modo guiado (sem API Key — exibe o prompt para você ou seu agente submeter)
mede-cli cycle --guided -p "Entrega sprint 4" -f memory-stage-004.md
```

> **Regra da numeração de ciclo:** o número `NNN` do ciclo é calculado no início do ciclo como `quantidade de atas existentes + 1` e fica travado durante todas as 12 etapas (por exemplo, `004`).

---

## 6.2 As 12 Etapas do Ciclo Evolutivo

| Etapa | Fase | Entradas Principais | Arquivo Gerado / Modificado | Tipo |
|---|---|---|---|---|
| **1/12** | `EXTRACT_BACKLOG` | Contexto + `situacao-atual.md` | Atualiza backlog operacional (novos itens `ESM-...` e mudanças de status) | Info |
| **2/12** | `GENERATE_MEETING` | `situacao-atual.md` + contexto | `docs/atas-de-reuniao/ata-AAAAMMDD-NNN.md` | Histórico |
| **3/12** | `GENERATE_ADR` | `ata` | `docs/decisoes-arquiteturais/adr-AAAAMMDD-NNN.md` | Histórico |
| **4/12** | `GENERATE_ESM` | `ata` | `docs/especificacao-manutencao-sistema/esm-AAAAMMDD-NNN.md` | Histórico |
| **5/12** | `GENERATE_DELIVERY_LOG` | `ata` + `esm` | `docs/log-entregas/leg-AAAAMMDD-NNN.md` | Histórico |
| **6/12** | `UPDATE_FUNCTIONAL_REQUIREMENTS` | `ata` + `adr` | `docs/requisitos-funcionais.md` | Vivo |
| **7/12** | `UPDATE_NON_FUNCTIONAL_REQUIREMENTS` | `ata` + `adr` | `docs/requisitos-nao-funcionais.md` | Vivo |
| **8/12** | `UPDATE_DATA_MODEL` | `ata` + `adr` + `RF` + `RNF` | `docs/modelo-de-dados.md` | Vivo |
| **9/12** | `UPDATE_TIMELINE` | `ata` + `adr` + `esm` + `RF` + `RNF` + `modelo` | `docs/cronograma.md` | Vivo |
| **10/12** | `UPDATE_SCOPE_AND_VISION` | `ata` + `adr` + `RF` + `RNF` + `modelo` | `docs/visao-e-escopo.md` | Vivo |
| **11/12** | `UPDATE_PROJECT_README` | `ata` + `adr` + `visao-e-escopo` | `docs/readme.md` | Vivo |
| **12/12** | `UPDATE_CURRENT_STATE` | `ata` + `adr` + `RF` + `RNF` + `modelo` + `visao-e-escopo` | `docs/situacao-atual.md` | Vivo |

---

## 6.3 Documentos Históricos vs. Documentos Vivos

- **Artefatos Históricos (`ata`, `adr`, `esm`, `leg`):** são criados com o padrão `prefixo-AAAAMMDD-NNN.md` e nunca mais devem ser alterados em ciclos posteriores. Eles formam o registro causal auditável do projeto.
- **Documentos Vivos (`readme.md`, `visao-e-escopo.md`, `requisitos-*.md`, `modelo-de-dados.md`, `cronograma.md`, `situacao-atual.md`):** evoluem por diff mínimo a cada ciclo e possuem backup integral no snapshot enquanto o ciclo está aberto.

---

## 6.4 Blocos Determinísticos (`<!-- BEGIN-... -->`)

No **LEG** e em **`situacao-atual.md`**, tabelas de backlog e contadores ficam entre marcadores como:

```markdown
<!-- BEGIN-TABELA_ENTREGUES -->
...
<!-- END-TABELA_ENTREGUES -->
```

A LLM **nunca** calcula totais ou monta essas tabelas manualmente. O próprio MEDE-CLI preenche esses blocos de forma 100% determinística a partir do banco operacional — incluindo `TABELA_ENTREGUES`, `TABELA_NOVOS_CICLO`, `TABELA_EM_ANDAMENTO`, `TABELA_CANCELADOS` e os totais de `Estatística`.
