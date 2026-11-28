---
name: planejar-tarefas-mede
description: Use este skill quando o usuário já tiver a documentação inicial de um projeto (README.md, visao-escopo.md, arquitetura.md, spec-driven.md ou equivalentes) e pedir para transformá-la no plano completo de execução — épicos, sprints e tarefas com IDs MEDE, estimativas em horas e classificação de complexidade para LLM. Dispare para pedidos como "crie o tarefas.md", "gere o backlog/plano de execução do projeto", "decomponha o projeto em épicos, sprints e tarefas", "planeje as tarefas com IDs MEDE", "aplique as planning-rules e gere as tarefas". NÃO use este skill para produzir a documentação inicial em si (isso é o skill consolidar-documentacao-inicial) nem para executar/implementar as tarefas — a saída deste skill é só o plano, nunca código.
---

# Planejar Tarefas (Backlog MEDE)

Este skill lê a documentação inicial do projeto e produz `tarefas.md`: o plano completo e executável — `Projeto → Épicos → Sprints → Tarefas` — pronto para que desenvolvedores ou agentes de LLM executem sequencialmente com o mínimo de replanejamento.

**Não implemente nenhuma tarefa nesta etapa.**

As regras estáveis de decomposição, IDs, complexidade para LLM, testes, ambientes e definição de pronto estão em `references/planning-rules.md` — **leia esse arquivo integralmente antes de planejar** e siga-o rigorosamente; ele é a fonte de verdade para "como" planejar. Para o texto ampliado com exemplos e a checklist de revisão final item a item (30 pontos), consulte `references/regras-detalhadas.md`.

## 1. Fontes de verdade

Leia integralmente, quando existirem: `README.md`, `visao-escopo.md`, `arquitetura.md`, `spec-driven.md` e qualquer outro documento relevante para implementação que o usuário tenha fornecido. Esses documentos são a fonte de verdade do **conteúdo** do projeto. `references/planning-rules.md` é a fonte de verdade das **regras de planejamento**.

## 2. Cobertura completa

Cubra todo o escopo conhecido: funcionalidades, RF, RN, RNF, interface/UX, arquitetura, infraestrutura, persistência, dados, integrações, autenticação/autorização, segurança, observabilidade, automação, configuração, containers, ambientes, testes, CI/CD, documentação técnica necessária, implantação e validação final. Não omita trabalho só porque não gera funcionalidade visível ao usuário — mas também não crie tarefas burocráticas que não contribuam para construção, validação, operação ou entrega.

## 3. Identificação MEDE

Use `DEI-AAAAMMDD-001-NAT-BLI-NNNN` para todo item deste planejamento inicial:

- `DEI` = item originado no entendimento inicial do projeto (fixo para este planejamento);
- `AAAAMMDD` = data real de criação deste planejamento;
- `001` = ciclo inicial (fixo);
- `NAT` = natureza predominante: `RF`, `NF`, `RN`, `UX`, `AR`, `OP` (classifique pelo resultado entregue, não pela atividade técnica — ver exemplos em `planning-rules.md`);
- `BLI` = backlog item (fixo para este planejamento — não use `COR`/`AJU`/`EVO` a menos que o projeto seja explicitamente uma alteração sobre sistema existente já identificada como tal);
- `NNNN` = sequencial único.

Ordem de trabalho: decomponha tudo primeiro → organize épicos → organize sprints → ordene tarefas → atribua IDs → atualize dependências → confirme ausência de duplicidades. IDs são únicos, estáveis, nunca reutilizados e permanecem os mesmos mesmo se a tarefa mudar de sprint/épico.

## 4. Épicos

Fatias verticais orientadas a valor entregável de ponta a ponta (não "Backend", "Frontend", "Banco de dados", "Testes"). Épicos técnicos só quando forem fundação realmente necessária. Cada épico: ID, nome, objetivo, valor entregue, escopo, requisitos atendidos, critérios de conclusão, dependências, sprints relacionadas.

## 5. Sprints

Uma semana cada. Objetivo claro, entregável verificável, mantém o sistema funcional, inclui a validação necessária. Distribua integração/testes/segurança/estabilização ao longo do projeto — não concentre nas últimas sprints. Não force quantidade mínima/máxima artificial. Reserve margem (não 100% da capacidade nominal) para integração, revisão, correções e imprevistos.

## 6. Tarefas — decomposição e complexidade para LLM

- Máximo **6 horas** de trabalho efetivo por tarefa (teto, não meta). Subdivida mesmo abaixo de 6h se houver muitas decisões abertas, escopo amplo, muitos componentes alterados simultaneamente, alta ambiguidade ou alto risco. Não fragmente artificialmente o que é simples e coerente.
- Classifique cada tarefa em `LLM-1` (simples) a `LLM-5` (decisão/investigação) — critérios completos em `planning-rules.md` seção 4. Busque predominância de `LLM-1`/`LLM-2`. Toda tarefa `LLM-3`+ deve ser revisada com a pergunta: *"é realmente complexa ou está mal decomposta?"* Tarefas `LLM-5` devem virar primeiro uma tarefa de decisão/descoberta, cujo resultado gera novas tarefas `LLM-1`/`LLM-2`.
- Estrutura mínima obrigatória de cada tarefa (siga exatamente o formato de `planning-rules.md` §5): ID, Título, Objetivo, Contexto, Descrição, Escopo técnico provável, Requisitos relacionados, Dependências, Estimativa (horas), Complexidade para LLM (classificação + justificativa curta), Critérios de aceite, Testes esperados, Validação. Não invente nomes de arquivos inexistentes só para parecer mais detalhado.

