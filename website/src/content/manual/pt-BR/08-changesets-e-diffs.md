---
title: "8. ChangeSets, Diffs e Inspeção"
order: 8
description: "O que é um ChangeSet e um ChangeChunk, e como listar, aplicar, descartar e inspecionar diffs com pending, apply, discard, files, cat e diff."
---

# 8. ChangeSets, Diffs e Inspeção

No MEDE-CLI, **nada é gravado diretamente no arquivo final sem antes passar por um `ChangeSet`**. Entender esse conceito dá a você controle granular linha a linha sobre cada modificação proposta.

---

## 8.1 O que é um ChangeSet e um ChangeChunk?

- **ChangeSet:** é o conjunto de alterações propostas para um único arquivo em uma fase do ciclo.
- **ChangeChunk:** é cada bloco individual de diff (`@@ -linha,contagem +linha,contagem @@`) dentro de um `ChangeSet`.

Cada `ChangeChunk` possui um estado transacional:
- `AWAITING_APPROVAL`: aguardando sua decisão (`apply` ou `discard`).
- `APPROVED`: aplicado ao buffer do artefato.
- `REJECTED`: descartado pelo usuário.

---

## 8.2 Listando e Decidindo Trechos Pendentes (`pending`, `apply`, `discard`)

### Ver trechos pendentes da fase atual

```bash
# Mostra o próximo ChangeChunk pendente
mede-cli pending

# Lista todos os ChangeChunks pendentes do ChangeSet atual
mede-cli pending -a
```

### Aplicar ou descartar trechos

```bash
# Aplica o próximo ChangeChunk
mede-cli apply

# Aplica TODOS os ChangeChunks do ChangeSet atual
mede-cli apply -a

# Descarta o próximo ChangeChunk (não aplica aquela alteração)
mede-cli discard

# Descarta todos os ChangeChunks pendentes
mede-cli discard -a
```

> **Dica:** se você quiser aplicar apenas os trechos 1 e 3 e rejeitar o trecho 2, basta alternar `mede-cli pending`, `mede-cli apply` e `mede-cli discard` um por um!

---

## 8.3 Inspecionando Arquivos e Diffs (`files`, `cat`, `diff`)

Durante o ciclo, você pode auditar tudo o que foi criado ou modificado até o momento:

### Listar arquivos tocados no ciclo

```bash
# Lista arquivos criados e modificados no ciclo atual
mede-cli files

# Lista os arquivos salvos no snapshot inicial (backup antes do ciclo)
mede-cli files -b
```

### Ver o diff acumulado de um arquivo

```bash
mede-cli diff docs/requisitos-funcionais.md
```

### Ler o conteúdo atual ou o backup de um arquivo

```bash
# Conteúdo atual durante o ciclo
mede-cli cat docs/situacao-atual.md

# Conteúdo original do snapshot (antes do ciclo começar)
mede-cli cat docs/situacao-atual.md -b
```
