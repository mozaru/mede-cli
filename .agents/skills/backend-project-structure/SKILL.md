---
name: backend-project-structure
description: Use when creating, organizing, reviewing, or refactoring backend project folders, dependency boundaries, application layers, infrastructure separation, workers, tests, configuration, and dependency injection structure.
---

# Skill: Backend Project Structure

## Objetivo

Padronizar a organização de projetos backend para manter separação de responsabilidade, legibilidade e previsibilidade.

Esta skill é independente de linguagem ou framework.

## Estrutura conceitual obrigatória

O projeto deve separar, no mínimo, os seguintes grupos:

```text
api/
application/
domain-or-entities/
data-or-repositories/
infrastructure/
config/
middlewares-or-pipeline/
workers-or-jobs/
tests/
```

Os nomes físicos podem variar conforme linguagem e framework, mas a separação conceitual deve ser preservada.

## Camada de API

Contém controllers, routes, handlers ou endpoints.

Responsável por:

- entrada HTTP;
- binding de request;
- resposta HTTP;
- autenticação/autorização declarativa;
- chamada da camada de application/service.

Não deve conter:

- SQL;
- regra de negócio;
- transação;
- hash de senha;
- geração direta de token;
- acesso direto a banco.

## Camada Application / Services

Contém casos de uso e regras de negócio.

Responsável por:

- orquestrar fluxos;
- validar regras;
- chamar repositories;
- coordenar transações;
- chamar serviços externos por abstrações;
- aplicar políticas de negócio.

## Camada Domain / Entities

Contém entidades, tipos de domínio, enums e contratos centrais.

Em projetos simples, entities podem ser estruturas anêmicas sem lógica.

Em projetos mais ricos, regras de domínio podem existir aqui, desde que não dependam de banco, HTTP ou infraestrutura.

## Camada Data / Repositories

Contém implementações de persistência.

Responsável por:

- banco de dados;
- queries;
- ORM;
- drivers;
- mapeamento físico;
- persistência.

## Camada Infrastructure

Contém integrações técnicas e serviços de infraestrutura.

Exemplos:

- envio de e-mail;
- storage;
- mensageria;
- autenticação técnica;
- criptografia;
- relógio do sistema;
- geração de arquivos;
- clientes HTTP externos;
- observabilidade.

## Configuração

Configurações devem ser centralizadas e tipadas quando a linguagem permitir.

Devem existir padrões para:

- banco de dados;
- autenticação;
- CORS;
- logs;
- observabilidade;
- filas;
- integrações externas;
- secrets.

Secrets não devem ficar hardcoded no código.

## Interfaces e abstrações

Toda dependência relevante deve possuir abstração.

Devem ter abstração:

- services;
- repositories;
- provedores de token;
- hash de senha;
- relógio;
- e-mail;
- storage;
- clientes externos;
- Unit of Work;
- contexto do usuário autenticado.

## Injeção de dependência

O projeto deve possuir mecanismo central para registrar dependências.

Pode ser:

- container nativo do framework;
- módulo de composição;
- factory;
- service provider;
- mecanismo equivalente.

O registro não deve ficar espalhado sem padrão.

## Workers e jobs

Processos assíncronos, jobs, filas ou workers devem ficar separados da API.

Workers podem reutilizar application services, mas não devem depender de controllers ou handlers HTTP.

## Testes

O projeto deve prever separação mínima para testes.

Recomendado:

```text
tests/
  unit/
  integration/
  contract/
```

Testes de regra de negócio devem mirar services ou domínio.

Testes de persistência devem ser integração.

Testes de API devem validar contrato HTTP.

## Critérios de aceite

A estrutura está correta quando:

- responsabilidades estão separadas por camada;
- API não acessa banco diretamente;
- regra de negócio fica em application/service ou domain;
- persistência fica em data/repositories;
- infraestrutura fica isolada;
- configurações são centralizadas;
- dependências são registradas em local previsível;
- workers não dependem da camada HTTP;
- testes estão organizados por tipo;
- não há mistura de responsabilidades em arquivos genéricos.
