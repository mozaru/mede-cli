---
title: "7. Aprovação, Reprovação e Erros"
order: 7
description: "Como aprovar, rejeitar ou refinar etapas com approve, reject, refine, submit e como recuperar de falhas com retry e reset."
---

# 7. Aprovação, Reprovação e Recuperação de Erros

Durante um ciclo aberto, cada etapa passa por um loop transacional supervisionado: **gerar proposta → revisar (ou refinar) → aprovar ou rejeitar**.

---

## 7.1 Aprovando uma Etapa (`approve`)

Quando a proposta gerada pela etapa atual estiver correta:

```bash
# Aprova a etapa atual e gera a proposta da próxima etapa
mede-cli approve

# Aprova a etapa atual e ativa modo automático para todas as etapas restantes
mede-cli approve -a

# Aprova no modo guiado (sem chamar LLM externa; gera o prompt da próxima etapa)
mede-cli approve --guided
```

Se houver ChangeChunks pendentes na etapa atual, o `approve` consolida e grava as alterações aprovadas no arquivo de destino.

---

## 7.2 Reprovando / Pulando uma Etapa (`reject`)

```bash
# Rejeita a etapa atual
mede-cli reject

# Rejeita a etapa atual e todas as seguintes (use com cautela)
mede-cli reject -a

# Rejeita no modo guiado
mede-cli reject --guided
```

> **Comportamento especial da ATA (Etapa 2/12):** rejeitar a ATA (`GENERATE_MEETING`) **encerra e cancela o ciclo inteiro** com rollback automático, pois sem ata não há causalidade para ADR, ESM, LEG nem documentos vivos. Em todas as demais etapas (ADR, ESM, LEG, RF, etc.), o `reject` descarta a alteração daquela etapa, pula para a próxima e o ciclo continua.

---

## 7.3 Refinando uma Proposta (`refine`)

Se a proposta ficou incompleta ou precisa de ajustes antes de aprovar, você não precisa cancelar o ciclo — use `refine`:

```bash
mede-cli refine -p "Inclua na seção Resultado os detalhes da migração SQLite v3 e cite a ADR-004"

# Com arquivo adicional de contexto
mede-cli refine -p "Ajuste os requisitos conforme o anexo" -f especificacao-extra.md

# Em modo guiado
mede-cli refine --guided -p "Detalhe melhor os riscos"
```

---

## 7.4 Submetendo Propostas no Modo Guiado (`submit`)

Quando estiver operando sem API Key (`--guided`), você envia a resposta da LLM usando `submit`:

```bash
# Via arquivo
mede-cli submit -f resposta-fase.diff

# Via arquivo já aprovando e avançando para a próxima fase (-a)
mede-cli submit -f resposta-fase.diff -a

# Via stdin (pipe)
cat resposta.diff | mede-cli submit --stdin -a

# Inline
mede-cli submit -c "NO_CHANGES" -a
```

---

## 7.5 Deu Erro — E Agora? (`retry`, `reset`, `doctor`)

Falhas acontecem (timeout de rede, `HTTP 401`, diff malformado retornado pela LLM, rate limit). Veja como agir em cada cenário:

### Cenário A: Erro de rede / timeout / resposta inválida da LLM na fase atual

Use **`retry`** para reexecutar a chamada da etapa atual preservando o histórico e os anexos já carregados:

```bash
mede-cli retry

# Ou alternando para modo guiado caso a API esteja fora do ar
mede-cli retry --guided
```

### Cenário B: A conversa/proposta da fase atual ficou confusa ou corrompida

Use **`reset`** para limpar a proposta e os ChangeSets da **etapa atual** e voltar ao ponto inicial daquela fase (sem perder as etapas anteriores já aprovadas!):

```bash
mede-cli reset
```

### Cenário C: Erro `HTTP 401` (`invalid_api_key`) ou provedor incorreto

1. Verifique qual variável de ambiente e endpoint estão ativos:
   ```bash
   mede-cli llm
   mede-cli doctor --offline
   ```
2. Ajuste sua chave em `.env.mede` (ou troque o perfil em `mede.config.json` + `mede-cli config apply`).
3. Teste isoladamente antes de continuar o ciclo:
   ```bash
   mede-cli llm test -p "OK"
   ```
4. Retome a etapa com `mede-cli retry`.
