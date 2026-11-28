# Esqueletos

Adapte nomes e versões; a estrutura é o que importa. Substitua `<LTS>` pela versão LTS vigente no momento da criação, e confirme antes de fixar.

---

## Dockerfile

```dockerfile
# ---------- 1. frontend ----------
FROM node:<LTS>-alpine AS frontend-build
WORKDIR /frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
ARG VITE_BUILD_ID
RUN VITE_BUILD_ID=${VITE_BUILD_ID:-$(date -u +%Y.%m%d.%H%M)} npm run build

# ---------- 2. backend ----------
FROM mcr.microsoft.com/dotnet/sdk:<LTS> AS backend-build
WORKDIR /src
# Propriedades compartilhadas ANTES do restore, senão TargetFramework vem vazio
COPY backend/Directory.Build.props backend/
COPY backend/src/App.Api/App.Api.csproj backend/src/App.Api/
WORKDIR /src/backend
RUN dotnet restore src/App.Api/App.Api.csproj
WORKDIR /src
COPY backend/ backend/
WORKDIR /src/backend
RUN dotnet publish src/App.Api/App.Api.csproj -c Release --no-restore -o /publish

# ---------- 3. final ----------
FROM mcr.microsoft.com/dotnet/aspnet:<LTS> AS final
WORKDIR /app
COPY --from=backend-build /publish ./
COPY --from=frontend-build /frontend/dist ./wwwroot
EXPOSE 8080
ENTRYPOINT ["dotnet", "App.Api.dll"]
```

O estágio final carrega **runtime**, não SDK. Se `dotnet build` funciona dentro do container publicado, o estágio está errado.

---

## docker-compose.yaml (produção)

```yaml
services:
  db:
    image: postgres:<estável>-alpine
    container_name: app-db
    restart: unless-stopped
    environment:
      POSTGRES_DB: ${POSTGRES_DB}
      POSTGRES_USER: ${POSTGRES_USER}
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD}
    volumes:
      - ./pgdata:/var/lib/postgresql/data
    healthcheck:
      # variáveis internas do container — pg_isready sem -U assume o usuário do sistema
      test: ["CMD-SHELL", "pg_isready -U $${POSTGRES_USER} -d $${POSTGRES_DB}"]
      interval: 10s
      timeout: 5s
      retries: 5
    networks: [interna]

  server:
    image: ${GHCR_IMAGE}:${IMAGE_TAG}
    container_name: app-server
    restart: unless-stopped
    depends_on:
      db:
        condition: service_healthy
    environment:
      ConnectionStrings__Default: ${CONNECTION_STRING}
      AUTH_GOOGLE_CLIENT_ID: ${AUTH_GOOGLE_CLIENT_ID}
      RESEND_API_KEY: ${RESEND_API_KEY}
      APP_PUBLIC_URL: ${APP_PUBLIC_URL}
    volumes:
      # sem isto, recriar o container invalida cookies e tokens já emitidos
      - ./data-protection-keys:/root/.aspnet/DataProtection-Keys
    # sem ports: o proxy alcança por DNS interno
    networks: [interna, proxy]

networks:
  interna:
  proxy:
    external: true
    name: proxy-nginx   # confirme com `docker network ls` no servidor
```

O Nginx aponta para `app-server:8080` pelo nome do container, não para porta do host.

---

## docker-compose-dev.yaml

```yaml
services:
  db:
    image: postgres:<estável>-alpine
    environment:
      POSTGRES_DB: appdev
      POSTGRES_USER: appdev
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD}
    ports:
      - "5432:5432"          # cliente SQL local
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U $${POSTGRES_USER} -d $${POSTGRES_DB}"]
      interval: 10s
      retries: 5

  server:
    build:
      context: .
      dockerfile: Dockerfile   # o MESMO artefato de produção
    depends_on:
      db:
        condition: service_healthy
    environment:
      ASPNETCORE_ENVIRONMENT: Development
      ConnectionStrings__Default: Host=db;Database=appdev;Username=appdev;Password=${POSTGRES_PASSWORD}
    ports:
      - "5000:8080"
```

Para hot reload, um segundo arquivo (ou perfil) pode trocar a imagem por um estágio de desenvolvimento com watch do backend e polling do bundler. Mantenha o caminho acima disponível: é ele que valida o artefato real antes do deploy.

---

## Configuração da aplicação

**Produção** — mesma origem, CORS vazio:

```json
{ "CorsOrigins": [] }
```

**Desenvolvimento** — apenas a origem do servidor de desenvolvimento do frontend:

```json
{ "CorsOrigins": ["http://localhost:3000"] }
```

Cuidado com a interpretação de lista vazia. Se o código traduz "sem origens configuradas" para "bloquear tudo", requisições de mesma origem podem ser barradas por engano. Lista vazia em produção significa **não há origem cruzada a permitir**, não "negar".

**Frontend** — fallback da URL da API vazio:

```ts
const baseUrl = import.meta.env.VITE_API_BASE_URL ?? "";
// caminhos começam com /api → requisição relativa à origem atual
```
