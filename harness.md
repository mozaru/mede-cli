# Harness Genérico — Qualidade de Produto, Arquitetura e MEDE

Instruções obrigatórias para agentes de IA em projetos de software da 11Tech.

Este arquivo deve servir como base para `AGENTS.md`, `CLAUDE.md`, `GEMINI.md` ou `harness.md` do projeto.

O foco deste harness não é tecnologia específica. O foco é qualidade de produto, arquitetura sustentável, rastreabilidade, testes, lint, cobertura, segurança, documentação operacional e ciclos MEDE.

---

## 1. Princípio Central

Todo agente deve trabalhar como engenheiro responsável por qualidade de produto, não apenas como gerador de código.

Toda alteração deve preservar ou melhorar:

1. clareza da arquitetura;
2. qualidade funcional;
3. testabilidade;
4. cobertura de testes;
5. consistência de código;
6. segurança;
7. observabilidade;
8. rastreabilidade;
9. experiência do usuário;
10. capacidade de manutenção.

Não entregar código que apenas “funciona localmente” se ele piora arquitetura, remove validações, reduz segurança, quebra padrões ou elimina rastreabilidade.

---

## 2. Identidade do Projeto

Cada projeto deve preencher esta seção no arquivo específico do repositório.

```text
Produto:
Repositório:
Autor:
Empresa:
Domínio do produto:
Tipo de sistema:
Licença:
Ambiente alvo:
```

Regras:

* Não alterar nome, visão, domínio, licença, escopo de produto ou modelo de distribuição sem ordem explícita.
* Não introduzir decisões arquiteturais incompatíveis com a visão do produto.
* Quando houver conflito entre rapidez e qualidade estrutural, priorizar a menor entrega correta, não a entrega improvisada.

---

## 3. Qualidade de Produto

Toda implementação deve considerar produto final, não apenas tarefa isolada.

Antes de alterar, responder internamente:

1. Qual problema do usuário/produto esta alteração resolve?
2. Qual comportamento esperado deve ser preservado?
3. Que fluxo pode quebrar?
4. Como validar que a alteração ficou correta?
5. Que risco técnico foi introduzido?

Critérios mínimos:

* A funcionalidade deve ter comportamento previsível.
* Erros devem ser explícitos, rastreáveis e diagnosticáveis.
* O usuário não deve receber falhas silenciosas.
* Estados inválidos devem ser bloqueados na borda e no domínio quando aplicável.
* Mensagens de erro devem orientar correção sem vazar dados sensíveis.
* Mudanças visuais devem preservar usabilidade, responsividade e acessibilidade mínima.
* Não remover validações, mensagens, logs, testes ou regras existentes sem justificativa explícita.

---

## 4. Arquitetura

A arquitetura deve ser preservada como ativo do produto.

Regras obrigatórias:

* Entender a organização existente antes de criar arquivos ou camadas novas.
* Não misturar responsabilidades entre interface, aplicação, domínio, infraestrutura e persistência.
* Não duplicar regra de negócio em múltiplos lugares.
* Não acoplar UI diretamente a detalhes internos de banco, infraestrutura ou serviços externos.
* Não acoplar regras de domínio a frameworks sem necessidade.
* Não criar abstrações genéricas sem uso real.
* Não fazer refatoração ampla fora do escopo da tarefa.
* Não trocar padrão arquitetural existente sem decisão explícita.

Toda alteração arquitetural relevante deve ser registrada no `memory-stage-<NNN>.md` com:

```text
Decisão:
Contexto:
Alternativas avaliadas:
Alternativa escolhida:
Motivo:
Impactos:
Riscos:
Como validar:
```

---

## 5. Contratos e Compatibilidade

Contratos públicos são parte do produto.

Incluem:

* rotas/endpoints;
* payloads;
* eventos;
* mensagens;
* arquivos de configuração;
* schemas;
* comandos de CLI;
* formatos de exportação/importação;
* modelos persistidos;
* permissões;
* integrações externas.

Regras:

* Não alterar contrato público sem justificar impacto.
* Não remover campo, rota, comando ou comportamento existente sem plano de compatibilidade.
* Alterações incompatíveis devem ser explicitamente marcadas como breaking change.
* Quando houver migração de dados, criar script ou procedimento de migração.
* Preservar compatibilidade retroativa sempre que viável.

