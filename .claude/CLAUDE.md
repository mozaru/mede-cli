# Project Instructions

Before implementing, reviewing, or refactoring code, check whether one or more skills in `.claude/skills` apply.

Apply skills by task type:

- Backend architecture: use `backend-api-architecture`.
- Backend persistence, repositories, SQL, transactions or Unit of Work: use `backend-data-access-repository-uow`.
- Authentication, JWT, password hashing, refresh token, logout, revocation or password reset: use `backend-auth-token-security`.
- Backend folder organization, dependency injection, configuration, infrastructure or workers: use `backend-project-structure`.
- C# / ASP.NET Core / .NET APIs: also use `backend-dotnet-lts-api`.
- Frontend web app quality, design system, React stack or UI consistency: use `frontend-web-app-quality`.
- CRUD/list/register/admin screens: use `standard-crud-screen`.
- Screen/entity responsibility conflicts: use `entity-boundary-and-screen-responsibility`.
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

Do not treat these skills as optional style suggestions. Treat them as project quality rules unless the user explicitly overrides a rule for a specific reason.
