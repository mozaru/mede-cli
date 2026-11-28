# Regras Detalhadas — Plano de Execução (versão ampla)

Esta é a versão ampla do texto que originou o skill `planejar-tarefas-mede`, com exemplos completos
de IDs MEDE, critérios detalhados de LLM-1 a LLM-5, o template campo-a-campo de `tarefas.md` e a
checklist de revisão final com 30 itens. O SKILL.md resume o essencial; use este arquivo quando
precisar do detalhamento exato de uma seção.

---

A partir da documentação inicial existente neste diretório, crie o plano completo de execução do projeto.

Leia integralmente antes de planejar:

* `README.md`;
* `visao-escopo.md`;
* `arquitetura.md`;
* `spec-driven.md`;
* qualquer outro documento existente que contenha informações relevantes para implementação.

Esses documentos constituem a fonte de verdade inicial para este planejamento.

Crie o arquivo:

`tarefas.md`

Não implemente nenhuma tarefa nesta etapa.

O objetivo é transformar todo o projeto conhecido em um plano de execução suficientemente detalhado para que desenvolvedores ou agentes de LLM possam executar as tarefas sequencialmente com o mínimo possível de planejamento adicional.

# Resultado esperado

O `tarefas.md` deve permitir compreender:

* tudo o que precisa ser construído;
* em qual ordem;
* por quê;
* quais dependências existem;
* como o projeto está dividido em épicos;
* como os épicos estão distribuídos em sprints;
* quais tarefas precisam ser executadas;
* quanto esforço cada tarefa representa;
* qual complexidade cada tarefa possui para uma LLM;
* como cada resultado será testado;
* como cada resultado será validado;
* qual o esforço total estimado;
* quais são os principais riscos do planejamento.

A hierarquia principal deve ser:

`Projeto → Épicos → Sprints → Tarefas`

# 1. Cobertura completa do projeto

O planejamento deve cobrir todo o escopo conhecido, incluindo quando aplicável:

* funcionalidades;
* requisitos funcionais;
* regras de negócio;
* requisitos não funcionais;
* interface;
* experiência do usuário;
* arquitetura;
* infraestrutura;
* persistência;
* dados;
* integrações;
* autenticação;
* autorização;
* segurança;
* observabilidade;
* automação;
* configuração;
* containers;
* ambientes;
* testes;
* CI/CD;
* documentação técnica necessária;
* implantação;
* validação final.

Não omita trabalho necessário apenas porque ele não gera uma funcionalidade visível ao usuário.

Não crie, entretanto, tarefas burocráticas que não contribuam diretamente para construção, validação, operação ou entrega do sistema.

# 2. Identificação das tarefas segundo a MEDE

Todos os itens de trabalho devem utilizar IDs compatíveis com a metodologia MEDE.

Como este planejamento representa o backlog derivado da definição inicial do projeto, utilize:

`DEI-AAAAMMDD-001-NAT-BLI-NNNN`

Onde:

* `DEI` = item originado no entendimento inicial do projeto;
* `AAAAMMDD` = data de criação deste planejamento;
* `001` = ciclo inicial de origem;
* `NAT` = natureza predominante do item;
* `BLI` = backlog item;
* `NNNN` = número sequencial único.

As naturezas permitidas são:

* `RF` — requisito funcional;
* `NF` — requisito não funcional;
* `RN` — regra de negócio;
* `UX` — interface ou experiência;
* `AR` — arquitetura;
* `OP` — operacional.

Exemplos:

`DEI-20260720-001-RF-BLI-0001`

`DEI-20260720-001-AR-BLI-0002`

`DEI-20260720-001-NF-BLI-0003`

`DEI-20260720-001-OP-BLI-0004`

Utilize a data real de criação do planejamento no segmento `AAAAMMDD`.

Utilize `BLI` para todas as tarefas deste planejamento inicial.

Os demais tipos MEDE:

