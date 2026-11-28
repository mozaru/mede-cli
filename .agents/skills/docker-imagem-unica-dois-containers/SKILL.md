---
name: docker-imagem-unica-dois-containers
description: Empacotar e publicar uma aplicação web em dois containers — banco de dados e aplicação — onde uma única imagem multi-stage compila o frontend, compila o backend e serve API, servidor MCP e frontend estático na mesma origem, com `docker-compose.yaml` para produção e `docker-compose-dev.yaml` para desenvolvimento. Cobre a ordem correta do pipeline de arquivos estáticos e fallback SPA, rede externa do proxy reverso, healthchecks, persistência de chaves e volumes, publicação em registry, e a política de versões (LTS quando existir, última estável quando não houver). Use sempre que aparecer Dockerfile, docker compose, containerização, multi-stage build, deploy em VPS, proxy reverso, imagem de produção, ambiente de desenvolvimento com hot reload ou escolha de versão de runtime/banco — inclusive quando o pedido for só "subir isso no servidor".
---

# Imagem única, dois containers

## Princípio central

Dois containers: **banco** e **aplicação**. A imagem da aplicação é construída em três estágios e o artefato final é o backend publicado, servindo três coisas na **mesma origem**:

```
https://dominio/          → frontend (arquivos estáticos em wwwroot)
https://dominio/api/...   → API REST
https://dominio/mcp       → servidor MCP
```

Mesma origem tem consequências que economizam código: **CORS deixa de existir em produção** (a lista de origens fica vazia), **não há proxy reverso interno** (YARP e equivalentes saem do projeto), e o frontend chama a API por caminho relativo, sem precisar saber a URL do backend.

Um terceiro container só para servir estáticos é peso morto: o backend já tem servidor HTTP, e separá-los reintroduz CORS e um segundo ponto de deploy que pode ficar fora de sincronia com o primeiro.

## Dockerfile

Três estágios, nesta ordem:

1. **`frontend-build`** — imagem Node LTS Alpine, `npm ci`, `npm run build`. Gera `dist/`.
2. **`backend-build`** — SDK do runtime, `restore`, `publish -c Release`. Gera `/publish`.
3. **`final`** — runtime enxuto (não o SDK), copia `/publish` e copia `dist/` para `wwwroot/`.

### Armadilhas de build

- **Copie os arquivos de propriedades compartilhadas antes do `restore`.** Se a solução usa `Directory.Build.props` para definir o framework alvo, e o estágio copia apenas o `.csproj`, o restore falha com `TargetFramework` vazio (`NETSDK1013`) — porque a herança se perdeu. Copie o arquivo de propriedades primeiro e execute restore/publish a partir do diretório que o contém.
- **Use `npm ci`, não `npm install`.** O lockfile é a fonte de verdade; `install` pode resolver versões diferentes das testadas.
- **Gere o identificador de build no estágio do frontend**, em UTC, e permita sobrescrever por variável. Rodapé com versão e build resolve metade das dúvidas de "essa correção subiu?" sem abrir log.
- **Estágio final não carrega SDK.** Se a imagem final tem compilador dentro, o estágio está errado.

## Pipeline HTTP da aplicação

A ordem importa mais do que parece:

```
UseDefaultFiles()          → index.html como documento padrão
UseStaticFiles()           → antes de Swagger e de qualquer middleware que capture rotas
... autenticação, autorização, controllers, health checks ...
MapFallbackToFile("index.html")   → por último
```

O fallback SPA é ganancioso: ele responde qualquer rota não casada. **Garanta que ele não capture `/api`, `/mcp`, `/oauth` e `/.well-known`** — senão o cliente MCP e o fluxo OAuth recebem HTML onde esperavam JSON, e o erro resultante não menciona roteamento em lugar nenhum.

Sintoma clássico de pipeline incompleto: o Dockerfile copia `dist/` corretamente, a aplicação sobe, e `GET /` responde `404`. Faltam `UseDefaultFiles`/`UseStaticFiles`.

No frontend, o fallback da URL da API deve ser **string vazia**, não `http://localhost:5000`. Como os caminhos já começam com `/api`, a requisição sai relativa à origem atual e funciona em qualquer domínio sem rebuild. Fallback absoluto local vaza para produção e quebra silenciosamente.

## Compose de produção

`docker-compose.yaml` descreve produção. Pontos que causaram retrabalho:

- **Imagem vinda do registry, parametrizada** (`${GHCR_IMAGE}:${IMAGE_TAG}`), não construída no servidor. O deploy puxa a tag exata do commit.
- **Rede externa do proxy reverso, com o nome real.** Confirme o nome no servidor (`docker network ls`) antes de escrever: `nginx-proxy` e `proxy-nginx` são nomes plausíveis e trocá-los faz o Nginx não encontrar o upstream.
- **Sem publicar portas no host.** O proxy alcança a aplicação por DNS interno do Docker (`nome-do-container:8080`). Porta exposta no host é superfície desnecessária.
- **Healthcheck do banco usando as variáveis internas do container.** `pg_isready` sem usuário assume o usuário do sistema — que em geral não existe no banco — e o healthcheck falha para sempre com o banco saudável.
- **Volume para os dados do banco** e **volume para as chaves de proteção de dados** da aplicação. Sem o segundo, recriar o container invalida tudo que foi assinado ou cifrado antes: cookies e tokens deixam de ser aceitos sem explicação.
- **Segredos só em `.env`**, fora do versionamento, com o arquivo listado no `.gitignore`. Mantenha nele apenas as chaves efetivamente consumidas — variável órfã herdada de outro projeto confunde quem for depurar meses depois.
- **Reset destrutivo é opt-in.** `down -v` apaga volumes; deixe isso atrás de uma variável explícita, nunca no caminho normal do script de deploy.

## Compose de desenvolvimento

`docker-compose-dev.yaml` constrói **o mesmo Dockerfile** da imagem de produção e expõe a aplicação em uma porta local. Isso é deliberado: validar localmente o artefato real elimina a classe de bug "funciona no dev, quebra no container".

Diferenças legítimas do dev:

- Porta publicada no host (`localhost:5000`).
- CORS liberado apenas para a origem do servidor de desenvolvimento do frontend.
- Hot reload quando fizer sentido: watch do backend e polling do bundler — polling é necessário porque notificação de sistema de arquivos não atravessa bem o limite do container em Windows e macOS.
- Banco com porta exposta, se você usa cliente SQL local.

O que **não** deve diferir: versão das imagens base, estrutura de rede lógica e as variáveis consumidas. Divergência aí só aparece no deploy.

## Política de versões

**LTS quando existir; última estável quando não houver LTS.** Concretamente:

| Componente | Regra |
|---|---|
| Runtime do backend | Versão LTS vigente |
| Node (estágio de build) | Versão LTS vigente, variante Alpine |
| PostgreSQL | Última estável — o projeto não depende de LTS aqui, e vale atualizar antes da primeira publicação, enquanto ainda não há dado de negócio |
| Imagem própria | Tag do commit no deploy; `latest` só como conveniência local |

**Fixe as tags das imagens base.** `latest` em base torna o build não reprodutível: a mesma árvore de código gera imagens diferentes em dias diferentes, e a regressão aparece sem nenhum commit correspondente.

Ao atualizar o runtime principal, espere ficar preso a pacotes que ainda não acompanharam. Registre por que cada pacote ficou para trás — "versão maior removeu a interface pública que usamos" é informação que o próximo leitor não deduz do número da versão.

## Publicação e registry

- **O namespace da imagem precisa existir e ser seu.** Publicar em organização sem permissão falha com negação de acesso; derivar o nome do próprio repositório evita o problema.
- **Não puxe imagem por SHA antes de garantir que ela foi publicada.** Workflow que roda em push e tenta puxar a imagem daquele commit falha com manifesto inexistente — a etapa de publicação ainda não terminou, ou nem existe.
- **Um workflow só.** Pipelines paralelos herdados (ci, publish, promote, staging) competem, e o que falha raramente é o que você está olhando.
- **Republique antes de reteste.** Boa parte das "correções que não funcionaram" é imagem antiga em execução.

## Diagnóstico

| Sintoma | Causa provável |
|---|---|
| `GET /` responde `404` com a aplicação de pé | Estáticos não servidos: faltam `UseDefaultFiles`/`UseStaticFiles` |
| `/mcp` ou `/oauth` devolvem HTML | Fallback SPA capturando a rota |
| Nginx não encontra o projeto | Container fora da rede externa, ou nome de rede errado |
| Banco "unhealthy" mas funcionando | Healthcheck usando usuário do host |
| Sessões caem a cada deploy | Chaves de proteção de dados sem volume |
| `NETSDK1013` no build | Propriedades compartilhadas não copiadas antes do restore |
| Frontend chamando `localhost:5000` em produção | Fallback absoluto da URL da API |
| Build reprodutível deixou de ser | Tag `latest` em imagem base |

Templates de Dockerfile e dos dois compose estão em `references/esqueletos.md`; a verificação de publicação está em `references/checklist-publicacao.md`.
