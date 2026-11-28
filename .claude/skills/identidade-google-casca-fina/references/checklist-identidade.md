# Checklist de identidade — verificação antes de liberar

## Configuração externa

- [ ] Client ID Web criado no Google Cloud Console.
- [ ] Authorized JavaScript Origins contém **todas** as origens: produção, desenvolvimento local (`http://localhost:PORTA`) e domínios alternativos.
- [ ] Authorized redirect URIs só é necessário se houver fluxo de redirect; o fluxo de ID token do GSI não usa.
- [ ] Domínio de envio verificado no Resend, com SPF e DKIM publicados no DNS.
- [ ] Se existe servidor de caixa postal próprio no mesmo domínio: transacional isolado em subdomínio.

## Variáveis no ambiente publicado

- [ ] `AUTH_GOOGLE_CLIENT_ID` presente no container e **idêntica** ao valor embutido no frontend buildado.
- [ ] `RESEND_API_KEY` e `RESEND_FROM` presentes e com a mesma grafia em compose, workflow e código.
- [ ] `APP_PUBLIC_URL` apontando para a URL pública real (links de confirmação e reset dependem dela).
- [ ] Nenhum segredo versionado: `.env` e `.env.prod` no `.gitignore`, e busca por padrões de chave no repositório rastreado sem resultados.
- [ ] Client secret do Google **não** publicado, se o fluxo é só ID token.

## Backend

- [ ] Validação do ID token por discovery OIDC, com cache de JWKS.
- [ ] `iss`, `aud`, `exp` e assinatura verificados.
- [ ] `email_verified` exigido.
- [ ] `MapInboundClaims = false` no handler do ID token do Google — e apenas nele.
- [ ] Conta vinculada pelo `sub`, não pelo e-mail.
- [ ] E-mail recebido no corpo da requisição nunca tratado como prova de identidade.
- [ ] Senha local com Argon2id, sem fallback para hash legado.
- [ ] Login local bloqueado sem e-mail confirmado; conta criada via Google entra confirmada.
- [ ] Tokens enviados por e-mail (confirmação e, se houver, reset) opacos, persistidos apenas como hash, com validade curta e uso único.
- [ ] Decisão explícita sobre existir ou não auto-atendimento de reset.
- [ ] Se não houver reset: colunas de reset nulas ou removidas, **nunca** com sentinela permissiva (token vazio + validade distante).
- [ ] Se não houver reset: caminho de recuperação definido (Google ou senha provisória com troca obrigatória e validade curta).
- [ ] Alteração de senha feita por administrador registrada em auditoria.
- [ ] Troca/reset de senha revoga refresh tokens ativos na mesma transação, sem transação aninhada.
- [ ] Busca de refresh token **sem** filtro `revoked_at IS NULL`, para permitir detecção de reuso.
- [ ] `IEmailSender` na camada de serviços, implementação Resend na infraestrutura, implementação nula nos testes.
- [ ] Falha de envio de e-mail não aborta a operação de negócio.

## Frontend

- [ ] Script do GSI carregado uma única vez; callback atual em `ref`.
- [ ] Botão oficial renderizado pelo GSI, sem callback OAuth paralelo improvisado.
- [ ] Telas existentes e validadas: login, cadastro, confirmação de e-mail, definir senha após Google e — se o fluxo existir — esqueci a senha e redefinir senha.
- [ ] Chamadas de autenticação centralizadas em um único cliente HTTP, sem `fetch` avulso espalhado por página.

## Testes que valem a pena existir

| Teste | O que protege |
|---|---|
| ID token com `aud` de outro Client ID é rejeitado | Aceitar token emitido para outra aplicação |
| ID token expirado é rejeitado | Replay de credencial antiga |
| `email_verified` falso é rejeitado | Conta Google não verificada assumindo e-mail alheio |
| Corpo com e-mail e sem ID token não autentica | Autenticação por mera existência de e-mail |
| Token de e-mail é encontrado no banco apenas como hash | Vazamento por leitura do banco |
| Token expirado ou já usado é rejeitado | Reuso de link |
| Sem fluxo de reset: token vazio não autentica nem redefine nada | Sentinela permissiva virando credencial universal |
| Login local com e-mail não confirmado retorna erro | Conta não verificada operando o sistema |
| Troca de senha invalida refresh tokens anteriores | Sessão antiga sobrevivendo à troca |
| Reuso de refresh token revogado revoga a família | Roubo de refresh token |
| Provedor de e-mail indisponível não impede o cadastro | Acoplamento indevido a serviço externo |

## Sintomas e causas já observados

**`403 The given origin is not allowed`** — origem ausente no console do Google. Nenhuma alteração de código resolve; é configuração externa.

**`401` no login Google mesmo com Client IDs conferidos** — mapeamento de claims do .NET renomeando `sub` e `email`. Corrigir com `MapInboundClaims = false` no handler específico.

**`401` só em produção** — variável de ambiente ausente ou divergente na imagem publicada. Conferir o valor efetivo dentro do container antes de mexer no código.

**Aviso de inicialização múltipla do GSI** — componente reinicializando o script a cada montagem.

**E-mail não entregue** — domínio não verificado, SPF conflitante com servidor de caixa postal próprio, ou nome de variável divergente entre compose e código.
