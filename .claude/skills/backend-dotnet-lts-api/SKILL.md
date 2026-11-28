---
name: backend-dotnet-lts-api
description: Use when implementing or reviewing C# ASP.NET Core backend APIs using the current .NET LTS version. Applies .NET-specific conventions for controllers, services, repositories, Dapper, UnitOfWork, dependency injection, options, JWT Bearer, middleware, Swagger, and CancellationToken.
---

# Skill: Backend .NET LTS API

## Objetivo

Padronizar a implementação de APIs backend usando C#, ASP.NET Core e a versão LTS vigente do .NET no momento de criação ou atualização do projeto.

Esta skill complementa as skills genéricas de backend e só deve ser aplicada quando o projeto for .NET/C#.

## Versão do .NET

Usar a versão LTS vigente do .NET.

Regras:

- não iniciar projeto novo em versão fora de suporte;
- preferir versões LTS para sistemas de produção;
- manter patch version atualizada;
- registrar exceção quando for necessário usar STS;
- planejar migração quando a LTS estiver próxima do fim de suporte.

## Estrutura recomendada

Estrutura base:

```text
Controllers/
Core/
  Auth/
  Config/
  Data/
  Observability/
DependencyInjection/
Entities/
Middlewares/
Models/
Repositories/
  interfaces/
Services/
  interfaces/
Utils/
Workers/
```

Projetos maiores podem separar em múltiplos projetos, desde que preservem as camadas.

## Controllers

Controllers devem herdar de `ControllerBase` ou seguir o padrão de Minimal APIs com handlers leves.

Controllers podem:

- receber requests;
- usar atributos HTTP;
- usar `[Authorize]`;
- usar `[AllowAnonymous]`;
- chamar services;
- retornar `ActionResult`;
- mapear erros conhecidos quando necessário.

Controllers não podem:

- conter SQL;
- acessar `DbConnection`;
- acessar repository diretamente;
- fazer hash de senha;
- gerar JWT diretamente;
- controlar transação;
- conter regra de negócio relevante.

## Services

Services devem ficar em:

```text
Services/
Services/interfaces/
```

Padrão:

```text
UsuariosService.cs
interfaces/IUsuariosService.cs
```

Services devem:

- implementar interface;
- conter regra de negócio;
- coordenar repositories;
- coordenar UnitOfWork;
- receber `CancellationToken`;
- não retornar tipos específicos de ASP.NET Core, como `IActionResult`.

## Repositories

Repositories devem ficar em:

```text
Repositories/
Repositories/interfaces/
```

Padrão:

```text
UsuarioRepository.cs
interfaces/IUsuarioRepository.cs
```

Repositories devem:

- implementar interface;
- concentrar SQL;
- usar Dapper quando o projeto adotar Dapper;
- usar `IUnitOfWork`;
- usar `CommandDefinition` quando houver `CancellationToken`;
- usar parâmetros;
- não conter regra de negócio.

## Dapper

Quando Dapper for adotado:

- SQL deve ficar somente em repositories;
- queries devem ser parametrizadas;
- comandos devem respeitar transação atual;
- métodos assíncronos devem receber `CancellationToken`;
- evitar `SELECT *`;
- retornar projeções adequadas ao caso de uso.

## UnitOfWork

O projeto deve possuir `IUnitOfWork` para controlar conexão e transação.

Responsabilidades:

- abrir conexão;
- iniciar transação;
- expor conexão atual;
- expor transação atual;
- confirmar;
- desfazer;
- descartar recursos.

Services coordenam transações.

Repositories apenas usam o contexto transacional disponível.

## Models, DTOs e Entities

Models e DTOs devem ficar em:

```text
Models/
```

Entities devem ficar em:

```text
Entities/
```

Eles devem ser simples.

Não devem:

- acessar banco;
- chamar services;
- conter SQL;
- gerar token;
- fazer hash;
- conter regra de negócio relevante.

## Autenticação JWT

Quando houver autenticação própria:

- usar JWT Bearer;
- configurar autenticação no pipeline;
- configurar autorização;
- usar access token com expiração curta;
- usar refresh token opaco;
- salvar apenas hash do refresh token;
- permitir revogação;
- detectar reutilização de refresh token.

## Hash de senha

Preferir Argon2id para hash de senha.

O serviço de hash deve possuir interface, por exemplo:

```text
IPasswordHasher
```

A implementação deve ficar em infraestrutura/core auth.

Não usar:

- MD5;
- SHA1;
- SHA256 puro;
- SHA512 puro;
- criptografia reversível para senha.

## Dependency Injection

Registros devem ficar centralizados em:

```text
DependencyInjection/
```

A aplicação deve registrar:

- services;
- repositories;
- UnitOfWork;
- DbConnectionFactory;
- PasswordHasher;
- TokenService;
- CurrentUser;
- options tipadas;
- middlewares;
- workers.

Quando usar registro por convenção:

- `UsuariosService` deve implementar `IUsuariosService`;
- `UsuarioRepository` deve implementar `IUsuarioRepository`;
- falhas de convenção devem gerar erro claro no startup.

## Configurações

Usar options tipadas.

Exemplos:

```text
JwtOptions
DatabaseOptions
CorsOptions
EmailOptions
```

Não espalhar strings mágicas pelo código.

Secrets devem vir de ambiente, secret manager, vault ou mecanismo equivalente.

## Middleware

O projeto deve possuir middleware global para tratamento de erros.

Recomendado:

- exception middleware;
- correlation id;
- logging estruturado;
- health checks;
- Swagger em ambiente permitido;
- CORS configurado explicitamente.

## Swagger

Quando exposto:

- deve documentar endpoints;
- deve configurar Bearer Authentication;
- não deve expor secrets;
- pode ser restrito por ambiente.

## CancellationToken

Operações assíncronas devem aceitar `CancellationToken`.

Obrigatório em:

- controllers;
- services;
- repositories;
- chamadas HTTP externas;
- comandos de banco;
- workers.

## Critérios de aceite

Uma API .NET está aderente quando:

- usa versão LTS vigente do .NET;
- controllers são leves;
- services concentram regra de negócio;
- repositories concentram SQL;
- nenhum controller acessa banco diretamente;
- nenhum service contém SQL;
- todo service relevante tem interface;
- todo repository tem interface;
- Dapper, quando usado, fica isolado em repositories;
- UnitOfWork controla transações;
- autenticação usa JWT Bearer quando aplicável;
- refresh token é opaco, rotativo e salvo somente como hash;
- senha usa Argon2id ou algoritmo aprovado;
- DI está centralizada;
- options são tipadas;
- middlewares transversais estão separados;
- `CancellationToken` é propagado;
- Swagger está configurado de forma segura.
