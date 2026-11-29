---
title: "4. Configuration File (mede.config.json)"
order: 4
description: "Creating, inspecting, and applying mede.config.json, key settings, and .env.mede precedence."
---

# 4. Configuration File (`mede.config.json`)

## 4.1 Creating and Updating

```bash
# Create default mede.config.json
mede-cli config init

# Inspect active configuration
mede-cli config

# Sync manual edits into .mede/mede.db
mede-cli config apply
```

## 4.2 Key Sections

- `language`: `"pt-BR"` or `"en-US"`.
- `docsRoot`: root directory for managed documentation (default: `"docs"`).
- `directories` & `prefixes`: historical artifact folders and prefixes (`ata`, `adr`, `esm`, `leg`).
- `fileNames`: living documents (`readme.md`, `entendimento-inicial.md`, `situacao-atual.md`, `requisitos-funcionais.md`, etc.).
- `envFile`: optional project-specific `.env` file path.
- `llm`: provider, model, endpoint, `apiKeyEnv` (never store raw secrets in JSON).

## 4.3 Environment Precedence (`.env.mede`)

1. OS environment variables
2. `--env-file <path>` flag
3. `"envFile"` in `mede.config.json`
4. `.env.mede` in project root
5. `.env` in project root

Test your LLM setup with:

```bash
mede-cli llm
mede-cli llm test -p "Reply OK"
```
