# Planning Rules

Este arquivo define regras estáveis para geração e execução de planos de trabalho do projeto.

Ele deve ser utilizado como referência por agentes de LLM que criam ou executam tarefas.

---

## 1. Estrutura do planejamento

Organize o trabalho em:

`Projeto → Épicos → Sprints → Tarefas`

### Épicos

Épicos devem representar capacidades ou valores entregáveis de ponta a ponta.

Evite épicos puramente horizontais como:

- Backend
- Frontend
- Banco de dados
- Testes

Prefira fatias verticais que possam envolver, quando necessário:

- interface;
- backend;
- persistência;
- infraestrutura;
- integrações;
- testes.

Épicos técnicos são aceitáveis apenas quando representam uma fundação realmente necessária para habilitar as entregas posteriores.

### Sprints

Utilize sprints de uma semana.

Cada sprint deve possuir:

- objetivo claro;
- entregável verificável;
- tarefas;
- esforço planejado;
- critérios de conclusão.

Distribua implementação, integração e testes ao longo do projeto.

Não deixe integração, segurança, qualidade ou testes apenas para as últimas sprints.

Planeje uma primeira fatia vertical funcional o mais cedo possível.

---

## 2. Regras para tarefas

Cada tarefa deve:

- possuir um único objetivo principal;
- ter início e fim claros;
- produzir resultado verificável;
- conter contexto suficiente para execução sem acesso à conversa original;
- possuir dependências explícitas;
- poder ser executada por um desenvolvedor sênior em no máximo 6 horas.

O limite de 6 horas é máximo, não meta.

Uma tarefa deve ser subdividida mesmo abaixo de 6 horas quando apresentar:

- muitas decisões abertas;
- escopo amplo;
- alterações sistêmicas;
- muitos componentes alterados simultaneamente;
- alto grau de ambiguidade;
- necessidade excessiva de contexto;
- elevado risco de impacto lateral.

Evite fragmentação artificial.

Uma boa tarefa deve permitir que o executor compreenda claramente:

- o que fazer;
- por que fazer;
- onde atuar;
- quais dependências existem;
- como validar;
- quando considerar concluído.

---

## 3. Identificação segundo a MEDE

Para tarefas derivadas da definição inicial do projeto, utilize:

`DEI-AAAAMMDD-001-NAT-BLI-NNNN`

Onde:

- `DEI` = item originado no entendimento inicial;
- `AAAAMMDD` = data de criação do planejamento;
- `001` = ciclo inicial;
- `NAT` = natureza predominante do item;
- `BLI` = backlog item;
- `NNNN` = número sequencial único.

### Naturezas permitidas

- `RF` — requisito funcional;
- `NF` — requisito não funcional;
- `RN` — regra de negócio;
- `UX` — interface ou experiência;
- `AR` — arquitetura;
- `OP` — operacional.

### Como escolher a natureza

Classifique pela natureza principal do resultado entregue.

Exemplos:

- nova capacidade funcional → `RF`;
- regra específica de negócio → `RN`;
- fluxo ou interface → `UX`;
- fundação ou decisão arquitetural → `AR`;
- segurança, desempenho ou qualidade → `NF`;
- Docker, CI, ambiente ou operação → `OP`.

Não invente novas naturezas.

### Regras dos IDs

Os IDs devem:

- ser únicos;
- ser estáveis;
- nunca ser reutilizados;
- permanecer iguais mesmo se a tarefa mudar de sprint ou épico;
- ser utilizados nas referências de dependência.

Primeiro faça a decomposição completa.

Depois:

1. organize os épicos;
2. organize as sprints;
3. ordene as tarefas;
4. atribua os IDs;
5. atualize as dependências;
6. valide duplicidades.

---

## 4. Complexidade para execução por LLM

Além da estimativa em horas, classifique cada tarefa pela complexidade para execução por uma LLM.

O objetivo é produzir predominantemente tarefas que possam ser executadas por modelos básicos ou gratuitos, desde que tenham acesso ao repositório, à documentação e ao contexto da tarefa.

### LLM-1 — Simples

Tarefa:

- objetiva;
- localizada;
- pouco ambígua;
- com decisões principais já tomadas;
- com validação clara.

Uma LLM básica deve conseguir executá-la com alta confiabilidade.

### LLM-2 — Moderada

A tarefa envolve algumas relações entre componentes, mas possui:

- escopo claro;
- decisões importantes definidas;
- critérios objetivos;
- contexto suficiente.