## 7. Testes, ambientes e qualidade

Testes acompanham a implementação progressivamente — nunca "implementar tudo → testar tudo". Distribua unitários (regras de negócio, cálculos, validações, algoritmos — sem testes triviais artificiais), integração (banco, APIs, auth, filas, cache, serviços — prefira dependências reais em containers) e E2E (fluxos críticos, introduzidos progressivamente, não só no final). Docker é a estratégia preferencial para todo ambiente reproduzível; VMware só quando Docker tecnicamente não for suficiente (SO específico, software não containerizável, etc.) — e nesse caso planeje também provisionamento, automação, dados de teste, execução e limpeza. Introduza cedo formatação, lint, type checking, análise estática, build, cobertura e CI — não deixe para o final. Transforme requisitos não funcionais relevantes (segurança, desempenho, escalabilidade, observabilidade, backup, etc.) em trabalho concreto, com forma objetiva de validação sempre que possível.

## 8. Ordem de execução e primeira fatia vertical

Priorize, nessa ordem geral: decisões bloqueantes → estrutura mínima → ambiente reproduzível → qualidade básica automatizada → riscos técnicos críticos → primeira fatia vertical funcional → evolução progressiva. Planeje o quanto antes uma primeira capacidade de ponta a ponta (interface/API → regra de negócio → persistência → teste de integração → E2E quando aplicável) para validar cedo que a arquitetura funciona integrada. Evite "todo o backend, depois todo o frontend, integração só no fim".

## 9. Estimativas

Estime cada tarefa individualmente; consolide esforço por sprint, por épico e total, e a duração estimada do projeto (esforço total ≠ duração de calendário — considere paralelismo só onde dependências realmente permitem). Se a documentação já trouxer prazo/orçamento/esforço esperado, compare com o planejamento gerado e destaque incompatibilidades relevantes sem reduzir escopo ou estimativa silenciosamente para "caber".

## 10. Estrutura de `tarefas.md`

Siga exatamente esta estrutura (detalhamento completo por campo em `references/regras-detalhadas.md` §25):

1. **Resumo executivo** — nº de épicos, sprints, tarefas; esforço total; duração estimada; principais premissas.
2. **Estratégia de execução** — ordem geral, entrega vertical, dependências principais, estratégia de testes/ambientes.
3. **Épicos → Sprints → Tarefas**, com todos os campos das seções 4–6 acima, usando exatamente a estrutura de tarefa de `planning-rules.md`.
4. **Resumo de estimativas** — esforço por sprint, por épico, total.
5. **Distribuição de complexidade para LLM** — contagem de `LLM-1` a `LLM-5` e percentual `LLM-1+LLM-2`; destaque tarefas `LLM-3`+ que mereçam atenção especial.
6. **Dependências críticas** — só as capazes de bloquear significativamente o projeto.
7. **Riscos do planejamento** — fatores que podem alterar esforço, prazo, custo ou arquitetura.
8. **Cobertura do escopo** — confirme que todo requisito/capacidade/regra/integração/RNF conhecido tem trabalho correspondente; destaque lacunas reais.

## 11. Revisão final obrigatória

Antes de finalizar, confirme (checklist completo de 30 itens em `references/regras-detalhadas.md` §26 — resumo aqui):

- Todo o escopo conhecido está coberto, com RF/RN/RNF/infra/integrações contemplados.
- Nenhuma tarefa ultrapassa 6 horas; tarefas grandes foram subdivididas; tarefas pequenas não foram fragmentadas artificialmente.
- Todos os IDs são MEDE válidos, únicos, com naturezas corretas; dependências usam IDs definitivos; nenhuma dependência circular.
- Épicos representam valor, não camadas técnicas; sprints têm entregáveis verificáveis; existe uma primeira fatia vertical relativamente cedo.
- Testes acompanham a implementação progressivamente; fluxos críticos têm E2E; Docker é preferencial e VMware só quando necessário; ambientes de teste são reproduzíveis; qualidade automatizada começa cedo.
- Estimativas individuais são coerentes e o esforço total corresponde à soma das tarefas.
- Tarefas `LLM-3`+ foram revisadas para nova decomposição; a maioria das tarefas é executável por uma LLM básica; cada tarefa tem contexto suficiente para execução sem acesso à conversa original.
- Nenhuma parte relevante do projeto ficou sem tarefa por esquecimento.

Pergunta final de checagem:

> Uma LLM básica, recebendo uma tarefa por vez na ordem planejada, com acesso ao repositório e à documentação, conseguiria executar a maior parte do projeto sem precisar redesenhar a solução ou reinterpretar o escopo?

Quando a resposta for negativa para uma tarefa, melhore sua decomposição antes de finalizar.

## Execução

1. Leia integralmente os documentos-fonte disponíveis e `references/planning-rules.md`.
2. Crie efetivamente `tarefas.md` no diretório de saída (padrão `/mnt/user-data/outputs` se nada for informado). **Não implemente nenhuma tarefa.**
3. Apresente o arquivo ao usuário.
4. Ao terminar, informe apenas: quantidade de épicos, quantidade de sprints, quantidade de tarefas, esforço total estimado, duração estimada, distribuição por complexidade de LLM, e os principais riscos ou lacunas encontrados. Não narre o processo de revisão em detalhe.
