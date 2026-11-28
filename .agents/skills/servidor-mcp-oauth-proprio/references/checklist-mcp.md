# Checklist do servidor MCP

## Publicação e rede

- [ ] Servidor acessível pela internet pública em **HTTPS** — a conexão parte da infraestrutura do cliente MCP, não da máquina de quem configura.
- [ ] `server_name`/vhost do proxy bate **exatamente** com o domínio público — testar com `curl -I https://dominio/` e conferir header de debug do proxy (não presumir pelo `docker logs` do app: se o proxy erra o vhost, a requisição nem chega no container certo).
- [ ] Proxy reverso encaminhando `POST` sem bufferizar (`proxy_buffering off`), para não quebrar streaming.
- [ ] Container conectado à rede externa correta do proxy; upstreams por DNS Docker, sem expor portas no host.
- [ ] Chaves de DataProtection persistidas em volume, para que reiniciar o container não invalide o que foi assinado antes.
- [ ] Imagem republicada **antes** de repetir o teste — quase toda "correção que não funcionou" é imagem antiga em execução.

## Descoberta e OAuth

- [ ] `/.well-known/oauth-protected-resource`, `/.well-known/oauth-authorization-server` e `/.well-known/openid-configuration` (mesmo documento do anterior) respondendo JSON, não HTML do fallback SPA.
- [ ] `/oauth/register` aceitando Dynamic Client Registration de **qualquer** cliente: valida a forma do `redirect_uri` (https, ou http só em loopback; sem fragment, credenciais ou outros esquemas), nunca uma allowlist de hosts.
- [ ] `redirect_uri` com match exato no authorize e no token contra o registrado.
- [ ] `client_id` também aceito como URL https (CIMD): resolvido sob demanda com busca SSRF-safe (sem redirect, só IP público), `client_id_metadata_document_supported: true` anunciado na descoberta.
- [ ] CORS liberado (`AllowAnyOrigin`, sem credentials) em `.well-known/*`, `/oauth/*` e `/mcp` — são chamados da origem do conector (chat.openai.com, claude.ai), não da origem do portal.
- [ ] Authorization Code + PKCE; nenhum grant implícito.
- [ ] `/oauth/authorize` força login explícito, encerra sessão anterior e desabilita "manter-me conectado".
- [ ] Tela de consentimento exibindo o que está sendo concedido **e o host do `redirect_uri`** para onde o code vai, com selo "verificado" (host em lista conhecida) ou aviso "não verificado".
- [ ] Access token carrega **todas** as claims de privilégio verificadas pelo código (`is_admin` e `role`, se ambas forem usadas).
- [ ] Rejeição de grant registra a **razão** no log, sem registrar code, verifier ou token.
- [ ] Leituras OAuth executam sem transação; escritas abrem, confirmam ou desfazem transação.

## Pipeline HTTP

- [ ] Middleware CSRF dispensa requisições autenticadas por `Authorization: Bearer`.
- [ ] Middleware de usuário atual roda **depois** da autenticação.
- [ ] Service worker do PWA exclui `/oauth`, `/mcp` e `/.well-known` do fallback de navegação.
- [ ] PWA em atualização automática, para o webview não servir versão antiga.
- [ ] Fallback SPA (`MapFallbackToFile`) não captura as rotas acima.

## Superfície de tools

- [ ] URL do conector é `https://dominio/mcp`.
- [ ] `tools/list` filtra por perfil; `tools/call` reaplica a autorização no service.
- [ ] Nenhuma tool aceita `userId` como parâmetro — o usuário vem de `ICurrentUser`.
- [ ] Tools administrativas invisíveis para não administradores.
- [ ] Autenticação, senhas, tokens, OAuth e identidades externas fora do MCP.
- [ ] Exclusões confirmam impacto antes de executar.
- [ ] Propriedade validada no service antes de consultar, alterar ou excluir registro pessoal.

## Dados

- [ ] Tool de schema devolve apenas as tabelas do perfil.
- [ ] Tabelas de identidade, credenciais, tokens e OAuth nunca aparecem no schema.
- [ ] Estratégia de consulta escolhida e documentada (ver `estrategias-consulta.md`).
- [ ] Papel de banco somente leitura, `statement_timeout` e limite de linhas aplicados.
- [ ] Filtro por usuário garantido por RLS ou por guarda que rejeita JOIN/CTE/subquery — nunca por concatenação.

## Testes de regressão que valem a pena existir

| Teste | O que protege |
|---|---|
| Perfil comum não enxerga tools administrativas em `tools/list` | Vazamento de superfície |
| Chamada direta a tool administrativa com token comum é rejeitada | Filtro apenas no anúncio |
| Consulta de usuário comum retorna somente as próprias linhas | Isolamento de dados |
| Isolamento resiste a JOIN e a subquery | Contorno do filtro |
| Tabela proibida é rejeitada na consulta e ausente no schema | Exposição de identidade |
| Requisição com Bearer não exige token CSRF | O `403` clássico pós-OAuth |
| Requisição com cookie ainda exige CSRF | Regressão do middleware para o outro lado |
| Consulta OAuth de cliente funciona sem transação aberta | O `500` clássico na autorização |
| `/oauth/authorize` exige login mesmo com cookie válido | Herança de sessão do admin |
| Token emitido contém todas as claims de privilégio | Admin tratado como usuário comum |
| `client_id` de URL https desconhecida resolve e persiste via CIMD | Regressão do fluxo sem DCR prévio |
| `client_id` opaco desconhecido (não-URL) não tenta buscar CIMD | Evita SSRF/erro confuso pra client_id que nunca foi um documento |
| DCR com `redirect_uri` https em host desconhecido registra | Volta da allowlist que barra clientes MCP legítimos |
| DCR com http loopback (`localhost`, `127.0.0.1`, `[::1]`) registra | Clientes nativos/CLI |
| DCR rejeita http público, fragment, credenciais, `javascript:`, `data:`, esquema customizado e URI relativa | Abertura do DCR sem validação de forma |
| Info de consentimento devolve host e `verified`; `redirect_uri` não registrado é rejeitado | Consentimento mostrando destino falso |

## Depuração em produção

Ordem que economiza tempo:

1. Existe `POST /mcp` no log? Se não, o problema é descoberta/conexão, não tools.
2. `/oauth/token` retornou `200`? Se sim e o MCP falha, o problema é pós-autenticação.
3. Pegue o trace id da exceção e correlacione, em vez de estimar pelo horário.
4. Confira o perfil da conta que autorizou antes de suspeitar de transporte.
5. Confirme que a imagem em execução é a que contém a correção.

Depois de alterar a lista de tools, acione `Scan Tools`/Refresh no cliente — ou recrie o conector. A lista é cacheada.
