---
name: backend-data-access-repository-uow
description: Use when implementing or reviewing backend data access, repositories, persistence, database queries, transactions, Unit of Work, or repository boundaries in any backend language or framework.
---

# Skill: Backend Data Access com Repository e Unit of Work

## Objetivo

Padronizar o acesso a dados em backends usando separação entre regra de negócio e persistência.

Esta skill é independente de linguagem, framework, banco de dados, ORM ou driver.

## Regra principal

Somente a camada de repository ou data access pode conhecer banco de dados, comandos de persistência, queries, SQL, ORM, driver ou detalhes físicos da base.

## Repository

Cada entidade, agregado ou contexto de persistência relevante deve possuir uma abstração de repository.

O repository deve:

- encapsular consultas;
- encapsular comandos de escrita;
- usar parâmetros seguros;
- participar de transações quando necessário;
- retornar dados sem expor detalhes físicos do banco;
- receber contexto de cancelamento, timeout ou equivalente quando a plataforma oferecer esse recurso.

O repository não deve:

- conter regra de negócio;
- decidir fluxo de caso de uso;
- abrir transações de negócio por conta própria sem coordenação;
- acessar contexto HTTP diretamente;
- gerar resposta de API.

## Unit of Work

Quando uma operação envolver múltiplas escritas ou precisar de atomicidade, deve ser usado um padrão de Unit of Work, transaction manager ou mecanismo equivalente.

O Unit of Work deve:

- controlar a conexão, sessão ou contexto de persistência;
- iniciar transação;
- confirmar transação;
- desfazer transação;
- expor o contexto transacional para repositories;
- garantir descarte correto dos recursos.

## Coordenação transacional

A transação deve ser coordenada pela camada de service/application, não pela camada de API.

Fluxo esperado:

```text
Service inicia unidade transacional
Service executa regras e chama repositories
Repositories executam comandos usando a transação atual
Service confirma a transação
Em caso de erro, Service desfaz a transação
```

## Consultas

Consultas devem:

- usar parâmetros;
- evitar concatenação insegura;
- respeitar paginação quando retornarem listas;
- evitar retorno excessivo de dados;
- evitar expor dados sensíveis;
- usar índices e critérios de busca adequados quando aplicável.

## Escritas

Comandos de escrita devem:

- participar de transação quando necessário;
- registrar datas de criação/alteração quando o domínio exigir;
- respeitar auditoria quando existir;
- validar concorrência quando houver risco de conflito;
- não ignorar falhas de persistência.

## Cancelamento e timeout

Quando a linguagem ou framework oferecer suporte, operações de banco devem aceitar mecanismo de cancelamento, deadline ou timeout.

Exemplos genéricos:

- cancellation token;
- context;
- abort signal;
- timeout explícito;
- request scope.

## Proibições

É proibido:

- acessar banco diretamente da camada de API;
- acessar banco diretamente de DTOs, models ou entities;
- espalhar queries pelo sistema;
- duplicar SQL ou query complexa sem necessidade;
- concatenar parâmetros inseguros;
- ignorar transações em operações críticas;
- misturar regra de negócio dentro de repository.

## Critérios de aceite

A implementação está correta quando:

- todo acesso ao banco está isolado em repositories ou data access;
- services não possuem SQL ou query física;
- API não acessa banco diretamente;
- operações críticas usam Unit of Work ou equivalente;
- transações são coordenadas pela camada de service/application;
- queries usam parâmetros seguros;
- listas possuem paginação quando necessário;
- dados sensíveis não são retornados por padrão;
- recursos de banco são descartados corretamente.
