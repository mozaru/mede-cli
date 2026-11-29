---
title: "5. First Documentation (init)"
order: 5
description: "Creating initial project documentation with mede-cli init, its 3 phases, and generated files."
---

# 5. First Documentation (`init`)

When a project has no baseline documentation yet, run `mede-cli init`. It runs a **3-phase initial cycle**:

| Phase | Name | Purpose | Output |
|---|---|---|---|
| **1/3** | `EXTRACT_BACKLOG` | Extracts initial backlog (`BLI`) items | Operational DB |
| **2/3** | `GENERATE_README` | Generates `docs/readme.md` | ChangeSet |
| **3/3** | `GENERATE_INITIAL_UNDERSTANDING` | Generates frozen `docs/entendimento-inicial.md` with `DEI-...` items | ChangeSet |

## Running `init`

```bash
# Autonomous mode
mede-cli init -p "System overview" -f ./notes.md

# Guided mode (no API key)
mede-cli init --guided -p "System overview" -f ./notes.md
mede-cli submit -f response1.json -a
mede-cli submit -f response2.diff -a
mede-cli submit -f response3.diff -a
mede-cli commit
```
