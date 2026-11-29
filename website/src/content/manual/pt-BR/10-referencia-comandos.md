---
title: "10. Referência Completa de Comandos e MCP"
order: 10
description: "Catálogo completo de comandos CLI, flags globais e tools/resources/prompts do servidor MCP."
---

# 10. Referência Completa de Comandos e MCP

Use esta página como consulta rápida de todos os comandos da CLI, flags e ferramentas expostas pelo servidor MCP.

---

## 10.1 Flags Globais (válidas em qualquer comando)

| Flag | Descrição |
|---|---|
| `--json` | Emite a saída estruturada em JSON (ideal para scripts e automação) |
| `--env-file <caminho>` | Carrega arquivo `.env` específico (prioritário sobre `.env.mede` e `.env`) |
| `--help` / `-h` | Exibe ajuda do comando |

---

## 10.2 Comandos da CLI

### Ciclo e Fluxo Documental

| Comando | Flags | Descrição |
|---|---|---|
| `mede-cli init` | `-p`, `-f`, `--guided` | Inicia ciclo inicial (3 etapas) para criar `readme.md` e `entendimento-inicial.md` |
| `mede-cli cycle` | `-p`, `-f`, `--guided`, `-a` | Inicia ciclo evolutivo completo (12 etapas) com snapshot |
| `mede-cli submit` | `-f`, `--stdin`, `-c`, `-a` | Envia proposta da LLM no modo guiado |
| `mede-cli approve` | `-a`, `--guided` | Aprova etapa atual e avança para a próxima |
| `mede-cli reject` | `-a`, `--guided` | Rejeita etapa atual (rejeitar ATA aborta o ciclo; demais etapas pulam) |
| `mede-cli refine` | `-p`, `-f`, `--guided` | Solicita refinamento da proposta atual |
| `mede-cli retry` | `--guided` | Reexecuta a etapa atual após falha |
| `mede-cli reset` | — | Limpa a proposta atual e volta ao início da etapa corrente |
| `mede-cli validate` | `--strict` | Valida consistência causal entre histórico e `situacao-atual.md` |
| `mede-cli commit` | — | Consolida o ciclo e descarta o snapshot |
| `mede-cli rollback` | — | Cancela o ciclo e restaura o snapshot inicial |

### ChangeSets e Inspeção

| Comando | Flags | Descrição |
|---|---|---|
| `mede-cli status` | — | Mostra estado do projeto, ciclo, etapa e pendências |
| `mede-cli pending` | `-a` | Lista ChangeChunks pendentes |
| `mede-cli apply` | `-a` | Aplica ChangeChunk atual (ou todos com `-a`) |
| `mede-cli discard` | `-a` | Descarta ChangeChunk atual (ou todos com `-a`) |
| `mede-cli files` | `-b` | Lista arquivos alterados/criados no ciclo (ou do snapshot com `-b`) |
| `mede-cli diff <arquivo>` | — | Exibe diff acumulado do arquivo no ciclo |
| `mede-cli cat <arquivo>` | `-b` | Exibe conteúdo atual do arquivo (ou do snapshot com `-b`) |

### Configuração, LLM, MCP e Manutenção

| Comando | Flags | Descrição |
|---|---|---|
| `mede-cli` | `--repl` | Abre a TUI interativa (ou REPL com `--repl`) |
| `mede-cli config` | — | Mostra configuração carregada |
| `mede-cli config init` | — | Cria `mede.config.json` padrão |
| `mede-cli config apply` | — | Sincroniza alterações manuais de `mede.config.json` com o banco local |
| `mede-cli llm` | — | Inspeciona provedores e perfis de LLM |
| `mede-cli llm test` | `-p` | Executa prompt isolado de teste na LLM |
| `mede-cli llm login` | `--provider`, `--token` | Salva credencial OAuth no cofre local |
| `mede-cli llm logout` | `--provider` | Remove credencial OAuth do cofre local |
| `mede-cli mcp` | — | Inicia servidor MCP JSON-RPC 2.0 sobre `stdin/stdout` |
| `mede-cli mcp install` | `--agent`, `--project`, `--dry-run` | Registra MCP e skills nos agentes instalados |
| `mede-cli doctor` | `--offline` | Executa diagnóstico completo do projeto e ambiente |
| `mede-cli check` | — | Verifica se existe nova versão disponível |
| `mede-cli update` | `--check`, `-f` | Atualiza o binário para a versão mais recente |

---

## 10.3 Tools do Servidor MCP (`mede-cli mcp`)

| Tool MCP | Equivalente CLI | Finalidade |
|---|---|---|
| `mede_status` | `status` | Estado atual do projeto e ciclo |
| `mede_init` | `init --guided` | Inicia ciclo inicial (3 etapas) |
| `mede_cycle_start` | `cycle --guided` | Inicia ciclo evolutivo (12 etapas) |
| `mede_get_phase_prompt` | — | Retorna prompt e contexto isolado da etapa atual |
| `mede_submit_proposal` | `submit` | Submete saída da etapa (suporta `autoApprove`) |
| `mede_pending` / `mede_apply` / `mede_discard` | `pending` / `apply` / `discard` | Gerencia ChangeChunks |
| `mede_approve` / `mede_reject` / `mede_refine` | `approve` / `reject` / `refine` | Decide ou refina a etapa atual |
| `mede_retry` / `mede_reset` | `retry` / `reset` | Recuperação da etapa atual |
| `mede_files` / `mede_cat` / `mede_diff` | `files` / `cat` / `diff` | Inspeção de arquivos e diffs |
| `mede_validate` | `validate` | Validação causal do backlog |
| `mede_commit` / `mede_rollback` | `commit` / `rollback` | Finalização ou reversão do ciclo |
| `mede_config_init` | `config init` | Cria `mede.config.json` padrão |