* `COR` — correção;
* `AJU` — ajuste;
* `EVO` — evolução;

não devem ser utilizados neste planejamento inicial, a menos que o projeto já represente explicitamente trabalho de alteração sobre um sistema existente e o item tenha sido formalmente identificado dessa maneira.

## Como escolher a natureza

Classifique a tarefa pela natureza principal do resultado produzido, e não simplesmente pela atividade técnica realizada.

Exemplos:

* implementar uma nova capacidade de negócio → `RF`;
* implementar uma regra específica de cálculo → `RN`;
* criar ou alterar um fluxo de interface → `UX`;
* estabelecer uma decisão ou estrutura arquitetural → `AR`;
* implementar requisito de segurança ou desempenho → `NF`;
* preparar ambiente Docker, CI ou processo operacional → `OP`.

Uma tarefa que cria testes para validar um requisito funcional pode continuar associada à natureza `RF`, principalmente quando o teste fizer parte da entrega desse requisito.

Não invente novas naturezas.

## Regras dos IDs

Os IDs devem:

* ser únicos;
* ser estáveis;
* nunca ser reutilizados;
* ser utilizados nas dependências entre tarefas;
* permanecer iguais mesmo que posteriormente a tarefa seja movida entre sprints ou épicos.

Primeiro faça toda a decomposição.

Depois:

1. organize os épicos;
2. organize as sprints;
3. ordene logicamente as tarefas;
4. atribua os IDs;
5. atualize todas as referências entre tarefas;
6. confirme que não existem duplicidades.

# 3. Épicos

Divida o projeto em épicos orientados a valor entregue.

Um épico deve representar uma capacidade relevante que possa ser demonstrada e validada de ponta a ponta.

Evite épicos puramente horizontais como:

* Backend;
* Frontend;
* Banco de dados;
* Testes.

Prefira fatias verticais que possam envolver simultaneamente:

* frontend;
* backend;
* persistência;
* integrações;
* infraestrutura;
* testes.

Exemplos conceituais:

* usuário consegue realizar determinado fluxo completo;
* sistema consegue processar determinada operação de ponta a ponta;
* cliente consegue utilizar uma capacidade relevante completa.

Épicos técnicos são aceitáveis somente quando representam uma fundação realmente necessária para habilitar as entregas posteriores.

Cada épico deve possuir:

* ID simples do épico;
* nome;
* objetivo;
* valor entregue;
* escopo;
* requisitos atendidos;
* critérios de conclusão;
* dependências;
* sprints relacionadas.

Ao concluir um épico, deve existir valor verificável.

# 4. Sprints

Organize o projeto em sprints de uma semana.

Cada sprint deve:

* possuir objetivo claro;
* produzir um resultado verificável;
* manter o sistema em estado funcional;
* avançar alguma capacidade real;
* incluir a validação necessária do que foi construído.

Não concentre:

* integração;
* testes;
* segurança;
* estabilização;

somente nas últimas sprints.

Distribua esse trabalho ao longo do projeto.

Não force artificialmente a quantidade de sprints.

Um épico pode normalmente ocupar entre 1 e 10 sprints, dependendo de sua dimensão.

Não divida artificialmente um épico pequeno apenas para cumprir uma quantidade mínima.

Cada sprint deve conter:

* ID ou número;
* objetivo;
* épicos atendidos;
* entregável;
* tarefas;
* dependências relevantes;
* esforço planejado;
* critérios de conclusão.

Não planeje 100% da capacidade nominal disponível.

Reserve margem razoável para:

* integração;
* revisão;
* correções;
* imprevistos;
* estabilização.

# 5. Decomposição das tarefas

Cada tarefa deve representar uma unidade de trabalho clara e executável.

Uma tarefa deve poder ser realizada por um desenvolvedor sênior em no máximo:

`6 horas de trabalho efetivo`

Esse é um limite máximo, não uma meta.

