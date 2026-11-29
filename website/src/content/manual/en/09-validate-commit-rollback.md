---
title: "9. Validate, Commit & Rollback"
order: 9
description: "Auditing causal consistency with validate, finalizing with commit, and restoring snapshots with rollback."
---

# 9. `validate`, `commit` & `rollback`

## Causal Validation (`mede-cli validate`)

```bash
mede-cli validate
mede-cli validate --strict
```

Replays `entendimento-inicial.md`, `esm-*.md`, and `leg-*.md` chronologically (supporting `AAAAMMDD`, `AAAA-MM-DD`, `-slug`, and legacy `## Entregas` tables) and compares every item and indicator (`Concluído`, `Em andamento`, `Pendente`, `Aguardando formalização`, `Cancelado`) against `situacao-atual.md`.

## Commit & Rollback

```bash
mede-cli commit     # Finalize cycle, discard temporary snapshot (does not run git commit)
mede-cli rollback   # Abort cycle, restore all living docs from snapshot, remove cycle artifacts
```