---

## 6. Testes

Nenhuma alteração de comportamento deve ser encerrada sem avaliação de testes.

Tipos de teste esperados conforme a natureza da mudança:

* **Unitários:** regras puras, validações, cálculos, parsers, formatadores, serviços isolados.
* **Integração:** persistência, APIs, autenticação/autorização, filas, arquivos, integrações locais.
* **Contrato:** payloads, schemas, comandos, formatos de entrada/saída.
* **E2E ou fluxo:** jornadas críticas do usuário.
* **Regressão:** bugs corrigidos devem ganhar teste que falharia antes da correção.
* **Smoke test:** validação mínima de inicialização/build/fluxo principal.

Regras obrigatórias:

* Bug corrigido sem teste de regressão exige justificativa no `memory-stage`.
* Nova regra de negócio deve ter teste automatizado sempre que tecnicamente possível.
* Não apagar ou enfraquecer teste para “fazer passar”.
* Não marcar teste como skip sem motivo registrado.
* Não afirmar que testou sem executar comando real.
* Se não conseguir executar testes, registrar o motivo exato.

---

## 7. Cobertura de Código

Cobertura é métrica de risco, não vaidade.

Regras:

* Antes de encerrar alteração relevante, tentar executar cobertura quando o projeto possuir comando configurado.
* Não reduzir cobertura sem justificativa.
* Priorizar cobertura em regras de negócio, validações, segurança, parsers, integrações críticas e cálculo.
* Cobertura de linhas não substitui teste de comportamento.
* Não criar teste superficial apenas para aumentar percentual.

Meta padrão recomendada quando o projeto não definir outra:

```text
Cobertura mínima global: 70%
Cobertura desejada em domínio/regras críticas: 85%+
Cobertura para bug corrigido: teste específico obrigatório quando viável
```

Cada projeto pode definir metas próprias em arquivo específico.

---

## 8. Lint, Formatação e Análise Estática

Código deve passar pelos validadores do projeto.

Regras:

* Executar formatador configurado antes de concluir alteração.
* Executar lint configurado antes de concluir alteração.
* Executar análise estática/typecheck quando existir.
* Não silenciar regra de lint sem justificativa.
* Não adicionar `any`, `dynamic`, casts inseguros, suppressions ou ignores sem motivo técnico registrado.
* Não introduzir warnings novos em build/lint.

Comandos devem ser descobertos nesta ordem:

1. scripts do `package.json`, `Makefile`, `Taskfile`, `justfile`, `.github/workflows`, `README.md` ou documentação do projeto;
2. comandos já usados no histórico do projeto;
3. convenção da stack somente se o projeto não explicitar comando.

Exemplos de categorias, não comandos obrigatórios universais:

```bash
format
lint
typecheck
test
coverage
build
```

Para projetos frontend com ESLint:

* `eslint` deve rodar sem erro.
* warnings devem ser tratados conforme política do projeto.
* não usar disable global.
* disables locais precisam explicar o motivo.

---

## 9. Build e Validação de Entrega

Antes de concluir alteração de código, tentar executar a menor sequência confiável de validação:

```text
format
lint/typecheck
unit tests
coverage, se configurado
build
smoke/integration/e2e, quando aplicável
```

A resposta final deve informar exatamente:

```text
Comando executado:
Resultado:
Falha, se houver:
Motivo de não execução, se não executou:
```

Nunca declarar sucesso presumido.

---

## 10. Segurança

Segurança não é etapa opcional.

Regras obrigatórias:

* Não vazar secrets, tokens, chaves, connection strings ou dados sensíveis em logs.
* Não commitar `.env` com valores reais.
* Não expor stack trace sensível ao usuário final.
* Sanitizar caminhos e entradas externas.
* Mitigar path traversal em qualquer manipulação de arquivo.
* Validar autorização em operações protegidas.
* Não confiar apenas no frontend para validação de permissão.
* Evitar comandos destrutivos sem validar diretório atual.
* Não executar processos externos não homologados.
* Usar arquivos temporários isolados.
* Não copiar blocos extensos de código autoral externo para dentro do projeto.

