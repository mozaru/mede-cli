# Checklist de publicação

## Imagem

- [ ] Três estágios: frontend, backend, final.
- [ ] Estágio final usa runtime, não SDK.
- [ ] Propriedades compartilhadas (`Directory.Build.props` ou equivalente) copiadas antes do `restore`.
- [ ] `npm ci` com lockfile versionado.
- [ ] `dist/` copiado para `wwwroot/` no estágio final.
- [ ] Identificador de build gerado em UTC e exibido na interface.
- [ ] Tags das imagens base fixadas; nenhum `latest` em base.
- [ ] Versões conforme a política: LTS onde existir, última estável onde não houver.

## Aplicação

- [ ] `UseDefaultFiles` e `UseStaticFiles` presentes e antes de middlewares que capturam rota.
- [ ] `MapFallbackToFile` por último.
- [ ] Fallback SPA não captura `/api`, `/mcp`, `/oauth`, `/.well-known`.
- [ ] Nenhum proxy reverso interno remanescente (YARP ou equivalente removido do projeto e do arquivo de projeto).
- [ ] CORS vazio em produção; apenas a origem de desenvolvimento no ambiente de dev.
- [ ] Lista de origens vazia interpretada como "não há origem cruzada", não como "negar tudo".
- [ ] Fallback da URL da API no frontend é string vazia.

## Compose de produção

- [ ] Imagem vinda do registry, parametrizada por variável de imagem e tag.
- [ ] Nome da rede externa **confirmado no servidor** com `docker network ls`.
- [ ] Nenhuma porta da aplicação publicada no host.
- [ ] Healthcheck do banco usando as variáveis internas do container.
- [ ] `depends_on` com `condition: service_healthy`.
- [ ] Volume para dados do banco.
- [ ] Volume para as chaves de proteção de dados da aplicação.
- [ ] `.env` fora do versionamento e listado no `.gitignore`.
- [ ] `.env` contém apenas chaves efetivamente consumidas; nenhuma variável órfã herdada de outro projeto.
- [ ] `.env.sample` versionado, com nomes e sem valores.
- [ ] Reset destrutivo de volumes atrás de variável explícita, nunca no caminho normal.

## Compose de desenvolvimento

- [ ] Constrói o mesmo Dockerfile de produção.
- [ ] Porta publicada em `localhost`.
- [ ] Mesmas versões de imagem base que produção.
- [ ] Hot reload, se houver, com polling no bundler.

## Registry e deploy

- [ ] Namespace da imagem existe e a credencial tem permissão de escrita nele.
- [ ] Um único workflow de deploy; pipelines paralelos herdados removidos.
- [ ] Nenhuma etapa puxa imagem por SHA antes de a publicação daquele commit ter concluído.
- [ ] Script de deploy interrompe em qualquer erro, sem seguir para o próximo passo.
- [ ] Sequência remota: testar configuração do proxy → recarregar → puxar imagem → subir.
- [ ] Imagem republicada **antes** de repetir qualquer teste de correção.

## Verificações pós-deploy

| Verificação | Comando ou observação |
|---|---|
| Containers saudáveis | `docker compose ps` — healthcheck em `healthy`, não só `running` |
| Aplicação escutando | Log deve mostrar a porta interna, tipicamente `8080` |
| Raiz serve o frontend | `GET /` retorna HTML, não `404` |
| API responde | `GET /api/health` ou equivalente |
| Rotas não capturadas pelo SPA | `GET /.well-known/...` retorna JSON, não HTML |
| Proxy alcança o upstream | `docker exec nginx nginx -t` e resolução do nome do container |
| Variáveis chegaram | Conferir dentro do container, não no arquivo local |
| Versão em execução | Rodapé com versão e build — confirma que a imagem é a nova |

## Sintomas já observados

**`404` em `/` com a aplicação de pé** — estáticos copiados pelo Dockerfile mas não servidos pelo pipeline.

**`NETSDK1013: The TargetFramework value '' was not recognized`** — restore rodou sem o arquivo de propriedades compartilhadas.

**`manifest unknown` ao puxar por SHA** — workflow tentando consumir imagem que ainda não foi publicada.

**Negação de permissão ao publicar** — namespace de organização sem instalação/permissão; derivar do próprio repositório resolve.

**Nginx não encontra o projeto** — container fora da rede externa, ou nome da rede diferente do assumido.

**Banco marcado `unhealthy` funcionando normalmente** — `pg_isready` sem usuário, assumindo o usuário do sistema host.

**Sessões e tokens rejeitados após deploy** — chaves de proteção de dados perdidas na recriação do container.
