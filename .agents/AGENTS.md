# AGENTS.md

Este projeto usa instruções duráveis para Codex. Antes de implementar, revisar ou refatorar código, leia este arquivo e aplique as skills em `.agents/skills` conforme o tipo de tarefa.

## Como usar as skills

As skills estão em `.agents/skills/<nome>/SKILL.md`.

Aplique por tipo de tarefa:

- Backend architecture: use `.agents/skills/backend-api-architecture/SKILL.md`.
- Backend persistence, repositories, SQL, transactions or Unit of Work: use `.agents/skills/backend-data-access-repository-uow/SKILL.md`.
- Authentication, JWT, password hashing, refresh token, logout, revocation or password reset: use `.agents/skills/backend-auth-token-security/SKILL.md`.
- Backend folder organization, dependency injection, configuration, infrastructure or workers: use `.agents/skills/backend-project-structure/SKILL.md`.
- C# / ASP.NET Core / .NET APIs: also use `.agents/skills/backend-dotnet-lts-api/SKILL.md`.
- Frontend web app quality: use `.agents/skills/frontend-web-app-quality/SKILL.md`.
- CRUD/list/register/admin screens: use `.agents/skills/standard-crud-screen/SKILL.md`.
- Screen/entity responsibility conflicts: use `.agents/skills/entity-boundary-and-screen-responsibility/SKILL.md`.
- Arquitetura específica: use `.agents/skills/arquitetura-isomorfica/SKILL.md`.
- Qualidade, segurança e validação da entrega: use `.agents/skills/qualidade-software/SKILL.md`.
- Auditoria de código solicitada explicitamente: use `.agents/skills/auditor-codigo/SKILL.md`.
- Auditoria documental solicitada explicitamente: use `.agents/skills/auditor-documental/SKILL.md`.
- Operação ou encerramento de ciclo MEDE: use `.agents/skills/mede-cli/SKILL.md`; `mede-cycle` é apenas um alias.
- criar de aplicacoes web-staticas: use `.agents/skills/web-estatico/SKILL.md`
- criar de aplicacoes desktop ou console: use `.agents/skills/app-desktop-console/SKILL.md`
- alterar, validar ou criar ci/cd, workflow, actions com github: use `.agents/skills/stack-moderna/SKILL.md`
- alterar, validar ou criar dockerfile e docker-compose ou outros elementros de containers docker: use `.agents/skills/stack-moderna/SKILL.md`

When multiple skills apply, combine them. Do not ignore a more specific skill when a generic skill also applies.

## Regras gerais

- Não implemente atalhos que violem as skills.
- Controllers/handlers devem ser leves.
- Services/application layer concentram regras de negócio.
- Repositories/data access concentram persistência.
- DTOs, models e entities não devem ter lógica de infraestrutura.
- Telas de cadastro devem seguir o padrão administrativo definido.
- Uma tela deve ter uma entidade principal clara.
- Antes de concluir, valide a implementação contra os critérios de aceite das skills aplicáveis.

## Ordem de decisão

1. Identifique se a tarefa é backend, frontend, autenticação, dados, CRUD, estrutura, .NET, auditoria ou MEDE.
2. Leia as skills correspondentes em `.agents/skills`.
3. Aplique os critérios de aceite antes de alterar ou criar arquivos.
4. Se houver conflito entre uma skill genérica e uma específica, a específica prevalece sem violar a arquitetura geral.