Ainda deve ser adequada para uma LLM básica.

### LLM-3 — Complexa

A tarefa exige:

- contexto amplo;
- múltiplos componentes;
- integração relevante;
- decisões importantes.

Deve ser subdividida sempre que possível.

### LLM-4 — Alta complexidade

A tarefa depende fortemente de:

- julgamento arquitetural;
- investigação complexa;
- decisões abertas;
- alterações sistêmicas.

Não deve permanecer como tarefa direta de implementação sem justificativa.

### LLM-5 — Decisão ou investigação

A tarefa representa principalmente:

- descoberta;
- decisão estratégica;
- arquitetura indefinida;
- investigação aberta;
- julgamento humano relevante.

Sempre que possível, execute primeiro a decisão ou descoberta e transforme seu resultado em novas tarefas `LLM-1` ou `LLM-2`.

### Regra de decomposição

Antes de manter uma tarefa `LLM-3` ou superior, tente:

- subdividir;
- reduzir escopo;
- explicitar decisões;
- resolver ambiguidades;
- transformar incertezas em tarefas anteriores de descoberta.

Pergunte:

> Esta tarefa é realmente complexa ou está apenas mal decomposta ou insuficientemente especificada?

Não fragmente artificialmente uma alteração coerente apenas para reduzir a classificação.

---

## 5. Conteúdo mínimo de uma tarefa

Cada tarefa deve conter:

### ID

Identificador MEDE definitivo.

### Título

Curto, específico e orientado ao resultado.

### Objetivo

O resultado que a tarefa deve produzir.

### Contexto

Somente o contexto necessário para execução correta.

### Descrição

O trabalho esperado, seus limites e o comportamento resultante.

### Escopo técnico provável

Quando conhecido:

- componentes;
- módulos;
- serviços;
- APIs;
- persistência;
- frontend;
- backend;
- infraestrutura;
- integrações.

Não invente nomes de arquivos inexistentes apenas para parecer mais detalhado.

### Requisitos relacionados

Referências aos requisitos ou capacidades relevantes.

### Dependências

IDs MEDE das tarefas predecessoras.

Use `Nenhuma` quando não houver dependências.

### Estimativa

Esforço em horas.

Nenhuma tarefa pode ultrapassar 6 horas.

### Complexidade para LLM

Informe:

- classificação `LLM-1` a `LLM-5`;
- justificativa resumida.

### Critérios de aceite

Condições objetivas e verificáveis.

### Testes esperados

Quando aplicável:

- unitários;
- integração;
- contrato;
- funcionais;
- E2E.

### Validação

Como confirmar que a tarefa foi concluída corretamente.

---

## 6. Testes fazem parte da implementação

Não utilize o modelo:

`implementar tudo → testar tudo`

Os testes devem acompanhar progressivamente a implementação.

Uma capacidade só deve ser considerada concluída quando estiver implementada e validada.

### Testes unitários

Priorize:

- regras de negócio;
- cálculos;
- validações;
- transformações;
- algoritmos;
- lógica relevante.

Evite testes artificiais para código trivial.

### Testes de integração

Priorize:

- banco de dados;
- APIs;
- persistência;
- autenticação;
- autorização;
- filas;
- cache;
- serviços;
- integrações;
- comunicação entre componentes.

Prefira dependências reais em containers quando tecnicamente viável.

### Testes E2E

Utilize para:

- fluxos críticos;
- principais jornadas;
- capacidades de maior valor;
- integrações de ponta a ponta.

Não deixe todos os testes E2E para o final.

Sempre que uma fatia vertical relevante estiver funcional, planeje sua validação E2E na mesma sprint ou na primeira oportunidade tecnicamente possível.

---

## 7. Cobertura de testes

Quando a stack permitir, meça cobertura.

A porcentagem de cobertura não deve ser o único indicador de qualidade.

Priorize cobertura relevante em:

- regras de negócio;
- componentes críticos;
- caminhos principais;
- condições de erro;
- segurança.

Se já houver meta definida, respeite-a.

Se não houver, proponha uma meta razoável e identifique-a como recomendação.

Não crie testes sem valor apenas para aumentar percentual.

---

## 8. Docker e ambientes

Docker é a estratégia preferencial para:

- ambiente de desenvolvimento;
- infraestrutura local;
- bancos;
- serviços auxiliares;
- testes de integração;
- testes E2E.

Os ambientes devem ser, sempre que possível:

