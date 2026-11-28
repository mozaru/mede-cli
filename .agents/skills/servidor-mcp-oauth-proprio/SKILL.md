---
name: servidor-mcp-oauth-proprio
description: Publicar um servidor MCP remoto sobre a própria aplicação, com authorization server OAuth 2.1 implementado no backend (sem Keycloak ou identity provider externo), tools anunciadas conforme o perfil do usuário autenticado, e tools de dados que devolvem o schema e executam consultas com isolamento por usuário. Cobre os endpoints obrigatórios de descoberta, registro dinâmico de cliente (DCR), Client ID Metadata Documents (CIMD), CORS dos endpoints públicos, autorização e token, além das falhas que travam a conexão com ChatGPT e Claude (500 por transação em consulta de leitura, 403 do middleware CSRF em requisição com Bearer, CORS bloqueando chamada do navegador do conector, aviso "CIMD indisponível", /.well-known/openid-configuration ausente, service worker de PWA sequestrando /oauth e /mcp, tools vazias por perfil, URL do conector apontando para a raiz, DCR recusando cliente MCP desconhecido com invalid_redirect_uri por allowlist de hosts). Use sempre que aparecer servidor MCP, conector personalizado, "expor minha API para o ChatGPT", OAuth 2.1, Dynamic Client Registration, CIMD, tools por perfil ou consulta de banco por agente — mesmo que o pedido mencione apenas "integrar com IA" sem citar MCP.
---

# Servidor MCP com OAuth próprio

## Princípio central

O servidor MCP é **mais um frontend**, no mesmo nível do portal React. Ele não implementa regra de negócio, não fala com repositório e não monta SQL: ele traduz `tools/call` em chamada aos **mesmos services** que os controllers HTTP usam. Regra de negócio e controle de acesso vivem no service, uma vez só.

Se uma tool precisa de algo que o service não oferece, a resposta certa é estender o service — não abrir um atalho para o repositório dentro do MCP. Atalho no MCP significa uma segunda implementação da autorização, e duas implementações divergem.

Consequência direta: **o usuário vem sempre de `ICurrentUser`**, resolvido do token. Nenhuma tool aceita `userId` como parâmetro. Se um parâmetro de identificação do usuário existe na assinatura da tool, ele é um bug de segurança, não uma conveniência.

## Authorization server próprio

Keycloak resolve OAuth, mas custa um container, um realm, um backup, um tema e uma segunda fonte de verdade sobre quem é usuário. Quando o único consumidor OAuth é o servidor MCP, implementar o authorization server dentro do próprio backend é mais simples de operar e elimina a sincronização de identidades.

Se a documentação de arquitetura do projeto declarava Keycloak, **reconcilie o documento junto com a mudança**. Divergência entre `arquitetura.md` e o código é dívida que reaparece semanas depois como decisão já esquecida.

### Endpoints obrigatórios

| Endpoint | Papel |
|---|---|
| `/.well-known/oauth-protected-resource` | Aponta o recurso protegido para seu authorization server |
| `/.well-known/oauth-authorization-server` | Metadados: endpoints, grants, métodos PKCE suportados |
| `/oauth/register` | Dynamic Client Registration — clientes se registram sozinhos |
| `/oauth/authorize` | Login explícito + tela de consentimento, Authorization Code + PKCE |
| `/oauth/token` | Troca de code por access/refresh token |
| `/mcp` | Endpoint MCP propriamente dito (Streamable HTTP) |

O cliente (ChatGPT, Claude) descobre tudo a partir da URL do conector. **A URL do conector é `https://dominio/mcp`**, não a raiz do domínio: apontar para a raiz faz a descoberta falhar silenciosamente, e o sintoma é "conector conectado, nenhuma tool disponível".

Dynamic Client Registration não é opcional na prática — os clientes remotos se registram sozinhos e não há tela para colar client id/secret no fluxo padrão.

### DCR aberto: validar a forma do redirect_uri, não o host

O DCR existe para que clientes **nunca vistos antes** se registrem. Exigir que o host do `redirect_uri` esteja numa allowlist (claude.ai, chatgpt.com...) torna o DCR inútil para qualquer outro cliente MCP — um agente self-hosted, uma IDE, um CLI — e vira uma lista infinita de domínios. O sintoma é `400 invalid_redirect_uri` no registro, com mensagem do tipo "host não é confiável".

