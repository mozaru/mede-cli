---
name: backend-auth-token-security
description: Use when implementing or reviewing authentication, login, password hashing, access tokens, refresh tokens, token rotation, logout, revocation, password reset, or session security in backend APIs.
---

# Skill: Backend Authentication, Token Security e Password Hashing

## Objetivo

Padronizar autenticação segura em backends com senha, access token, refresh token, revogação, rotação e proteção contra reutilização.

Esta skill é independente de linguagem, framework ou provedor de autenticação.

## Senhas

Senhas nunca devem ser armazenadas em texto puro.

O sistema deve usar algoritmo moderno e resistente a ataques de força bruta.

Algoritmos aceitáveis:

- Argon2id;
- bcrypt com custo adequado;
- scrypt com parâmetros adequados;
- PBKDF2 apenas quando exigido por compatibilidade ou plataforma, com parâmetros fortes.

Preferência padrão:

```text
Argon2id
```

O hash deve armazenar ou permitir recuperar:

- algoritmo;
- versão;
- parâmetros;
- salt;
- hash final.

A verificação deve usar comparação segura contra timing attacks quando aplicável.

## Login

O login deve:

- validar credenciais;
- verificar se o usuário existe;
- verificar se o usuário está ativo;
- verificar bloqueios;
- validar a senha usando o algoritmo configurado;
- gerar access token;
- gerar refresh token;
- armazenar somente o hash do refresh token;
- registrar auditoria quando aplicável.

## Access Token

O access token deve ter expiração curta.

Pode ser JWT ou outro formato assinado/verificável.

Deve conter somente claims necessárias.

Pode conter:

- identificador do usuário;
- identificador único do token;
- roles/perfis;
- permissões necessárias;
- dados mínimos para autorização.

Não pode conter:

- senha;
- hash de senha;
- refresh token;
- documentos sensíveis;
- dados pessoais desnecessários;
- segredos internos.

## Refresh Token

O refresh token deve ser opaco, aleatório e de alta entropia.

No banco, deve ser salvo apenas o hash do refresh token.

Campos recomendados:

- id;
- usuarioId;
- tokenHash;
- replacedByTokenHash;
- criadoEm;
- expiradoEm;
- usadoEm;
- revogadoEm;
- motivoRevogacao;
- userAgent;
- dispositivoId;
- criadoParaIp;
- ultimoUsoIp;
- comprometido;
- reutilizadoEm.

## Rotação de Refresh Token

A cada uso válido do refresh token:

- validar o token recebido;
- localizar pelo hash;
- verificar expiração;
- verificar revogação;
- marcar token anterior como usado ou substituído;
- gerar novo access token;
- gerar novo refresh token;
- armazenar hash do novo refresh token;
- vincular o token antigo ao novo token.

## Detecção de reutilização

Se um refresh token já usado, revogado ou substituído for utilizado novamente, o sistema deve tratar como possível comprometimento.

A resposta deve:

- negar a operação;
- marcar reutilização;
- revogar a família de tokens afetada;
- revogar sessões relacionadas quando necessário;
- registrar evento de segurança.

## Logout

Logout deve revogar o refresh token no backend.

Não basta remover o token no frontend.

O logout deve:

- identificar o refresh token;
- validar relação com o usuário ou sessão;
- revogar o token;
- invalidar sessão quando aplicável;
- remover cookies quando usados.

## Revogação

O sistema deve permitir revogação por:

- logout;
- troca de senha;
- bloqueio de usuário;
- suspeita de comprometimento;
- uso indevido;
- administração;
- expiração;
- reutilização detectada.

## Recuperação de senha

O fluxo de recuperação de senha deve usar token específico para reset.

O token de reset deve:

- ser opaco e aleatório;
- ter expiração curta;
- ser salvo apenas como hash;
- ser de uso único;
- ser revogado após uso;
- não autenticar o usuário diretamente;
- não ser confundido com refresh token.

## Endpoints mínimos recomendados

Quando houver autenticação própria, a API deve oferecer endpoints equivalentes a:

```text
POST /auth/login
POST /auth/refresh
POST /auth/logout
GET  /auth/me
POST /auth/forgot-password
POST /auth/reset-password
```

Os nomes podem variar conforme convenção do projeto, mas os fluxos precisam existir.

## Critérios de aceite

A autenticação está adequada quando:

- senhas não são salvas em texto puro;
- algoritmo de hash é moderno e parametrizado;
- access token tem expiração curta;
- refresh token é opaco;
- refresh token é salvo somente como hash;
- refresh token é rotativo;
- reutilização de refresh token é detectada;
- logout revoga token no backend;
- reset de senha usa token próprio e de uso único;
- claims sensíveis não são expostas;
- usuário bloqueado ou inativo não consegue autenticar;
- eventos críticos revogam tokens relacionados.
