---
title: "5. Primeira Documentação (init)"
order: 5
description: "Como criar a documentação inicial de um projeto com mede-cli init, as 3 etapas do ciclo inicial e os arquivos gerados."
---

# 5. Primeira Documentação (`init`)

Quando um projeto ainda não possui sua linha de base documental (`readme.md` e `entendimento-inicial.md`), você utiliza o comando `mede-cli init`. Diferente de um ciclo evolutivo comum (12 etapas), o `init` executa um **ciclo inicial enxuto de 3 etapas**.

---

## 5.1 Executando o `init`

Você pode passar uma descrição inline (`-p`) e/ou anexar arquivos de contexto (`-f`, que aceita arquivos ou diretórios inteiros):

### Modo Autônomo (com LLM configurada)

```bash
mede-cli init -p "Sistema de gestão de clínicas veterinárias com agendamento, prontuário e faturamento" -f ./notas-reuniao.md
```

### Modo Guiado (sem API Key)

```bash
mede-cli init --guided -p "Sistema de gestão de clínicas veterinárias" -f ./briefing.md
```

---

## 5.2 As 3 Etapas do Primeiro Ciclo

| Etapa | Nome Interno | O que faz | Saída |
|---|---|---|---|
| **1/3** | `EXTRACT_BACKLOG` | Extrai os itens iniciais do backlog (`BLI`) a partir do contexto | Registro no banco operacional |
| **2/3** | `GENERATE_README` | Gera a proposta de `docs/readme.md` | ChangeSet em `docs/readme.md` |
| **3/3** | `GENERATE_INITIAL_UNDERSTANDING` | Gera a proposta de `docs/entendimento-inicial.md` com tabela de backlog inicial `DEI-...` | ChangeSet em `docs/entendimento-inicial.md` |

---

## 5.3 Passo a Passo no Modo Guiado (sem API Key)

1. Execute `mede-cli init --guided -p "Descrição do sistema"`.
2. O MEDE-CLI exibe o prompt da Etapa 1 (`EXTRACT_BACKLOG`) com o formato JSON esperado.
3. Cole o prompt na sua LLM (ou deixe o agente MCP fazer isso) e salve a resposta em `resp1.json`.
4. Submeta a resposta:

```bash
mede-cli submit -f resp1.json -a
```

A flag `-a` aprova a etapa e já gera o prompt da Etapa 2 (`GENERATE_README`).

5. Repita para a Etapa 2 e Etapa 3 enviando o unified diff retornado pela LLM:

```bash
mede-cli submit -f resp2.diff -a
mede-cli submit -f resp3.diff -a
```

6. Ao chegar em `AWAITING_COMMIT`, confirme o ciclo:

```bash
mede-cli commit
```

---

## 5.4 Arquivos Gerados pelo `init`

Após o `commit`, você terá na pasta `docs/`:
- `docs/readme.md`: visão geral, propósito e estrutura inicial do projeto.
- `docs/entendimento-inicial.md`: documento histórico congelado (nunca deve ser reescrito em ciclos futuros) contendo o escopo fundador e a tabela de itens `DEI-AAAAMMDD-001-<NAT>-BLI-<NNNN>`.

A partir daqui, toda evolução do projeto passa a acontecer com `mede-cli cycle`.