No `/oauth/register`, valide a **forma**:

- aceitar qualquer `https://`;
- aceitar `http://` apenas em loopback (`localhost`, `127.0.0.1`, `[::1]`), em qualquer ambiente — é o padrão de clientes nativos/CLI (RFC 8252);
- rejeitar com `invalid_redirect_uri` e motivo explícito: URI relativa, fragment (`#`), credenciais embutidas (`user:pass@`), `http` em host público, `javascript:`, `data:` e esquemas customizados.

A segurança real está depois do registro, e é inegociável:

- **match exato** do `redirect_uri` no `/oauth/authorize` e no `/oauth/token` contra o registrado;
- **PKCE S256** obrigatório;
- **consentimento explícito que mostra o destino**. O `client_name` é autodeclarado — qualquer um registra um client chamado "Claude" com callback no próprio domínio e manda o link de autorização para uma vítima (phishing de consentimento). A tela precisa exibir em destaque o **host do `redirect_uri`** para onde o code será enviado.

A lista de hosts conhecidos continua útil, mas como **selo**, não como bloqueio: o endpoint que alimenta a tela de consentimento recebe o `redirect_uri`, confere que está registrado para o client e devolve `redirectHost` + `verified`. Host na lista → "conector verificado"; fora dela → aviso de "não verificado, só autorize se reconhece esse endereço e iniciou esta conexão".

### CIMD — client_id como URL, sem DCR prévio

Client ID Metadata Documents (CIMD) é a alternativa mais nova ao DCR: em vez de `POST /oauth/register` antes de tudo, o cliente manda direto em `/oauth/authorize` um `client_id` que é a **própria URL https** de um documento JSON (`{client_id, client_name, redirect_uris}`) hospedado no domínio do cliente. O servidor busca esse documento sob demanda, valida e cadastra na primeira vez; nas próximas, o `client_id` (a própria URL) já está em cache no banco.

ChatGPT sonda isso e, se a descoberta não anunciar `client_id_metadata_document_supported: true`, mostra um aviso tipo *"O CIMD está indisponível porque o servidor não informou suporte a CIMD"* — não bloqueia a conexão (cai pro DCR normal), mas fica sujo. Pra ficar limpo:

- Anunciar `client_id_metadata_document_supported: true` em `/.well-known/oauth-authorization-server`.
- Ao resolver `client_id`: se não é um ID já conhecido e é uma URL `https://` absoluta com path (não a raiz), buscar o documento — **sem seguir redirect** e **conectando só a IP público** (bloquear loopback/RFC1918/link-local), porque o servidor está buscando uma URL que o chamador escolheu (SSRF).
- Validar que o `client_id` dentro do documento baixado é **idêntico** à URL solicitada, e que `client_name`/`redirect_uris` estão presentes e bem formados.
- Sem allowlist de host aqui, assim como no DCR: a proteção do CIMD é a busca SSRF-safe, e a do usuário é o mesmo consentimento que mostra o host de destino.

### CORS dos endpoints públicos

`.well-known/*`, `/oauth/*` e `/mcp` são chamados **do navegador**, a partir da origem do conector (`chat.openai.com`, `claude.ai`), não da origem do próprio portal. Se a política de CORS do projeto só libera a origem do portal (comum quando ela já existe pra separar o front em dev do backend), essas chamadas cross-origin são bloqueadas silenciosamente — o servidor responde certo (confirmável via curl/`fetch` direto), mas o navegador descarta a resposta antes do JS do conector conseguir ler, e o sintoma vira exatamente o mesmo aviso genérico de "servidor não suporta X". Como esses endpoints não usam cookie (Bearer/PKCE, sem estado ambiente), liberar `AllowAnyOrigin` sem `AllowCredentials` neles é seguro — só a política do portal (com cookie/credentials) precisa ficar restrita.

### /.well-known/openid-configuration como alias

Mesmo um authorization server só-OAuth (sem `id_token`, sem OpenID Connect de verdade) deve responder em `/.well-known/openid-configuration` com o mesmo documento de `/.well-known/oauth-authorization-server`. Alguns clientes MCP sondam só o caminho estilo OIDC; sem uma rota própria ali, o fallback de SPA (`MapFallbackToFile` ou equivalente) devolve o HTML do shell com `200`, e o cliente conclui "sem suporte" a partir de um JSON que nunca existiu.

