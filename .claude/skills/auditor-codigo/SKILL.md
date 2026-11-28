---

name: auditor-codigo
description: Use only when the user explicitly requests a code, architecture, system, product, or complete audit.
-----------------------------------------------------------------------------------------------------------------

# Skill: Auditor de Código

Esta skill realiza auditoria técnica do código e da arquitetura do projeto.

## Ativação

Nunca executar automaticamente.

Executar somente quando o usuário solicitar explicitamente:

* `auditoria`;
* `auditoria do código`;
* `auditoria do sistema`;
* `auditoria do produto`;
* `auditoria completa`.

`auditoria completa` também deve ativar a skill `auditor-documental`.

## Procedimento

1. Consultar e aplicar:

* `../arquitetura-isomorfica/SKILL.md`;
* `../qualidade-software/SKILL.md`.

2. Avaliar:

* arquitetura, camadas e direção das dependências;
* correspondência entre módulos;
* qualidade e idiomatismo do código;
* compilação e análise estática;
* tratamento de erros;
* segurança e privacidade;
* secrets expostos;
* validação e sanitização de entradas;
* injeção de comandos, SQL e path traversal;
* autenticação e autorização, quando aplicável;
* timeouts e cancelamento de operações;
* testes automatizados;
* cobertura das áreas críticas;
* riscos de manutenção e performance.

3. Executar, quando disponíveis:

* build;
* testes;
* lint;
* análise estática;
* verificação de cobertura.

Não declarar que uma verificação foi executada sem evidência.

## Classificação

O resultado geral deve ser:

* **Aprovado**;
* **Aprovado com ressalvas**;
* **Reprovado**;
* **Inconclusivo**.

Problemas críticos de segurança, perda de dados, secrets, falhas de autorização ou violações arquiteturais graves devem ser classificados como bloqueadores.

## Relatório

Gerar exatamente esta estrutura:

```markdown
# Relatório de Auditoria Técnica — Código e Arquitetura

## 1. Resumo Executivo
[Classificação geral, principais riscos e recomendação de aceite.]

## 2. Escopo Avaliado
[Arquivos, diretórios, módulos, commits e branches analisados.]

## 3. Bloqueadores Encontrados
[Problemas que impedem o aceite. Informar "Nenhum" quando não houver.]

## 4. Avaliação por Pilar
- **Arquitetura e dependências**: Nota e justificativa
- **Qualidade de código**: Nota e justificativa
- **Testes e cobertura**: Nota e justificativa
- **Segurança e privacidade**: Nota e justificativa

## 5. Evidências Técnicas
[Arquivos, linhas, trechos, comandos e resultados observados.]

## 6. Riscos
[Riscos técnicos, de segurança, performance e manutenção.]

## 7. Recomendações
[Correções obrigatórias e melhorias recomendadas.]
```

## Regras

* fundamentar cada problema com evidência;
* informar arquivo e linha quando possível;
* separar bloqueadores de melhorias;
* não inventar cobertura, execução ou resultados;
* registrar limitações da auditoria;
* priorizar recomendações por criticidade;
* não alterar o código durante a auditoria, salvo solicitação explícita.
