---
title: "1. Installation, Check & Update"
order: 1
description: "How to install MEDE-CLI, verify binary integrity with SHA-256, check for updates, and self-update."
---

# 1. Installation, Check & Update

**MEDE-CLI** is distributed as a **single native Go binary** with zero runtime dependencies (no Node.js or Python required).

---

## 1.1 Download by Operating System

Download the binary for your platform from the [Download](/en/download) page (no login required) or via terminal:

### Linux (x64)

```bash
curl -LO https://mede.11tech.com.br/downloads/mede-cli-2.1.0-linux-amd64
chmod +x mede-cli-2.1.0-linux-amd64
sudo mv mede-cli-2.1.0-linux-amd64 /usr/local/bin/mede-cli
```

### macOS (Apple Silicon / ARM64)

```bash
curl -LO https://mede.11tech.com.br/downloads/mede-cli-2.1.0-darwin-arm64
chmod +x mede-cli-2.1.0-darwin-arm64
sudo mv mede-cli-2.1.0-darwin-arm64 /usr/local/bin/mede-cli
```

### Windows (PowerShell)

1. Download `mede-cli-2.1.0-windows-amd64.exe` from `/en/download`.
2. Rename it to `mede-cli.exe` in a dedicated folder (e.g. `C:\tools\mede\`).
3. Add that folder to your user `PATH`:

```powershell
$dir = "C:\tools\mede"
New-Item -ItemType Directory -Force -Path $dir | Out-Null
[Environment]::SetEnvironmentVariable("Path", $env:Path + ";$dir", "User")
```

---

## 1.2 Verifying Integrity (`SHA256SUMS`)

```bash
curl -LO https://mede.11tech.com.br/downloads/SHA256SUMS
sha256sum -c SHA256SUMS --ignore-missing
```

---

## 1.3 Verifying the Installation

```bash
mede-cli --version
```

---

## 1.4 Checking and Updating (`check` & `update`)

```bash
# Check if a newer release is available
mede-cli check
mede-cli check --json

# Download, verify SHA-256, and replace the binary
mede-cli update

# Force re-install even on the same version
mede-cli update -f
```

> **`MEDE_UPDATE_URL`:** By default, `mede-cli` checks `https://mede.11tech.com.br/api/releases/latest` with automatic fallback to `https://mede.11tech.com.br/downloads/SHA256SUMS` and GitHub Releases. Set `MEDE_UPDATE_URL` to override in air-gapped environments.
