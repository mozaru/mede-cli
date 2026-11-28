---
name: identidade-google-casca-fina
description: Implementar autenticação com Google OIDC como prova de identidade externa ("casca fina"), mantendo no próprio sistema a conta, o perfil, as credenciais locais, os tokens de sessão e a autorização. Cobre cadastro, login, confirmação de e-mail, recuperação e troca de senha, envio transacional pelo Resend e as falhas clássicas de integração (401 por Client ID divergente, claims OIDC renomeadas pelo .NET, origem JavaScript não autorizada, GSI inicializado mais de uma vez). Use sempre que aparecer login social, "entrar com Google", Google Identity Services, ID token, cadastro/confirmação de e-mail, reset de senha ou provedor de e-mail transacional — mesmo que o pedido cite apenas "login" ou "autenticação" sem mencionar o Google explicitamente.
---

# Identidade Google como casca fina

## Princípio central

O Google prova **quem é a pessoa**. Ele não decide **o que ela pode fazer**, não guarda o perfil, não emite as credenciais de acesso ao sistema e não é caminho crítico depois do primeiro segundo do login.

A consequência prática é que o backend nunca repassa o token do Google adiante: valida, extrai as claims, resolve (ou cria) a conta local e emite **tokens próprios**. Todo o resto do sistema — API, portal, MCP — conhece apenas os tokens próprios. Isso mantém a autorização inteira sob controle da aplicação, permite login local sem Google e evita que uma indisponibilidade do provedor externo derrube quem já está autenticado.

Corolário que costuma ser violado por descuido: **a simples existência de um e-mail não é autenticação Google**. Receber `email=fulano@dominio.com` em um corpo de requisição não prova nada. Só o ID token assinado, validado por descoberta OIDC, autentica.

## Fluxo

```
Frontend (Google Identity Services)
   └─> ID token (JWT assinado pelo Google)
        └─> POST /api/auth/google  (backend)
             ├─ valida assinatura, iss, aud e exp por discovery OIDC
             ├─ exige email_verified
             ├─ resolve conta local pelo sub do Google
             ├─ cria a conta na primeira vez (e-mail já confirmado)
             └─> access token + refresh token PRÓPRIOS
```

Contas locais (sem Google) seguem o caminho paralelo: cadastro → confirmação de e-mail → login. **Login local é bloqueado enquanto o e-mail não for confirmado**; identidade Google entra já com e-mail confirmado, porque o próprio Google atesta isso em `email_verified`.

## Validação do ID token

Valide os cinco itens, sempre por discovery (`https://accounts.google.com/.well-known/openid-configuration`), nunca com chave fixa em código:

| Item | Regra |
|---|---|
| Assinatura | Contra as JWKS obtidas por discovery, com cache e rotação |
| `iss` | `accounts.google.com` ou `https://accounts.google.com` |
| `aud` | Igual ao Client ID configurado no backend |
| `exp` | Não expirado, com tolerância mínima de relógio |
| `email_verified` | Obrigatoriamente verdadeiro |

Vincule a conta pelo **`sub`**, nunca pelo e-mail. O `sub` é estável e imutável; e-mail muda, e em domínio Workspace pode ser reciclado para outra pessoa. Guarde o e-mail como atributo do perfil, não como chave de identidade.

### Armadilha do .NET: `MapInboundClaims`

O `JwtSecurityTokenHandler` do .NET, por padrão, renomeia as claims OIDC para URIs legadas de WS-Federation — `sub` vira `nameidentifier`, `email` vira a URI correspondente. O serviço que procura `sub`, `email`, `email_verified`, `name` e `picture` pelos nomes padrão simplesmente não os encontra e rejeita uma credencial perfeitamente válida, tipicamente com `401` inexplicável antes mesmo de criar o usuário.

Desative `MapInboundClaims` **apenas no handler usado para validar o ID token do Google**, não globalmente — o mapeamento pode estar sendo usado por outros caminhos de autenticação da aplicação.

## Frontend

- **Inicialize o Google Identity Services uma única vez.** Carregue o script uma vez, guarde a callback atual em `ref` e reutilize a inicialização global para o mesmo Client ID. Chamar `google.accounts.id.initialize()` a cada montagem de componente gera aviso e comportamento errático.
- **Use o botão oficial renderizado pelo GSI.** Não invente um callback OAuth adicional nem um fluxo redirect paralelo quando o que se quer é apenas o ID token.
- **O Client ID do frontend e o do backend têm que ser o mesmo valor.** Divergência (ou variável ausente no container) produz `401` na validação do `aud`, e o sintoma aparece longe da causa.
- **Cadastre todas as origens em Authorized JavaScript Origins** no Google Cloud Console: produção, `http://localhost:PORTA` de desenvolvimento e qualquer domínio alternativo. Sem isso o Google devolve `403 The given origin is not allowed`, que é erro de console, não de código — nenhuma alteração no sistema resolve.
- **Webview embutido pode ser recusado.** Google bloqueia navegadores embarcados por política. Se o login precisa acontecer dentro de um webview de terceiro (por exemplo, durante autorização OAuth de um conector MCP), preveja abrir o login em navegador externo.

## Credenciais locais