Uma tarefa menor que 6 horas ainda deve ser subdividida quando apresentar:

* muitas decisões abertas;
* escopo amplo;
* muitos componentes alterados simultaneamente;
* elevada ambiguidade;
* grande contexto necessário;
* alto risco.

Não fragmente artificialmente atividades simples.

Uma boa tarefa deve possuir:

* um objetivo principal;
* início claro;
* fim claro;
* resultado verificável;
* contexto suficiente;
* poucas decisões abertas;
* dependências explícitas;
* critérios objetivos de conclusão.

# 6. Otimização das tarefas para execução por LLM

O planejamento deve ser explicitamente otimizado para permitir que agentes de LLM executem as tarefas.

O objetivo ideal é que a maior parte das tarefas possa ser realizada por uma LLM básica, inclusive modelos gratuitos ou de menor capacidade, desde que ela tenha acesso:

* ao repositório;
* à documentação;
* à descrição da tarefa;
* às tarefas anteriores concluídas.

Isso significa que a decomposição não deve considerar apenas horas.

Considere também a complexidade cognitiva para uma LLM.

Uma tarefa de 2 horas pode ser inadequada para uma LLM básica se exigir decisões arquiteturais importantes.

Uma tarefa de 5 horas pode ser simples se for objetiva, localizada e seguir um padrão claramente definido.

## Classificação de complexidade

Classifique cada tarefa em:

### `LLM-1 — Simples`

Tarefa:

* objetiva;
* localizada;
* pouco ambígua;
* com decisões principais já tomadas;
* com validação clara.

Uma LLM básica deve conseguir executá-la com alta confiabilidade.

### `LLM-2 — Moderada`

Exige compreender algumas relações entre componentes, mas:

* o escopo é claro;
* as decisões importantes estão definidas;
* os critérios são objetivos;
* o contexto necessário está disponível.

Deve continuar adequada para uma LLM básica com acesso ao contexto correto.

### `LLM-3 — Complexa`

Envolve:

* múltiplos componentes;
* decisões relevantes;
* investigação;
* contexto amplo;
* integração complexa.

Deve ser subdividida sempre que possível.

### `LLM-4 — Alta complexidade`

Depende significativamente de:

* julgamento arquitetural;
* decisões abertas;
* alterações sistêmicas;
* investigação complexa.

Não deve permanecer como tarefa direta de implementação sem uma justificativa clara.

### `LLM-5 — Decisão ou investigação`

Representa principalmente:

* decisão estratégica;
* arquitetura indefinida;
* descoberta;
* investigação aberta;
* julgamento humano significativo.

Sempre que possível, execute primeiro essa tarefa de definição e transforme seu resultado em novas tarefas `LLM-1` ou `LLM-2`.

## Regra de decomposição para LLM

Busque produzir predominantemente tarefas:

* `LLM-1`;
* `LLM-2`.

Toda tarefa inicialmente classificada como `LLM-3`, `LLM-4` ou `LLM-5` deve ser revisada.

Pergunte:

> Esta tarefa é realmente complexa ou apenas está mal decomposta ou insuficientemente especificada?

Tente reduzir:

* decisões durante a implementação;
* componentes afetados simultaneamente;
* contexto necessário;
* dependências implícitas;
* interpretação subjetiva.

Quando uma tarefa permanecer em `LLM-3` ou superior, explique por que não é útil ou seguro subdividi-la mais.

Não fragmente artificialmente uma única alteração coerente apenas para obter classificação `LLM-1`.

# 7. Conteúdo obrigatório de cada tarefa

Cada tarefa deve conter:

## ID

ID MEDE definitivo.

## Título

Curto, específico e orientado ao resultado.

## Objetivo

Explique o resultado que a tarefa precisa produzir e por que ele é necessário.

## Contexto

Inclua somente o contexto necessário para que alguém que não participou do planejamento consiga compreender a tarefa.