- reproduzíveis;
- automatizados;
- isolados;
- descartáveis.

Planeje quando aplicável:

- Dockerfiles;
- Docker Compose;
- redes;
- volumes;
- health checks;
- preparação de dados;
- limpeza automática.

Evite dependências configuradas manualmente na máquina local quando puderem ser containerizadas.

---

## 9. Uso de máquinas virtuais

Utilize VMware apenas quando Docker não puder reproduzir adequadamente a condição necessária.

Exemplos:

- sistema operacional específico;
- software não containerizável;
- comportamento de máquina completa;
- instalação real de sistema;
- condição técnica impossível de reproduzir adequadamente em containers.

Quando uma VM for necessária, planeje também:

- provisionamento;
- configuração;
- automação;
- dados de teste;
- execução;
- coleta de resultados;
- restauração ou limpeza.

Não utilize VM quando Docker for suficiente.

---

## 10. Qualidade contínua

Introduza cedo, quando aplicável:

- formatação;
- lint;
- type checking;
- análise estática;
- validação de build;
- testes automatizados;
- cobertura;
- análise de dependências;
- verificações de segurança;
- CI.

Não deixe a infraestrutura básica de qualidade apenas para o final do projeto.

---

## 11. Requisitos não funcionais

Requisitos não funcionais relevantes devem ser transformados em trabalho concreto de implementação, configuração, teste ou validação.

Considere principalmente:

- segurança;
- autenticação;
- autorização;
- privacidade;
- desempenho;
- escalabilidade;
- disponibilidade;
- resiliência;
- observabilidade;
- auditoria;
- backup;
- recuperação;
- acessibilidade;
- compatibilidade.

Sempre que possível, associe uma forma objetiva de validação.

---

## 12. Ordem preferencial de execução

Considere, em geral:

1. decisões realmente bloqueantes;
2. estrutura mínima necessária;
3. ambiente reproduzível;
4. qualidade básica automatizada;
5. riscos técnicos críticos;
6. primeira fatia vertical funcional;
7. evolução progressiva das capacidades.

Não construa antecipadamente toda a infraestrutura ou todas as camadas quando ainda não forem necessárias.

Prefira desenvolvimento vertical.

---

## 13. Definição de pronto

### Tarefa concluída

Uma tarefa só está concluída quando:

- a implementação estiver concluída;
- os critérios de aceite forem atendidos;
- os testes previstos estiverem implementados;
- os testes estiverem passando;
- a integração estiver validada;
- o resultado puder ser verificado;
- a documentação técnica necessária estiver atualizada, quando aplicável.

### Sprint concluída

Uma sprint só está concluída quando:

- as tarefas obrigatórias estiverem concluídas;
- o entregável estiver demonstrável ou verificável;
- os testes relevantes estiverem passando;
- o sistema continuar executável.

### Épico concluído

Um épico só está concluído quando:

- o valor proposto estiver disponível;
- o fluxo relevante funcionar de ponta a ponta;
- os critérios de conclusão forem atendidos;
- houver forma objetiva de validação.

---

## 14. Estimativas

Estime individualmente todas as tarefas.

Consolide:

- esforço por sprint;
- esforço por épico;
- esforço total.

Não ajuste artificialmente estimativas para caber em prazo ou orçamento.

Não confunda esforço total com duração de calendário.

Considere paralelismo somente quando as dependências permitirem execução simultânea real.

---

## 15. Revisão final do planejamento

Antes de finalizar um plano, confirme que:

- todo o escopo conhecido está coberto;
- requisitos relevantes possuem trabalho correspondente;
- nenhuma tarefa ultrapassa 6 horas;
- tarefas complexas foram decompostas quando possível;
- a maioria das tarefas é `LLM-1` ou `LLM-2`;
- os IDs MEDE são válidos e únicos;
- as dependências são coerentes e não circulares;
- os épicos representam valor entregável;
- as sprints possuem resultados verificáveis;
- os testes acompanham a implementação;
- fluxos críticos possuem E2E;
- Docker é preferido sobre VM;
- ambientes de teste são reproduzíveis;
- o esforço total corresponde à soma das tarefas.

Use como teste final:

> Uma LLM básica, recebendo uma tarefa por vez, acesso ao repositório e à documentação, conseguiria executar a maior parte do projeto sem redesenhar a solução ou reinterpretar o escopo?

Quando a resposta for negativa para uma tarefa, revise sua decomposição antes de considerá-la pronta para execução.