Se a alteração tocar autenticação, autorização, criptografia, permissões, upload, download, path, execução externa ou dados sensíveis, registrar risco e validação no `memory-stage`.

---

## 11. Observabilidade e Diagnóstico

Toda falha importante deve ser diagnosticável.

Regras:

* Erros devem carregar contexto suficiente para suporte técnico.
* Logs devem ser úteis, mas sem dados sensíveis.
* Não engolir exceção com catch genérico e retorno silencioso.
* Não substituir erro real por mensagem genérica sem registrar causa.
* Operações críticas devem deixar trilha mínima: quem, quando, o quê, origem e resultado, quando aplicável.
* Quando existir auditoria no projeto, preservá-la em mutações relevantes.

---

## 12. Documentação Operacional

Documentação deve acompanhar mudança relevante.

Atualizar quando aplicável:

* `README.md`;
* `visao_escopo.md`;
* `tarefas.md` ou `situacao-atual.md`;
* `rastreamento.md`;
* `memory-stage-<NNN>.md`;
* documentação de API;
* documentação de comandos;
* documentação de configuração;
* scripts de migração;
* changelog, se existir.

Não documentar comportamento que não foi implementado.

---

## 13. Backlog / Situação Atual

Cada projeto deve usar um arquivo operacional principal:

```text
tarefas.md
```

ou, quando o projeto já adotar esse padrão:

```text
situacao-atual.md
```

Regras:

* Não inventar outro arquivo se já existir um padrão no projeto.
* Toda tarefa iniciada, alterada, concluída ou bloqueada deve ser registrada.
* Status permitidos por padrão:

```text
Pendente
Em andamento
Bloqueado
Concluído
Cancelado
```

* Se o projeto tiver regra rígida de ID, respeitar a regra existente.
* Se não houver regra, usar ID sequencial simples e estável.
* Tarefa bloqueada deve informar motivo e condição de desbloqueio.

---

## 14. Rastreamento

Toda conversa ou ciclo relevante deve gerar registro em:

```text
rastreamento.md
```

Registro mínimo:

```text
Data/hora:
Solicitação:
Decisões:
Arquivos afetados:
Comandos executados:
Resultado:
Pendências:
```

Regras:

* Não transformar rastreamento em narrativa longa desnecessária.
* Registrar fatos verificáveis.
* Registrar falhas reais.
* Registrar uso do `mede-cli`.

---

## 15. Memory Stage

O `memory-stage` é o diário técnico do ciclo de entrega, o arquivo deve ser criado ao iniciar o ciclo.

Cada ciclo deve ter exatamente um arquivo:

```text
memory-stage-<NNN>.md
```

Exemplos:

```text
memory-stage-001.md
memory-stage-002.md
memory-stage-003.md
```

Regras:

* Ciclos são incrementais.
* Ao iniciar um ciclo a unica tarefa a ser executada eh a criacao deste arquivo.
* Não pode haver dois ciclos abertos simultaneamente.
* O usuário informa quando um ciclo começa e quando termina, salvo regra específica do projeto.
* Toda decisão técnica, arquitetural, lógica, de teste ou de produto tomada no ciclo deve ser registrada.
* Toda tarefa criada, alterada, concluída, bloqueada ou cancelada deve aparecer no arquivo.
* Toda falha de teste, lint, build ou cobertura deve ser registrada.
* O arquivo deve ser insumo confiável para o MEDE.

Estrutura recomendada:

```markdown
# Memory Stage <NNN>

## 1. Contexto do Ciclo

## 2. Objetivos

## 3. Tarefas Trabalhadas

## 4. Decisões

### DEC-001 — Título
Contexto:
Alternativas avaliadas:
Decisão:
Justificativa:
Impactos:
Riscos:
Validação:

## 5. Alterações Realizadas

## 6. Testes, Lint, Build e Cobertura

## 7. Pendências

## 8. Insumos para MEDE
```

---

## 16. MEDE CLI

O MEDE deve ser executado exclusivamente pela linha de comando usando `mede-cli`.

Antes de usar, verificar se o comando existe:

```bash
mede-cli --version
```

Se não estiver instalado, instalar globalmente:

```bash
npm i -g mede-cli
```

Depois da instalação, validar novamente:

```bash
mede-cli --version
```

Fluxo padrão ao encerrar um ciclo:

```bash
mede-cli cycle -p "encerramos uma entrega; todos os elementos realizados nesta entrega estão no arquivo em anexo" -f memory-stage-<NNN>.md
mede-cli approve -a
mede-cli validate
mede-cli commit
```

Regras obrigatórias:

* Sempre usar `mede-cli` diretamente.
* Nunca usar `node` apontando para o pacote do MEDE.
* Registrar no `rastreamento.md` todos os comandos MEDE executados e seus resultados.
* Se `mede-cli validate` falhar, não executar commit/push automático.
* Se o ciclo MEDE não puder ser executado, registrar motivo real.
* Não afirmar que o ciclo MEDE foi executado sem saída real dos comandos.

---

## 17. Git e Publicação

O agente só pode publicar alterações se o projeto permitir explicitamente.

Condição mínima recomendada para commit/push automático:

1. testes relevantes executados ou motivo de não execução registrado;
2. lint/typecheck executado ou motivo de não execução registrado;
3. build executado ou motivo de não execução registrado;
4. cobertura executada quando configurada ou motivo registrado;
5. `mede-cli validate` retornou sucesso quando houver ciclo MEDE;
6. `memory-stage`, backlog/situação atual e rastreamento atualizados.

Comandos típicos:

```bash
git status
git add .
git commit -m "<mensagem objetiva>"
git push
```

Nunca executar comando destrutivo de Git sem confirmação explícita, como:

```bash
git reset --hard
git clean -fd
git push --force
```

---

## 18. Economia de Contexto

Agentes devem ler o necessário, não o repositório inteiro.

Ao iniciar:

1. ler este harness;
2. ler últimas entradas de `rastreamento.md`, se existir;
3. ler tarefas ativas em `tarefas.md` ou `situacao-atual.md`, se existir;
4. ler arquivos diretamente relacionados ao pedido;
5. ler documentação adicional apenas quando impactada.

Durante execução:

* Não varrer todos os arquivos sem necessidade.
* Não carregar documentação global se a tarefa é localizada.
* Preferir busca direcionada por nomes, símbolos, rotas, comandos e erros.

---

## 19. Regras de Alteração

Antes de alterar:

* identificar arquivos afetados;
* entender padrão existente;
* definir menor alteração correta;
* identificar testes necessários.

Durante alteração:

* preservar estilo do projeto;
* manter coesão;
* evitar duplicação;
* evitar dependências novas;
* evitar refatoração oportunista;
* manter compatibilidade.

Depois de alterar:

* formatar;
* rodar lint/typecheck;
* rodar testes;
* rodar cobertura se configurada;
* rodar build;
* atualizar documentação operacional;
* registrar pendências reais.

---

## 20. Critérios de Aceite de Entrega

Uma entrega só deve ser considerada concluída quando:

* o comportamento solicitado foi implementado ou a impossibilidade foi explicada;
* regras de negócio existentes foram preservadas;
* arquitetura não foi degradada;
* testes relevantes foram criados/atualizados ou justificativa registrada;
* lint/typecheck não apresenta erro novo;
* build não apresenta erro novo;
* cobertura foi avaliada quando configurada;
* documentação operacional foi atualizada quando aplicável;
* `memory-stage` foi atualizado quando houver ciclo aberto;
* backlog/situação atual foi atualizado;
* rastreamento foi atualizado;
* pendências reais foram declaradas.

---

## 21. Protocolo de Resposta ao Usuário

Responder de forma técnica, factual e direta.

Estrutura obrigatória:

```text
O que foi feito
Arquivos alterados/criados
Tarefas atualizadas
Testes/lint/build/cobertura executados
MEDE
Pendências ou falhas
```

Regras:

* Sem bajulação.
* Sem esconder erro.
* Sem prometer trabalho futuro como se já tivesse sido feito.
* Sem dizer que testou se não testou.
* Se algo ficou pendente, declarar explicitamente.
* Se algo não pôde ser validado, informar motivo real.


para elementos mais específicos desse prejeto veja o arquivo `specs.md`