## Descrição

Explique claramente o trabalho esperado.

Evite descrições genéricas como:

`Implementar autenticação.`

Prefira informar:

* comportamento esperado;
* componentes envolvidos;
* limites da tarefa;
* resultado final esperado.

## Escopo técnico provável

Quando conhecido, identifique:

* componentes;
* módulos;
* serviços;
* APIs;
* persistência;
* frontend;
* backend;
* infraestrutura;
* integrações.

Não invente nomes específicos de arquivos que ainda não existem apenas para parecer mais detalhado.

## Requisitos relacionados

Referencie requisitos ou capacidades documentadas quando existirem identificadores disponíveis.

## Dependências

Utilize os IDs MEDE das tarefas predecessoras.

Informe:

`Nenhuma`

quando não houver dependência.

## Estimativa

Informe esforço em horas.

Nenhuma tarefa pode superar 6 horas.

Considere na estimativa o trabalho necessário para concluir efetivamente a tarefa, incluindo sua validação normal.

## Complexidade para LLM

Informe:

* classificação `LLM-1` a `LLM-5`;
* justificativa curta.

Exemplo:

`LLM-2 — alteração integrada entre API e persistência, mas com contrato e comportamento já definidos.`

## Critérios de aceite

Defina condições objetivas e verificáveis.

## Testes esperados

Indique os testes que devem ser criados ou atualizados, quando aplicável:

* unitários;
* integração;
* contrato;
* funcionais;
* E2E.

## Validação

Explique como verificar que a tarefa foi concluída corretamente.

Pode incluir:

* comando;
* teste automatizado;
* chamada de API;
* interface;
* consulta ao banco;
* logs;
* container;
* fluxo E2E.

# 8. Testes fazem parte da implementação

Não planeje o projeto no modelo:

`implementar tudo → testar tudo`

Os testes devem acompanhar progressivamente as funcionalidades.

Uma capacidade não deve ser considerada concluída apenas porque o código principal foi escrito.

Distribua durante as sprints:

* implementação;
* testes;
* integração;
* validação.

Crie tarefas separadas de testes quando isso produzir uma unidade de trabalho melhor.

Caso contrário, inclua os testes diretamente na tarefa de implementação.

# 9. Testes unitários

Planeje testes unitários para:

* regras de negócio;
* cálculos;
* validações;
* transformações;
* algoritmos;
* lógica com comportamento relevante.

Não crie testes artificiais para código trivial apenas para aumentar cobertura.

# 10. Testes de integração

Planeje testes de integração para validar principalmente:

* banco de dados;
* persistência;
* APIs;
* autenticação;
* autorização;
* filas;
* cache;
* serviços;
* integrações;
* comunicação entre componentes.

Prefira dependências reais executadas em containers quando tecnicamente viável.

Mocks devem ser utilizados quando forem adequados, mas não devem substituir testes de integração relevantes apenas por conveniência.

# 11. Testes E2E

Planeje testes E2E para:

* fluxos críticos;
* principais jornadas;
* capacidades de maior valor;
* integrações relevantes de ponta a ponta.

Os testes E2E devem ser introduzidos progressivamente.

Não crie apenas uma grande etapa de E2E no final do projeto.

Quando um fluxo vertical relevante estiver funcional, planeje sua validação E2E na mesma sprint ou na primeira oportunidade tecnicamente possível.

# 12. Cobertura de testes

Planeje uma estratégia de cobertura objetiva.

Cobertura percentual não deve ser o único indicador de qualidade.

Priorize:

* regras de negócio;
* caminhos críticos;
* componentes de alto risco;
* condições de erro relevantes;
* segurança;
* integrações importantes.

Quando a stack suportar cobertura de código, inclua trabalho necessário para:

* coletar métricas;
* gerar relatório;
* integrar a medição ao processo de qualidade;
* impedir regressões significativas.

Se a documentação já definir uma meta, utilize-a.