### Autorização exige login explícito

`/oauth/authorize` deve **sempre** redirecionar para a tela de login com contexto explícito (por exemplo `?oauth=mcp`), encerrando a sessão anterior antes de permitir a escolha da conta. Sem isso, uma instalação do conector herda automaticamente a sessão do administrador que por acaso estava logado no navegador — e o agente passa a operar com privilégios que ninguém concedeu conscientemente.

Nesse fluxo, "manter-me conectado" fica indisponível e é forçado para falso.

### Claims no token

Emita no access token **todas** as formas pelas quais o sistema reconhece privilégio. Se o código verifica `is_admin` em um lugar e `role == "Admin"` em outro, o token precisa carregar os dois — caso contrário o administrador autenticado via OAuth é tratado como usuário comum e recebe uma lista de tools mutilada, sem erro visível em lugar nenhum.

## Tools por perfil

Anuncie em `tools/list` apenas o que o perfil autenticado pode executar, e execute em `tools/call` sempre pelo service, que aplica a autorização de novo. Filtrar apenas no anúncio é segurança de fachada.

Três faixas costumam bastar:

1. **Tools de dados** — schema e consulta, disponíveis a qualquer usuário autenticado, com isolamento por usuário.
2. **Tools de negócio do próprio usuário** — o que corresponde às rotas autenticadas comuns: os próprios registros, filtrados pelo service com base em `ICurrentUser`.
3. **Tools administrativas** — paridade com as rotas `AdminOnly`, invisíveis para não administradores.

Fora do MCP, sempre: **autenticação, senhas, tokens, fluxos OAuth e identidades externas**. Um agente não precisa gerenciar credenciais, e expor isso transforma um token de leitura em escalada de privilégio.

Se todas as tools registradas exigem um perfil que o usuário não tem, o servidor devolve `tools: []` corretamente — e o cliente exibe "nenhuma tool disponível", que parece falha de conexão. Antes de investigar transporte, **confira o perfil da conta que autorizou**.

Depois de alterar a lista de tools, o cliente precisa de `Scan Tools`/Refresh (às vezes recriação do conector) para enxergar a mudança. A lista fica em cache.

## Tools de dados

Duas tools cobrem a maior parte do uso analítico:

**`consultar_schema_banco`** — devolve as tabelas e colunas que o perfil pode ler. O schema é filtrado, não integral: tabelas de identidade, credenciais, tokens e OAuth ficam de fora da resposta, sempre.

**`executar_consulta_sql`** — executa consulta de leitura sobre as tabelas autorizadas, com filtros parametrizados, e o servidor **injeta o filtro por usuário** para perfis não administrativos.

O ponto delicado é quanto de SQL permitir. Há duas estratégias, com trocas diferentes — leia `references/estrategias-consulta.md` antes de escolher. Em resumo:

- **Allowlist com guarda sintática** (SELECT simples, uma tabela autorizada, sem JOIN/CTE/subquery): simples de auditar, mas o agente não consegue cruzar entidades, e a utilidade fica limitada.
- **Row Level Security no PostgreSQL, um papel de banco por perfil**: permite JOIN e consulta elaborada com segurança real, porque o filtro por usuário passa a ser do banco, não de um injetor de string. Exige mais infraestrutura de banco e disciplina nas migrations.

O que **não** funciona é permitir SQL livre com filtro por usuário concatenado pela aplicação: subquery, CTE e `UNION` contornam o filtro, e o vazamento é silencioso.

Independentemente da estratégia, valem sempre: papel de banco somente leitura, `statement_timeout`, limite de linhas retornadas, bloqueio de DDL/DML e nenhum acesso a catálogos além do que a tool de schema já expõe.

## Falhas conhecidas

Estas custaram dias de depuração porque o sintoma aparece longe da causa e o cliente MCP mostra apenas um erro genérico.

