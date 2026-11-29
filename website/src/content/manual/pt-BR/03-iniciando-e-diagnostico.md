---
title: "3. Iniciando e Diagnosticando o Ambiente"
order: 3
description: "Primeiros passos em um repositório: doctor, status, modos de execução (TUI, REPL, CLI, MCP) e banco local .mede/mede.db."
---

# 3. Iniciando e Diagnosticando o Ambiente

Antes de iniciar qualquer ciclo documental em um projeto, vale entender como o MEDE-CLI enxerga o seu repositório e quais ferramentas de diagnóstico estão disponíveis.

---

## 3.1 Diagnóstico do Ambiente (`mede-cli doctor`)

Execute na raiz do seu projeto:

```bash
mede-cli doctor
```

O `doctor` verifica:
- Versão do binário e se há atualização disponível (use `--offline` para pular a checagem remota);
- Presença e validade de `mede.config.json`;
- Existência do diretório `docs/` e dos documentos vivos;
- Integridade do banco operacional `.mede/mede.db`;
- Configuração de LLM / variáveis de ambiente (`.env.mede`, `.env`) quando em modo autônomo;
- Consistência causal atual (`validate`).

Exemplo sem rede:

```bash
mede-cli doctor --offline
```

---

## 3.2 Inspecionando o Estado Atual (`mede-cli status`)

Para saber em que pé está o projeto (se existe ciclo aberto, qual fase está ativa, quantos ChangeSets pendentes existem):

```bash
mede-cli status
```

Saída típica sem ciclo aberto:

```text
      Projeto : MeuSistema
      CaminhoRaiz     : /repos/meu-sistema
      CaminhoDocs     : /repos/meu-sistema/docs
      Idioma     : pt-BR
      Ciclo        : --
      Etapa         : --
      ChangeSet    : -
```

Saída durante um ciclo aberto:

```text
    Ciclo        : OPEN
    Fase         : GENERATE_DELIVERY_LOG
    Artefato     : docs/log-entregas/leg-20261129-004.md
    Estado       : aguardando aprovação da fase
    Proposta     : gerada
    Arquivos modificados: 1
    Arquivos criados: 3
    Modo automático    : none
```

Para automação e scripts, adicione `--json` a qualquer comando:

```bash
mede-cli status --json
```

---

## 3.3 Os 4 Modos de Operação

| Modo | Comando | Quando usar |
|---|---|---|
| **TUI Interativa** | `mede-cli` | Sem argumentos, abre interface visual no terminal (Bubble Tea) |
| **REPL** | `mede-cli --repl` | Console interativo linha a linha para encadear comandos |
| **CLI Direta** | `mede-cli <subcomando>` | Automação, scripts, uso direto no terminal |
| **Servidor MCP** | `mede-cli mcp` | Integração com Claude, Codex, OpenCode, Cursor, Antigravity, VS Code |

---

## 3.4 O Diretório `.mede/` (Estado Efêmero)

O MEDE-CLI mantém um banco SQLite local em `.mede/mede.db`. Regra fundamental da metodologia:
- **A verdade do projeto está nos arquivos Markdown em `docs/`.**
- O banco `.mede/mede.db` guarda apenas o estado transacional do ciclo em andamento (conversas de fase, ChangeSets, ChangeChunks, snapshots temporários).
- Adicione `.mede/` ao seu `.gitignore` se não quiser versionar o estado operacional local.