Caso não exista meta, proponha uma meta tecnicamente razoável e identifique-a explicitamente como recomendação.

Não crie testes sem valor apenas para aumentar porcentagens.

# 13. Docker como ambiente padrão

Esta máquina possui Docker disponível.

Utilize Docker como estratégia preferencial para:

* desenvolvimento;
* dependências;
* infraestrutura local;
* testes de integração;
* testes E2E;
* ambientes reproduzíveis.

Planeje, quando aplicável:

* Dockerfiles;
* Docker Compose;
* redes;
* volumes;
* bancos;
* filas;
* cache;
* serviços auxiliares;
* configuração de teste;
* health checks;
* inicialização automatizada.

O objetivo é permitir que o ambiente necessário seja iniciado de maneira reproduzível e automatizada.

Evite dependências configuradas manualmente diretamente na máquina quando puderem ser containerizadas.

# 14. E2E com Docker e VMware

Prefira executar todo o ambiente E2E em Docker.

Utilize VMware somente quando containers não forem tecnicamente suficientes.

Exemplos justificáveis incluem:

* sistema operacional específico;
* software não containerizável;
* comportamento de máquina completa;
* instalação real de sistema;
* topologia ou condição que não possa ser adequadamente reproduzida com containers.

Quando uma VM for realmente necessária, planeje tarefas para:

* provisionamento;
* configuração;
* automação;
* dados de teste;
* execução;
* coleta de resultados;
* restauração ou limpeza.

Não utilize VM quando Docker for suficiente.

# 15. Ambientes de teste reproduzíveis

Planeje, quando aplicável:

1. ambiente local;
2. ambiente de testes unitários;
3. ambiente de integração;
4. ambiente E2E;
5. ambiente especial em VM.

Os ambientes de integração e E2E devem permitir:

* inicialização automatizada;
* preparação de dados;
* isolamento;
* execução repetível;
* limpeza;
* diagnóstico de falhas.

Os testes não devem depender de estado manual residual de execuções anteriores.

# 16. Qualidade contínua

Introduza cedo no planejamento, quando aplicável:

* formatação;
* lint;
* type checking;
* análise estática;
* validação de build;
* testes automatizados;
* cobertura;
* análise de dependências;
* verificações de segurança;
* CI.

Não deixe a infraestrutura básica de qualidade apenas para o final.

# 17. Requisitos não funcionais

Não deixe requisitos não funcionais apenas como texto documental.

Transforme-os em trabalho concreto de:

* implementação;
* configuração;
* validação;
* teste;

quando necessário.

Considere especialmente:

* segurança;
* autorização;
* privacidade;
* desempenho;
* escalabilidade;
* disponibilidade;
* resiliência;
* observabilidade;
* auditoria;
* backup;
* recuperação;
* acessibilidade;
* compatibilidade.

Sempre que possível, defina uma forma objetiva de validar o requisito.

# 18. Ordem de execução

Ordene o trabalho considerando dependências reais.

Priorize:

1. lacunas ou decisões realmente bloqueantes;
2. estrutura mínima necessária;
3. ambiente reproduzível;
4. qualidade básica automatizada;
5. riscos técnicos críticos;
6. primeira fatia vertical funcional;
7. evolução progressiva das capacidades.

Não construa antecipadamente toda a infraestrutura ou todas as camadas se elas ainda não forem necessárias.

Prefira desenvolvimento vertical.

# 19. Primeira fatia vertical

Planeje uma primeira capacidade funcional de ponta a ponta o mais cedo possível.

Quando aplicável, ela deve atravessar:

* entrada ou interface;
* API;
* regra de negócio;
* persistência;
* infraestrutura;
* teste de integração;
* E2E.

Essa primeira fatia deve validar cedo que a arquitetura realmente funciona integrada.

Evite implementar todo o backend, depois todo o frontend e somente posteriormente integrar.

