---
title: "4. O Arquivo de Configuração (mede.config.json)"
order: 4
description: "Como criar, inspecionar e aplicar mede.config.json, estrutura completa de pastas, prefixos, provedores LLM e prioridade do .env.mede."
---

# 4. O Arquivo de Configuração (`mede.config.json`)

O arquivo `mede.config.json` fica na raiz do seu repositório e define onde os documentos vivem, o idioma da documentação, os prefixos dos artefatos históricos e (opcionalmente) a configuração de LLM para execução autônoma.

---

## 4.1 Criando e Atualizando a Configuração

### Criar o arquivo padrão

```bash
mede-cli config init
```

### Visualizar a configuração carregada

```bash
mede-cli config
```

### Aplicar alterações manuais ao banco local

Sempre que você editar `mede.config.json` manualmente (por exemplo, trocando o modelo de LLM ou o nome do projeto), execute:

```bash
mede-cli config apply
```

---

## 4.2 Estrutura Completa de `mede.config.json`

```json
{
  "language": "pt-BR",
  "docsRoot": "docs",
  "projectName": "MeuSistema",
  "clientName": "Empresa Cliente",
  "supplierName": "11Tech",
  "envFile": ".env.mede",
  "directories": {
    "meetingMinutes": "atas-de-reuniao",
    "architecturalDecisions": "decisoes-arquiteturais",
    "systemMaintenanceSpecifications": "especificacao-manutencao-sistema",
    "deliveryLog": "log-entregas"
  },
  "fileNames": {
    "initialUnderstanding": "entendimento-inicial.md",
    "readme": "readme.md",
    "currentState": "situacao-atual.md",
    "scopeAndVision": "visao-e-escopo.md",
    "functionalRequirements": "requisitos-funcionais.md",
    "nonFunctionalRequirements": "requisitos-nao-funcionais.md",
    "dataModel": "modelo-de-dados.md",
    "timeline": "cronograma.md"
  },
  "prefixes": {
    "meetingMinutes": "ata",
    "architecturalDecisions": "adr",
    "systemMaintenanceSpecifications": "esm",
    "deliveryLog": "leg"
  },
  "llm": {
    "provider": "openai",
    "model": "gpt-4o-mini",
    "endpoint": "https://api.openai.com/v1",
    "apiKeyEnv": "OPENAI_API_KEY",
    "temperature": 0.2,
    "maxTokens": 8192,
    "timeoutMs": 60000
  }
}
```

---

## 4.3 Elementos Importantes Explicados

- **`language`**: `"pt-BR"` ou `"en-US"`. Define o idioma dos templates e prompts das 12 fases.
- **`docsRoot`**: pasta raiz onde toda a documentação gerenciada pelo MEDE é armazenada (padrão: `"docs"`).
- **`directories` e `prefixes`**: mapeiam os **artefatos históricos** (imutáveis por ciclo). Com os padrões acima, o ciclo `004` gera `docs/atas-de-reuniao/ata-AAAAMMDD-004.md`, `adr-AAAAMMDD-004.md`, `esm-AAAAMMDD-004.md` e `leg-AAAAMMDD-004.md`.
- **`fileNames`**: mapeiam os **documentos vivos** (atualizados por diff e protegidos por snapshot durante o ciclo).
- **`envFile`**: caminho opcional de um arquivo `.env` específico do projeto.

---

## 4.4 Segurança de Credenciais e Prioridade do `.env.mede`

**Nunca coloque chaves de API em texto puro dentro de `mede.config.json`.** Use sempre o nome da variável em `apiKeyEnv` e armazene o segredo em `.env.mede` (adicionado ao `.gitignore`).

Ordem de prioridade de carregamento de variáveis de ambiente:
1. Variáveis já exportadas no sistema operacional
2. Flag `--env-file <caminho>` passada na linha de comando
3. Campo `"envFile"` definido em `mede.config.json`
4. Arquivo `.env.mede` na raiz do projeto
5. Arquivo `.env` na raiz do projeto

Para testar se a LLM configurada está respondendo corretamente:

```bash
mede-cli llm
mede-cli llm test -p "Responda apenas OK"
```
