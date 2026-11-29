---
title: "7. Approval, Rejection & Error Recovery"
order: 7
description: "Approving, rejecting, refining phases, submitting guided proposals, and recovering from errors with retry and reset."
---

# 7. Approval, Rejection & Error Recovery

## Approving, Rejecting & Refining

```bash
mede-cli approve           # Approve current phase
mede-cli approve -a        # Approve current and auto-approve remaining phases
mede-cli reject            # Reject current phase (rejecting ATA aborts the whole cycle)
mede-cli refine -p "..."   # Refine current phase with extra instructions
mede-cli submit -f out.diff -a  # Submit LLM output in guided mode
```

> **Special rule for ATA (Phase 2/12):** rejecting the meeting minutes aborts and rolls back the entire cycle. In all other phases, `reject` skips that phase and advances.

## Error Recovery (`retry`, `reset`, `doctor`)

- **Network timeout / invalid LLM output:** run `mede-cli retry` (or `mede-cli retry --guided` to switch to guided mode).
- **Corrupted phase conversation:** run `mede-cli reset` to clear only the current phase proposal without losing earlier approved phases.
- **Auth error (`HTTP 401`):** inspect `mede-cli llm` and `mede-cli doctor --offline`, update `.env.mede`, test with `mede-cli llm test -p "OK"`, then run `mede-cli retry`.
