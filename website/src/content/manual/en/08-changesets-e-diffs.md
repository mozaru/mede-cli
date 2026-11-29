---
title: "8. ChangeSets, Diffs & Inspection"
order: 8
description: "Understanding ChangeSets and ChangeChunks, and using pending, apply, discard, files, cat, and diff."
---

# 8. ChangeSets, Diffs & Inspection

- **ChangeSet:** proposed modifications for a single file in a phase.
- **ChangeChunk:** an individual diff hunk (`AWAITING_APPROVAL`, `APPROVED`, `REJECTED`).

## Granular Commands

```bash
mede-cli pending           # Show next pending ChangeChunk
mede-cli pending -a        # List all pending ChangeChunks
mede-cli apply             # Apply next ChangeChunk (or -a for all)
mede-cli discard           # Discard next ChangeChunk (or -a for all)
mede-cli files [-b]        # List modified/created files (-b for initial snapshot)
mede-cli diff <file>       # Show accumulated diff for a file
mede-cli cat <file> [-b]   # Show current file content (-b for snapshot)
```
