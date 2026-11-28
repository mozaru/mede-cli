# Estratégias para a tool de consulta

A tool de consulta é o ponto do servidor MCP onde o agente chega mais perto do banco. As duas estratégias abaixo são defensáveis; a terceira, comum e tentadora, não é.

---

## Estratégia A — Allowlist com guarda sintática

O servidor aceita apenas `SELECT` sobre **uma** tabela previamente autorizada para o perfil, com filtros parametrizados, e rejeita `JOIN`, `CTE`, subquery, `UNION`, funções de sistema e qualquer verbo que não seja `SELECT`. Para perfis não administrativos, o servidor injeta o filtro por usuário.

**A favor:** superfície pequena, auditoria trivial, nenhuma dependência de configuração do banco, testes de regressão simples de escrever.

**Contra:** o agente não cruza entidades. Perguntas legítimas como "quanto gastei por provedor no último trimestre" viram várias chamadas e agregação no cliente — ou simplesmente não são respondidas.

**Quando escolher:** primeira versão, ou quando o conjunto de perguntas úteis é previsível e pequeno.

### Regras da guarda

- Parse real, não regex sobre a string. Regex sobre SQL é derrotada por comentário, string literal e espaço em branco criativo.
- Lista de tabelas por perfil declarada **explicitamente** em código ou configuração versionada, nunca derivada do schema.
- Identidade, credenciais, tokens, OAuth e auditoria de segurança nunca entram na lista.
- Filtros vêm como parâmetros estruturados (`coluna`, `operador`, `valor`), não como fragmento de SQL enviado pelo agente.
- `LIMIT` sempre aplicado pelo servidor, com teto máximo.

---

## Estratégia B — Row Level Security com um papel de banco por perfil

Cada perfil tem um usuário PostgreSQL próprio, com `GRANT SELECT` apenas nas tabelas daquele perfil. As tabelas com dados pessoais recebem política RLS que compara a coluna de dono com um parâmetro de sessão. A aplicação abre a transação, executa `SET LOCAL app.user_id = ...` e só então roda a consulta.

**A favor:** o filtro por usuário passa a ser garantido **pelo banco**. Subquery, CTE, `UNION` e JOIN não contornam a política, porque ela é aplicada em cada leitura de cada tabela. Isso libera consulta elaborada com segurança real — que é justamente o que torna a tool útil.

**Contra:** mais peças a manter. Toda tabela nova precisa decidir explicitamente sua política; toda migration precisa manter os `GRANT`s coerentes; e é preciso garantir que a aplicação nunca se conecte com um papel que tenha `BYPASSRLS` ou seja dono das tabelas (dono ignora RLS por padrão, a menos que `FORCE ROW LEVEL SECURITY` seja aplicado).

**Quando escolher:** quando o valor da tool está em cruzar entidades, e o conjunto de perguntas não é previsível.

### Esqueleto

```sql
-- papel por perfil
CREATE ROLE mcp_viewer NOLOGIN;
GRANT SELECT ON tabela_permitida TO mcp_viewer;

-- política por dono
ALTER TABLE tabela_permitida ENABLE ROW LEVEL SECURITY;
ALTER TABLE tabela_permitida FORCE ROW LEVEL SECURITY;

CREATE POLICY p_dono ON tabela_permitida
  FOR SELECT TO mcp_viewer
  USING (user_id = current_setting('app.user_id')::bigint);
```

Na aplicação, dentro da transação da consulta:

```sql
SET LOCAL ROLE mcp_viewer;
SET LOCAL app.user_id = '42';
```

`SET LOCAL` é essencial: o valor morre com a transação e não vaza para a próxima requisição que reutilizar a conexão do pool.

### Cuidados

- Papel de conexão em modo somente leitura, com `default_transaction_read_only = on`.
- `statement_timeout` curto o suficiente para que uma consulta mal formada não segure conexão.
- Perfil administrativo é outro papel, com outras políticas — não é "sem política".
- Teste explicitamente que um usuário não enxerga linha de outro **através de JOIN e de subquery**, não apenas em `SELECT` direto.

---

## Estratégia C — SQL livre com filtro concatenado pela aplicação

O agente envia SQL arbitrário, e a aplicação anexa `AND user_id = N` antes de executar.

**Não use.** O filtro só protege a consulta externa. Uma subquery, uma CTE ou um `UNION` lê as outras linhas sem passar pela condição anexada, e o vazamento não gera erro nem entrada de log — o agente simplesmente recebe dados de outra pessoa e os apresenta com naturalidade.

O que torna essa estratégia perigosa não é o agente ser malicioso: é que um modelo tentando responder bem a uma pergunta legítima escreve exatamente o tipo de consulta que contorna o filtro.

---

## Comum às duas estratégias válidas

| Controle | Motivo |
|---|---|
| Papel somente leitura | Nenhuma tool de consulta precisa escrever |
| `statement_timeout` | Consulta cartesiana não pode segurar o banco |
| Limite de linhas | Resposta gigante estoura contexto e custo |
| Bloqueio de DDL/DML | `SELECT` é o único verbo pretendido |
| Schema filtrado por perfil | O que não aparece no schema não é pedido |
| Tabelas de identidade fora | Credencial não é dado de negócio |
| Log de consulta sem valores sensíveis | O log sobrevive à depuração |