# 20. Definição de pronto

Uma tarefa só pode ser considerada concluída quando:

* sua implementação estiver concluída;
* seus critérios de aceite forem satisfeitos;
* seus testes previstos estiverem implementados;
* os testes estiverem passando;
* sua integração estiver validada;
* não existirem erros conhecidos diretamente relacionados ao seu escopo;
* a documentação técnica necessária tiver sido atualizada, quando aplicável.

Uma sprint só pode ser considerada concluída quando:

* suas tarefas obrigatórias estiverem concluídas;
* seu entregável estiver demonstrável ou verificável;
* os testes relevantes estiverem passando;
* o sistema continuar executável.

Um épico só pode ser considerado concluído quando:

* o valor proposto estiver disponível;
* o fluxo relevante funcionar de ponta a ponta;
* os critérios de conclusão forem satisfeitos;
* houver uma forma objetiva de validação.

# 21. Estimativas

Estime individualmente todas as tarefas.

Depois consolide:

* esforço por sprint;
* esforço por épico;
* esforço total do projeto.

Não ajuste artificialmente estimativas para caber em um prazo desejado.

Caso a documentação contenha:

* prazo esperado;
* orçamento esperado;
* esforço esperado;

compare-os com o planejamento obtido.

Quando existir incompatibilidade relevante, destaque-a.

Não reduza silenciosamente o escopo para fazer a estimativa caber.

# 22. Capacidade das sprints

Considere sprints de uma semana.

Quando a composição da equipe estiver definida na documentação, utilize essa informação para analisar a capacidade.

Não ocupe 100% das horas nominais com tarefas planejadas.

Considere margem para:

* integração;
* revisão;
* comunicação;
* correções;
* imprevistos.

Quando a composição da equipe não estiver definida, estime esforço total em horas e deixe explícitas as premissas utilizadas para converter esforço em duração.

Não confunda:

`esforço total`

com:

`tempo de calendário`

Considere paralelismo somente quando as dependências realmente permitirem execução simultânea.

# 23. Rastreabilidade

Sempre que possível, relacione tarefas aos requisitos e capacidades descritos na documentação.

O planejamento deve permitir responder:

* qual tarefa implementa determinado requisito;
* quais requisitos são entregues por determinado épico;
* em qual sprint determinada capacidade será disponibilizada;
* quais testes validam determinado comportamento.

Não crie burocracia excessiva quando referências simples forem suficientes.

# 24. Verificação sistemática de cobertura

Antes de finalizar, revise todos os documentos fonte e verifique individualmente:

* cada funcionalidade;
* cada requisito funcional;
* cada requisito não funcional;
* cada regra de negócio;
* cada fluxo;
* cada integração;
* cada componente relevante;
* cada necessidade de infraestrutura;
* cada requisito de segurança;
* cada requisito operacional.

Cada elemento deve:

* possuir trabalho correspondente no planejamento;

ou:

* possuir justificativa explícita para não exigir uma tarefa própria.

Não exponha raciocínio interno detalhado.

Apresente apenas o resultado da análise de cobertura.

# 25. Estrutura do `tarefas.md`

Utilize a seguinte estrutura geral.

# Plano de execução

## Resumo executivo

Inclua:

* número total de épicos;
* número total de sprints;
* número total de tarefas;
* esforço total;
* duração estimada;
* principais premissas.

## Estratégia de execução

Explique brevemente:

* ordem adotada;
* estratégia de entrega vertical;
* estratégia de testes;
* estratégia de ambientes.

## Épico [ID] — Nome

### Objetivo

### Valor entregue

### Escopo

### Requisitos atendidos

### Dependências

### Critérios de conclusão

### Sprint N — Nome

#### Objetivo

#### Entregável

#### Esforço planejado

#### Critérios de conclusão

#### Tarefas

##### `[ID MEDE]` Título

**Objetivo:**
...

