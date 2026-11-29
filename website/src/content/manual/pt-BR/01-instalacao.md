---
title: "1. Instalação, Check e Atualização"
order: 1
description: "Como instalar o MEDE-CLI, validar integridade com SHA-256, verificar novas versões com check e atualizar com update."
---

# 1. Instalação, Check e Atualização

O **MEDE-CLI** é distribuído como um **binário nativo único em Go** (sem necessidade de Node.js, Python ou runtime externo). Nesta lição você aprende a instalar, verificar a integridade do binário e mantê-lo atualizado.

---

## 1.1 Download por Sistema Operacional

Baixe o binário correspondente ao seu sistema na página de [Download](/download) (sem necessidade de login) ou diretamente via terminal:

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

1. Baixe `mede-cli-2.1.0-windows-amd64.exe` em `/download`.
2. Renomeie para `mede-cli.exe` (ou `mede.exe`, se preferir) e salve em uma pasta fixa (ex: `C:\tools\mede\`).
3. Adicione essa pasta ao `PATH` do usuário:

```powershell
$dir = "C:\tools\mede"
New-Item -ItemType Directory -Force -Path $dir | Out-Null
# Mova o executável para C:\tools\mede\mede-cli.exe
[Environment]::SetEnvironmentVariable("Path", $env:Path + ";$dir", "User")
```

---

## 1.2 Verificando a Integridade (`SHA256SUMS`)

Todos os binários oficiais possuem hash publicado em `https://mede.11tech.com.br/downloads/SHA256SUMS`:

```bash
curl -LO https://mede.11tech.com.br/downloads/SHA256SUMS
sha256sum -c SHA256SUMS --ignore-missing
```

No Windows PowerShell:

```powershell
Get-FileHash .\mede-cli.exe -Algorithm SHA256
```

---

## 1.3 Validando a Instalação

Abra um novo terminal e confirme a versão instalada:

```bash
mede-cli --version
```

Saída esperada:

```text
mede-cli version 2.1.0 (Build: ...)
```

---

## 1.4 Verificando e Atualizando (`check` e `update`)

O MEDE-CLI possui dois comandos integrados para acompanhar novas versões diretamente contra `https://mede.11tech.com.br/`:

### Apenas verificar se existe nova versão

```bash
mede-cli check
```

Ou com saída em JSON (útil para scripts/CI):

```bash
mede-cli check --json
```

Possíveis resultados:
- `Você já está na versão mais recente do mede-cli (2.1.0).`
- `Nova versão disponível: 2.2.0 (atual: 2.1.0). Execute 'mede-cli update'.`

### Baixar e substituir o binário automaticamente

```bash
mede-cli update
```

Flags úteis do `update`:
- `mede-cli update --check`: apenas verifica sem instalar (equivalente a `mede-cli check`).
- `mede-cli update --force` (ou `-f`): força o download e reinstalação mesmo que já esteja na mesma versão.

> **Variável `MEDE_UPDATE_URL`:** por padrão o CLI consulta `https://mede.11tech.com.br/api/releases/latest` com fallback automático para `https://mede.11tech.com.br/downloads/SHA256SUMS` e GitHub Releases. Em ambientes corporativos offline/mirror, você pode apontar `MEDE_UPDATE_URL` para um espelho interno.