- Hash de senha com **Argon2id**. Nada de MD5/SHA sem KDF, nem fallback de verificação para hash legado depois da migração concluída — fallback esquecido é porta aberta.
- Depois do primeiro login por Google, ofereça uma tela de **definir senha local**, para que a conta não fique refém do provedor externo.
- Troca de senha (com a senha atual em mãos) é diferente de reset por e-mail: a primeira quase sempre é necessária, a segunda pode não ser — ver abaixo. Ambas **revogam os refresh tokens ativos na mesma transação** da alteração. Cuidado com transação aninhada: revogar tokens dentro de outra transação já aberta quebra em runtime.
- Na busca por refresh token, **não filtre por `revoked_at IS NULL`**. Recuperar o token revogado é justamente o que permite detectar reuso e reagir revogando a família inteira.

### Tokens de confirmação e reset

Vale para qualquer token enviado por e-mail: gere **opaco e aleatório**, envie o valor puro apenas no e-mail e persista **somente o hash**. Quem tiver leitura no banco não pode ser capaz de confirmar contas alheias nem redefinir senhas. Aplique validade curta e uso único, e invalide o token ao consumi-lo.

### Quando não há auto-atendimento de reset

Sistema cuja identidade principal é o Google frequentemente **não precisa** de "esqueci minha senha": quem perdeu o acesso entra pelo Google, e conta puramente local é exceção administrada.

Se essa é a decisão, tome-a por inteiro em vez de deixar o fluxo pela metade:

- **Não deixe colunas de reset preenchidas com sentinela permissiva.** O padrão perigoso é gravar token vazio com validade distante (`""` + `2099-12-31`) só para satisfazer `NOT NULL`. No dia em que alguém implementar a validação óbvia — token informado igual ao gravado, validade no futuro — todo usuário passa a ter um token válido por uma década. Prefira colunas nulas, ou remova-as enquanto não houver fluxo.
- **Defina o caminho de recuperação que de fato existe.** Normalmente é: login pelo Google, ou senha provisória emitida por administrador. Senha provisória exige troca obrigatória no primeiro login e validade curta — caso contrário vira senha permanente conhecida por duas pessoas.
- **Registre em auditoria toda alteração de senha feita por terceiro.** Administrador que redefine senha de usuário é ação sensível; sem registro, é indistinguível de comprometimento de conta.
- **Confirmação de e-mail continua valendo.** Ela é um fluxo separado do reset e permanece necessária para contas locais, com as mesmas regras de token acima.

## E-mail transacional (Resend)

Todo envio de e-mail passa pelo **Resend**.

- **Envio é efeito colateral, não regra de negócio.** Declare uma interface (`IEmailSender`) nos serviços e mantenha a implementação `Resend` na infraestrutura; testes usam implementação nula. O serviço de usuários não conhece HTTP nem provedor.
- **Falha de e-mail não derruba a operação.** Se o Resend estiver indisponível, criar usuário continua funcionando; o que falha é a notificação. Registre a falha e permita reenvio, em vez de estourar exceção no meio da inserção.
- **Domínio verificado com SPF e DKIM publicados.** Se o mesmo domínio já é usado por servidor de caixa postal próprio, separe: domínio principal para caixa postal, subdomínio dedicado para transacional. Isso evita conflito de SPF e isola reputação.
- **Padronize o nome das variáveis.** É comum aparecer `RESEND_API_KEY` em um lugar e `RESENDER_API` em outro; a divergência só se manifesta em produção, como e-mail que nunca chega.

## Configuração

Variáveis mínimas, todas por ambiente e nunca versionadas:

| Variável | Uso |
|---|---|
| `AUTH_GOOGLE_CLIENT_ID` | Client ID; **público**, pode ir para variável de repositório do CI |
| `RESEND_API_KEY` | Chave do Resend; segredo |
| `RESEND_FROM` | Remetente do domínio verificado |
| `APP_PUBLIC_URL` | Base dos links enviados por e-mail (confirmação e, se houver, reset) |

O **client secret do Google não é necessário** no fluxo de ID token do Google Identity Services. Não publique o que não é usado: segredo distribuído sem necessidade é só superfície de ataque adicional.

Verifique, ao publicar, que a variável chegou de fato ao container. Boa parte dos `401` de produção é variável ausente na imagem, não erro de lógica.

## Diagnóstico rápido

| Sintoma | Causa provável | Onde olhar |
|---|---|---|
| `403 The given origin is not allowed` | Origem não cadastrada | Google Cloud Console → Authorized JavaScript Origins |
| `401` no login Google, Client IDs "iguais" | Claims renomeadas pelo .NET | `MapInboundClaims` no handler do ID token |
| `401` persistente após deploy | Variável ausente/divergente no container | `Google__ClientId` / `AUTH_GOOGLE_CLIENT_ID` no ambiente publicado |
| Aviso de múltiplas inicializações do GSI | Componente reinicializa o script | Carregamento único + callback em `ref` |
| E-mail nunca chega | Domínio não verificado ou variável com outro nome | DNS (SPF/DKIM) e grafia das variáveis |
| Login Google falha dentro de webview | Política de navegador embarcado | Abrir login externamente |

## Checklist antes de liberar

Consulte `references/checklist-identidade.md` para a lista completa de verificação de produção e para os testes que valem a pena existir (validação de ID token com `aud` errado, token de reset persistido apenas como hash, bloqueio de login sem e-mail confirmado, revogação de refresh na troca de senha).