| Sintoma | Causa | Correção |
|---|---|---|
| `500` no webview durante a autorização | Consulta de leitura exigindo transação inexistente (Unit of Work) | Leituras OAuth — clientes, authorization codes, refresh tokens — executam sem transação; só as escritas abrem transação |
| `/oauth/token` retorna `400` sem detalhe | Log não distingue code expirado, redirect URI divergente e verifier PKCE inválido | Registrar a **razão** da rejeição, sem registrar code, verifier ou token |
| OAuth conclui com `200`, mas o MCP responde `403` | Middleware CSRF exigindo token em requisição com `Authorization: Bearer` | Dispensar CSRF quando a autenticação é por Bearer; bearer não é enviado automaticamente pelo navegador, logo não tem o vetor que o CSRF mitiga |
| Webview abre uma tela qualquer do sistema em vez do consentimento | Service worker do PWA respondendo o shell cacheado no fallback de navegação | Excluir `/oauth`, `/mcp` e `/.well-known` do fallback do Workbox |
| Webview usa versão antiga da aplicação | PWA sem atualização automática | `autoUpdate` no plugin PWA; forçar nova revisão do service worker |
| Conector conecta, mas não lista tools | URL apontando para a raiz, ou perfil sem tools | Usar `/mcp` na URL; conferir o perfil da conta; acionar `Scan Tools` |
| Administrador recebe tools de usuário comum | Token sem a claim que aquele trecho de código verifica | Emitir `is_admin` **e** `role` no token |
| Instalação do conector herda sessão do admin | `/oauth/authorize` reaproveitando cookie do portal | Forçar login explícito e encerrar sessão anterior |
| ChatGPT mostra "CIMD indisponível" (conector funciona mesmo assim) | Descoberta não anuncia `client_id_metadata_document_supported: true`, ou `client_id` em URL não é resolvido | Implementar resolução CIMD (busca SSRF-safe do documento) e anunciar o campo na descoberta |
| Conector não conecta, mas `curl` no mesmo endpoint funciona normal | CORS: `.well-known/*`/`/oauth/*`/`/mcp` só liberam a origem do portal; o navegador do conector descarta a resposta | Policy CORS própria (`AllowAnyOrigin`, sem credentials) só nesses endpoints públicos |
| Cliente MCP relata falta de suporte a OIDC mesmo sem usar `id_token` | `/.well-known/openid-configuration` não tem rota própria e cai no fallback SPA (HTML 200) | Servir o mesmo documento de `oauth-authorization-server` também nesse caminho |
| Cliente MCP desconhecido (agente self-hosted, IDE, CLI) falha no registro com `400 invalid_redirect_uri` "host não é confiável"; ChatGPT e Claude funcionam | DCR restrito a allowlist de hosts | Validar só a forma do `redirect_uri` (https ou loopback http); allowlist vira selo "verificado" no consentimento |
| Registro falha com `invalid_redirect_uri` "deve usar https", mas o cliente é servido em HTTPS | O **cliente** está atrás de proxy reverso (Traefik/nginx/Cloudflare) que repassa em HTTP, e monta o callback a partir da requisição recebida — sai `http://` | Corrigir no cliente, não relaxar o servidor: configurar a URL pública dele (ex.: Hermes `HERMES_DASHBOARD_PUBLIC_URL=https://...`) ou fazê-lo confiar em `X-Forwarded-Proto` |
| Domínio abre site errado (de outro projeto na mesma VPS) depois de trocar infra de auth | `server_name` do vhost nginx com erro de digitação — cai no vhost default de outro app | Conferir `server_name` bate exatamente com o domínio esperado; validar com `curl -I` e o header de debug do proxy |

## Depuração

A ordem que economiza tempo:

1. **Existe `POST /mcp` no log?** Sem isso não houve `initialize` nem `tools/list` — o problema é de conexão/descoberta, não de tools. `docker compose logs server` resolve a pergunta em segundos.
2. **O OAuth concluiu?** Procure `200` em `/oauth/token`. Se concluiu e o MCP falha, o problema está no pipeline HTTP depois da autenticação (CSRF, roteamento, service worker), não no OAuth.
3. **Qual o trace id?** Correlacione a exceção pelo identificador da requisição em vez de adivinhar pelo horário.
4. **Qual o perfil da conta que autorizou?** Antes de suspeitar de transporte, verifique se a conta tem alguma tool visível.

Nunca registre em log authorization code, code verifier, token ou senha — nem durante depuração, porque o log de produção sobrevive à depuração.

## Checklist

`references/checklist-mcp.md` traz a verificação completa de publicação (proxy reverso, descoberta, isolamento de dados, testes de regressão que valem a pena existir).
