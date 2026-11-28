---
name: backend-api-architecture
description: Use when designing, reviewing, refactoring, or implementing backend APIs in any language. Enforces API/controller/handler -> service/application -> repository/data access architecture, with lightweight API layer, business rules in services, persistence isolated in repositories, and DTOs/models/entities without infrastructure logic.
---

# Skill: Backend API Architecture

## Objetivo

Todo backend deve seguir arquitetura em camadas, mantendo separação clara entre entrada HTTP/API, regra de negócio, acesso a dados, modelos de transporte e infraestrutura.

Esta skill é independente de linguagem, framework ou banco de dados.

## Fluxo arquitetural obrigatório

O fluxo padrão deve ser:

```text
API/Controller/Handler -> Service/Application Layer -> Repository/Data Access -> Database/External Storage
```

A API recebe a requisição, o service executa a regra de negócio, o repository acessa o banco e os models/DTOs transportam dados.

## Camada de API

A camada de API pode ser implementada como controllers, handlers, routes, endpoints ou equivalente do framework.

Pode:

- receber requisições;
- validar formato básico da entrada;
- aplicar autenticação/autorização declarativa;
- chamar services;
- converter resultado em resposta HTTP;
- retornar códigos HTTP adequados.

Não pode:

- conter regra de negócio;
- acessar banco diretamente;
- montar SQL, query ou comando de persistência;
- controlar transações diretamente;
- gerar tokens diretamente;
- fazer hash de senha;
- manipular detalhes internos de infraestrutura.

## Camada de Service / Application

A camada de service concentra regras de negócio e orquestração dos casos de uso.

Deve:

- validar regras da operação;
- coordenar repositories;
- coordenar transações;
- chamar serviços auxiliares;
- aplicar regras de autorização de negócio;
- decidir o fluxo do caso de uso;
- tratar conflitos de domínio;
- lançar erros de negócio padronizados.

Não deve:

- conter SQL;
- conhecer detalhes físicos do banco;
- abrir conexão diretamente;
- depender diretamente do protocolo HTTP;
- retornar estruturas específicas do framework web.

## Camada de Repository / Data Access

Repositories são a única camada que conhece detalhes de persistência.

Devem:

- executar consultas e comandos de banco;
- encapsular SQL, query builder, ORM ou driver nativo;
- receber contexto transacional quando necessário;
- retornar entidades, projeções ou tipos simples;
- esconder detalhes físicos da persistência.

Não devem:

- conter regra de negócio;
- decidir fluxo de caso de uso;
- gerar tokens;
- fazer hash de senha;
- validar política de autenticação;
- conhecer detalhes da camada HTTP.

## DTOs, Models e Entities

DTOs, input models, output models e entities devem ser estruturas simples de dados.

Podem:

- conter propriedades;
- representar entrada;
- representar saída;
- representar persistência;
- possuir validações declarativas simples, quando o framework exigir.

Não podem:

- conter regra de negócio complexa;
- acessar banco;
- chamar services;
- chamar repositories;
- executar efeitos colaterais;
- gerar tokens;
- fazer hash;
- abrir arquivos, conexões ou processos externos.

## Regras de dependência

As dependências devem seguir somente em uma direção:

```text
API -> Service -> Repository -> Infrastructure
```

É proibido:

- controller chamar repository diretamente;
- repository chamar service;
- model chamar service;
- entity chamar repository;
- camada de domínio depender do framework HTTP;
- regra de negócio depender de detalhes de banco.

## Tratamento de erro

Erros devem ser tratados de forma padronizada.

A API deve possuir mecanismo global para converter exceções ou erros de aplicação em respostas HTTP consistentes.

Devem existir padrões para:

- erro de validação;
- erro de autenticação;
- erro de autorização;
- entidade não encontrada;
- conflito de negócio;
- erro inesperado;
- indisponibilidade externa.

## Critérios de aceite

Uma API está aderente quando:

- a camada de API não possui regra de negócio relevante;
- a camada de API não possui SQL ou consulta de banco;
- services concentram os casos de uso;
- repositories concentram persistência;
- DTOs, models e entities não possuem lógica de negócio;
- a direção das dependências é respeitada;
- erros são tratados de forma padronizada;
- cada camada possui responsabilidade clara;
- não há acoplamento desnecessário ao framework fora da camada apropriada.
