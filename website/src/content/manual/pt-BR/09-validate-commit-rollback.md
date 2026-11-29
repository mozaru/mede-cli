---
title: "9. Validate, Commit e Rollback"
order: 9
description: "Como auditar consistência causal com validate, consolidar o ciclo com commit e desfazer tudo com segurança via rollback."
---

# 9. `validate`, `commit` e `rollback`

Quando todas as etapas do ciclo terminam, o ciclo entra no estado `AWAITING_COMMIT`. Antes de consolidar definitivamente as alterações no repositório, você deve validar a consistência causal do projeto.

---

## 9.1 Validação Causal (`mede-cli validate`)

O comando `validate` (ou a tool MCP `mede_validate`) reconstrói o estado real do backlog a partir da trajetória histórica e compara com `docs/situacao-atual.md`:

```bash
# Validação informativa (exibe relatório)
mede-cli validate

# Validação estrita (retorna exit code != 0 se houver qualquer inconsistência — ideal para CI/scripts)
mede-cli validate --strict
```

### O que o `validate` verifica?

1. **Replay cronológico completo:** lê `docs/entendimento-inicial.md`, percorre todos os `esm-*.md` e `leg-*.md` em ordem de ciclo/data (suportando `AAAAMMDD`, `AAAA-MM-DD`, sufixos `-slug` e tabelas legadas de `## Entregas`) e reconstrói o último status conhecido de cada ID (`DEI-...` e `ESM-...`).
2. **Comparação item a item:** verifica se todos os itens do replay existem em `docs/situacao-atual.md`, se não há duplicatas e se os status coincidem.
3. **Auditoria de indicadores:** confere se os contadores em `docs/situacao-atual.md` (`Itens concluídos`, `Itens em andamento`, `Itens pendentes` incluindo `Aguardando formalização`, e `Itens cancelados`) batem exatamente com a tabela consolidada.

Saída esperada quando tudo está consistente:

```text
Consistência causal validada com sucesso (0 inconsistências).
```

---

## 9.2 Confirmando o Ciclo (`mede-cli commit`)

Após o `validate` passar sem erros:

```bash
mede-cli commit
```

O que o `commit` faz:
- Descarta o snapshot temporário do ciclo;
- Mantém todos os artefatos históricos criados (`ata`, `adr`, `esm`, `leg`) e as atualizações dos documentos vivos;
- Marca o ciclo como `CLOSED` no banco `.mede/mede.db`.

> **Atenção:** `mede-cli commit` consolida o ciclo dentro do MEDE; ele **não** executa `git commit` automaticamente. Depois dele, você revisa `git status` / `git diff` e faz seu commit Git normalmente.

---

## 9.3 Cancelando Tudo (`mede-cli rollback`)

Se em qualquer momento durante o ciclo você decidir abortar (seja por erro de escopo, mudança de plano ou divergência irreconciliável):

```bash
mede-cli rollback
```

O que o `rollback` faz:
1. Restaura integralmente todos os **documentos vivos** a partir do snapshot salvo no início do ciclo;
2. Remove os **artefatos históricos** criados durante o ciclo atual;
3. Encerra o ciclo como `CLOSED`, deixando o repositório exatamente como estava antes do `mede-cli cycle`.
