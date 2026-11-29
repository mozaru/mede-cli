---
title: "6. Creating a New Cycle (cycle)"
order: 6
description: "Starting a 12-phase evolutionary cycle with mede-cli cycle, historical vs living documents, and deterministic blocks."
---

# 6. Creating a New Cycle (`cycle`)

Each delivery, sprint, or milestone runs as a **12-phase causal cycle**:

```bash
mede-cli cycle -p "Sprint 4 delivery summary" -f memory-stage-004.md
mede-cli cycle -p "Sprint 4 delivery" -f memory-stage-004.md -a
mede-cli cycle --guided -p "Sprint 4 delivery" -f memory-stage-004.md
```

## The 12 Phases

1. `EXTRACT_BACKLOG` — extracts new `ESM-...` items and status updates
2. `GENERATE_MEETING` — `ata-AAAAMMDD-NNN.md` (Historical)
3. `GENERATE_ADR` — `adr-AAAAMMDD-NNN.md` (Historical)
4. `GENERATE_ESM` — `esm-AAAAMMDD-NNN.md` (Historical)
5. `GENERATE_DELIVERY_LOG` — `leg-AAAAMMDD-NNN.md` (Historical)
6. `UPDATE_FUNCTIONAL_REQUIREMENTS` — `requisitos-funcionais.md` (Living)
7. `UPDATE_NON_FUNCTIONAL_REQUIREMENTS` — `requisitos-nao-funcionais.md` (Living)
8. `UPDATE_DATA_MODEL` — `modelo-de-dados.md` (Living)
9. `UPDATE_TIMELINE` — `cronograma.md` (Living)
10. `UPDATE_SCOPE_AND_VISION` — `visao-e-escopo.md` (Living)
11. `UPDATE_PROJECT_README` — `readme.md` (Living)
12. `UPDATE_CURRENT_STATE` — `situacao-atual.md` (Living)

Deterministic `<!-- BEGIN-... -->` blocks (including `TABELA_ENTREGUES`, `TABELA_EM_ANDAMENTO`, `TABELA_CANCELADOS`, and statistics) are computed directly by MEDE-CLI, never by the LLM.