**Contexto:**
...

**Descrição:**
...

**Escopo técnico provável:**
...

**Requisitos relacionados:**
...

**Dependências:**
...

**Estimativa:** X horas

**Complexidade para LLM:** LLM-X — justificativa

**Critérios de aceite:**

* ...

**Testes esperados:**

* ...

**Validação:**

* ...

## Resumo de estimativas

Apresente:

* esforço por sprint;
* esforço por épico;
* esforço total.

## Distribuição de complexidade para LLM

Apresente:

* quantidade de `LLM-1`;
* quantidade de `LLM-2`;
* quantidade de `LLM-3`;
* quantidade de `LLM-4`;
* quantidade de `LLM-5`;
* percentual de tarefas `LLM-1 + LLM-2`.

Destaque tarefas `LLM-3` ou superiores que mereçam atenção especial.

## Dependências críticas

Apresente apenas dependências capazes de bloquear significativamente o projeto.

## Riscos do planejamento

Liste fatores que possam alterar significativamente:

* esforço;
* prazo;
* custo;
* arquitetura.

## Cobertura do escopo

Informe:

* se todo o escopo conhecido foi contemplado;
* requisitos sem cobertura, caso existam;
* pendências relevantes;
* limitações da estimativa.

# 26. Revisão final obrigatória

Antes de concluir o arquivo, confirme:

1. todo o escopo conhecido foi contemplado;
2. todos os requisitos funcionais relevantes possuem implementação e validação planejadas;
3. regras de negócio possuem cobertura;
4. requisitos não funcionais foram transformados em trabalho concreto quando necessário;
5. infraestrutura necessária foi contemplada;
6. integrações foram contempladas;
7. nenhuma tarefa ultrapassa 6 horas;
8. tarefas grandes foram subdivididas;
9. tarefas pequenas não foram fragmentadas artificialmente;
10. todas as tarefas possuem ID MEDE válido e único;
11. todos os IDs utilizam `DEI`, ciclo `001` e `BLI`, salvo exceção explicitamente justificada;
12. as naturezas MEDE foram corretamente aplicadas;
13. dependências utilizam IDs definitivos;
14. não existem dependências circulares;
15. épicos representam valor e não apenas camadas técnicas;
16. sprints possuem entregáveis verificáveis;
17. existe uma primeira fatia vertical relativamente cedo;
18. testes acompanham progressivamente a implementação;
19. fluxos críticos possuem E2E;
20. Docker é a estratégia preferencial;
21. VMware só aparece quando realmente necessário;
22. ambientes de testes são reproduzíveis;
23. qualidade automatizada começa cedo;
24. estimativas individuais são coerentes;
25. o esforço total corresponde à soma das tarefas;
26. tarefas `LLM-3` ou superiores foram revisadas para possível nova decomposição;
27. a maioria das tarefas pode ser executada por uma LLM básica;
28. as tarefas contêm contexto suficiente para execução sem acesso à conversa original;
29. um desenvolvedor experiente conseguiria executar o projeto sequencialmente utilizando a documentação e este planejamento;
30. nenhuma parte relevante do projeto ficou sem tarefa por simples esquecimento.

Faça também uma última análise usando esta pergunta:

> Uma LLM básica, recebendo uma tarefa por vez na ordem planejada, juntamente com acesso ao repositório e à documentação, conseguiria executar a maior parte deste projeto sem precisar redesenhar a solução ou reinterpretar o escopo?

Quando a resposta for negativa para uma tarefa, tente melhorar sua decomposição antes de finalizar.

# Resultado

Crie efetivamente o arquivo `tarefas.md`.

Não implemente nenhuma das tarefas.

Ao terminar, apresente somente:

* quantidade de épicos;
* quantidade de sprints;
* quantidade de tarefas;
* esforço total estimado;
* distribuição das tarefas por complexidade de LLM;
* principais riscos ou lacunas encontrados.
