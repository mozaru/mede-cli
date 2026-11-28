---
name: stack-moderna
description: Definir versões em Docker, docker-compose e pipelines de CI/CD sempre nas releases mais modernas que já são estáveis — LTS ativo para runtimes (Node, Python, Java, .NET), última major estável ou LTS para bancos de dados, tags explícitas de imagem base, e últimas majors estáveis de actions, plugins e ferramentas. Use sempre que for escrever ou revisar Dockerfile, docker-compose, GitHub Actions, GitLab CI, Jenkinsfile, imagem base, matriz de build, versão de runtime, de banco ou de dependência de infraestrutura — inclusive quando a versão for apenas um detalhe dentro de outra tarefa.
---

# Versões modernas e estáveis em Docker e CI/CD

Duas falhas custam caro aqui: escrever a versão de memória (o modelo tem data de corte; o número sai desatualizado e ninguém revisa) e usar `latest` (o build para de ser reprodutível e quebra sozinho).

## Regra zero: verificar, nunca lembrar

Nunca escreva um número de versão a partir do que você acha que é atual. Consulte a fonte antes de escrever a linha.

| O que | Onde verificar |
|---|---|
| Node LTS | `https://nodejs.org/dist/index.json` (campo `lts`) |
| Ciclo de vida de qualquer produto | `https://endoflife.date/api/<produto>.json` — node, python, postgresql, mysql, redis, java, dotnet, ubuntu, kubernetes |
| Tags de imagem | Docker Hub / GHCR do repositório oficial |
| Actions e plugins | Releases do repositório no GitHub (`https://api.github.com/repos/<org>/<repo>/releases/latest`) |
| Pacotes | `https://registry.npmjs.org/<pkg>/latest`, `https://pypi.org/pypi/<pkg>/json` |

Se `bash` tiver rede liberada, use `curl`; caso contrário, use busca/fetch web. Não pule esta etapa por conveniência — se a verificação for impossível no momento, diga isso explicitamente e marque a versão como "a confirmar" em vez de inventar.

## O que "moderno e estável" significa por categoria

**Runtimes** — LTS ativo, nunca versão em Current/beta e nunca versão fora de suporte:
- Node: LTS ativo (linha par).
- Python: última estável já suportada pelas dependências do projeto; a mais nova costuma esperar a maturação de libs nativas.
- Java: LTS mais recente disponível na distribuição usada (Temurin/Corretto).
- .NET: LTS mais recente.
- Go/Rust: uma das duas últimas releases estáveis.

**Bancos e serviços de apoio** — última major estável; onde existir política de LTS, o LTS mais novo. Em base de dados existente, **nunca** suba a major sem plano de migração e teste de restore — proponha o upgrade, não o execute por conta própria.

**Imagens base** — sempre tag explícita `major.minor` com variante enxuta (`slim`, `alpine`, `-distroless`), nunca `latest` e nunca só `major`. Em produção, fixe também o digest (`imagem:22.11-slim@sha256:...`) e deixe o Renovate atualizar.

**Actions, plugins e ferramentas de pipeline** — última major estável de cada uma (`actions/checkout`, `actions/setup-node`, `docker/build-push-action`, `actions/cache`). Em repositório com requisito de segurança, fixe por SHA de commit com comentário indicando a versão.

## Dockerfile: o mínimo aceitável

- Multi-stage: estágio de build separado do runtime; a imagem final não carrega toolchain.
- Usuário não-root com UID fixo.
- `.dockerignore` cobrindo `.git`, `node_modules`, artefatos e segredos.
- Ordem de camadas: manifesto de dependências primeiro, código depois, para o cache funcionar.
- `HEALTHCHECK` quando o container expõe serviço.
- Labels OCI (`org.opencontainers.image.source`, `.version`, `.revision`).
- Sem segredo em `ARG`/`ENV` — use `--mount=type=secret` do BuildKit.
- Imagem final o menor possível; distroless quando não precisar de shell.

## Compose e pipeline

- `docker-compose.yml` sem a chave obsoleta `version:`, com healthcheck e `depends_on: condition: service_healthy` onde houver ordem de subida.
- Volumes nomeados para dados; nada de dado persistente em bind mount improvisado.
- No CI: `permissions` mínimas por job, `concurrency` com cancelamento de execuções antigas, cache de dependências, build multi-arquitetura via buildx quando houver alvo arm64, e varredura de vulnerabilidade (Trivy/Grype) na imagem publicada.
- Matriz de teste cobrindo as versões de runtime realmente suportadas — se o projeto promete Node LTS, teste no LTS.

## Manutenção contínua

Versão correta hoje envelhece sozinha. Configure **Renovate** (preferível) ou Dependabot cobrindo `docker`, `github-actions` e o gerenciador de pacotes do projeto, com agrupamento de patches e PR automático.

Documente a política em uma seção do README ou em ADR: quais versões, por quê, e **a data em que foram verificadas**. Sem a data, ninguém sabe se o número ainda vale.

## Anti-padrões

- `FROM node:latest`, `postgres:latest`, `ubuntu:latest`
- `actions/checkout@v3` quando já existe major mais nova estável
- Rodar como root porque "é só o container"
- Copiar o código inteiro antes de instalar dependências
- Subir a major do banco em ambiente existente sem migração testada
- Escrever a versão "de cabeça" e seguir em frente

## Checklist final

- [ ] Toda versão escrita foi verificada em fonte hoje
- [ ] Runtimes em LTS ativo; bancos na última estável/LTS
- [ ] Nenhum `latest`; tags explícitas e digest fixado em produção
- [ ] Actions e plugins nas últimas majors estáveis
- [ ] Dockerfile multi-stage, não-root, com `.dockerignore` e healthcheck
- [ ] CI com permissões mínimas, cache e varredura de vulnerabilidade
- [ ] Renovate/Dependabot ativo
- [ ] Política de versões documentada com a data da verificação
