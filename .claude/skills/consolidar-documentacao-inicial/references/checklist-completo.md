# Checklist Completo — Documentação Inicial do Projeto

Esta é a versão ampla e exaustiva das regras usadas pelo skill `consolidar-documentacao-inicial`.
Consulte este arquivo quando precisar do detalhamento completo de uma seção (visão, escopo,
usuários/atores, requisitos funcionais, regras de negócio, requisitos não funcionais, arquitetura,
tecnologias, dados/domínio, integrações, fluxos, testes/qualidade, desenvolvimento/operação,
prazo/esforço/custo, riscos/pendências) ou da checklist de revisão final item a item.
O SKILL.md já resume o fluxo essencial; use esta referência para aprofundar, não como ponto de partida.

---

Chegamos a uma definição suficientemente madura do projeto.

Agora consolide todo o conhecimento relevante desta conversa em uma documentação inicial completa do projeto, criando os arquivos no diretório corrente.

Esta documentação representa a definição do projeto antes do início da implementação.

Ela será utilizada posteriormente como entrada para outros processos de engenharia, inclusive automações e ferramentas que irão transformar esse material em documentação estruturada e padronizada. Portanto, esta documentação inicial poderá ser descartada posteriormente.

Neste momento, o formato documental é menos importante do que a preservação completa, clara, coerente e operacional do conhecimento adquirido durante esta conversa.

# Objetivo principal

Crie um pacote documental que possa ser entregue a uma pessoa ou agente de LLM que não participou desta conversa e que permita:

* compreender completamente o projeto;
* entender o problema que será resolvido;
* compreender a solução planejada;
* saber o que precisa ser entregue;
* conhecer o escopo e seus limites;
* identificar os requisitos funcionais conhecidos;
* identificar os requisitos não funcionais conhecidos;
* compreender as principais regras de negócio;
* conhecer as tecnologias escolhidas;
* compreender a arquitetura planejada;
* conhecer as integrações e dependências externas;
* compreender as expectativas de qualidade;
* conhecer as expectativas de prazo, custo e esforço já discutidas;
* estimar o projeto;
* decompor o projeto em épicos, sprints e tarefas;
* implementar o projeto completo com poucas ou nenhuma pergunta adicional sobre assuntos que já tenham sido discutidos.

Considere como teste principal de qualidade:

> Se todo o histórico desta conversa desaparecesse e apenas os documentos criados permanecessem, um desenvolvedor sênior experiente conseguiria compreender, estimar, planejar e implementar o projeto completo com alto grau de confiança?

Se a resposta for negativa, a documentação ainda não está suficientemente completa.

# Fonte de conhecimento

Utilize toda a conversa anterior como fonte de conhecimento.

Não produza um resumo cronológico da conversa.

Faça uma consolidação do estado final do entendimento do projeto.

Extraia, normalize e organize:

* decisões tomadas;
* requisitos identificados;
* funcionalidades;
* regras;
* restrições;
* premissas;
* arquitetura;
* tecnologias;
* expectativas;
* riscos;
* estimativas discutidas;
* decisões ainda pendentes.

Quando uma decisão mais recente substituir uma decisão anterior, documente a decisão atual.

Não preserve discussões intermediárias ou alternativas descartadas, exceto quando elas forem importantes para compreender uma restrição, decisão ou risco existente.

# Escopo da documentação

A documentação deve representar todo o projeto atualmente planejado.

Não documente apenas:

* o MVP;
* a primeira sprint;
* a primeira versão;
* a primeira entrega;

a menos que a própria conversa tenha definido explicitamente que esse é o escopo completo do projeto.

Quando existirem fases, versões, MVP, entregas intermediárias ou evolução posterior planejada, registre claramente a relação entre elas.

# Nível de detalhe

A documentação deve ser completa, mas não excessivamente longa, burocrática ou redundante.

Não tente antecipar cada linha de código.

Não é necessário eliminar completamente a necessidade de decisões técnicas durante a implementação.

Um desenvolvedor experiente poderá tomar decisões locais de baixo impacto durante a execução, desde que essas decisões:

* não alterem requisitos;
* não alterem comportamentos esperados;
* não modifiquem o escopo;
* não alterem contratos relevantes;
* não violem decisões arquiteturais importantes;
* não criem impactos significativos em prazo ou custo;
* não comprometam requisitos não funcionais.

Todas as decisões conhecidas que possam afetar significativamente:

* produto;
* comportamento;
* arquitetura;
* segurança;
* dados;
* integrações;
* desempenho;
* operação;
* prazo;
* custo;

devem estar documentadas.

O objetivo é permitir execução rápida com o mínimo possível de interrupções para esclarecimentos.

# Não invente requisitos

Não apresente como decisão ou requisito algo que não possua sustentação na conversa.

Quando encontrar uma lacuna necessária para a execução, classifique-a adequadamente.

## Decisão local de baixo impacto

Quando for uma decisão técnica localizada e facilmente reversível, você pode registrar uma recomendação ou premissa razoável.

Deixe explícito que se trata de uma recomendação ou premissa.

## Decisão relevante ainda não tomada

Registre como:

`PENDENTE`

Explique:

* o que precisa ser decidido;
* por que a decisão importa;
* qual impacto pode produzir;
* qual opção você recomenda, caso exista uma recomendação suficientemente segura.

Não transforme automaticamente a recomendação em decisão.

## Informação provavelmente inferível

Quando uma informação puder ser deduzida com alta confiança a partir de outras decisões já tomadas, você pode consolidá-la, mas deixe explícita a premissa quando ela tiver impacto significativo.

# Conteúdo mínimo obrigatório

Considerando todos os documentos em conjunto, cubra obrigatoriamente os assuntos abaixo quando forem aplicáveis ao projeto.

## 1. Visão geral

Documente:

* nome do projeto;
* descrição;
* contexto;
* problema;
* motivação;
* proposta de solução;
* objetivos;
* resultados esperados;
* benefícios esperados.

## 2. Escopo

Documente:

* escopo completo conhecido;
* capacidades principais;
* funcionalidades;
* entregas esperadas;
* fronteiras do sistema;
* itens fora do escopo;
* premissas;
* restrições;
* dependências externas.

Quando houver fases ou versões, descreva como o escopo se distribui entre elas.

## 3. Usuários e atores

Documente, quando aplicável:

* tipos de usuário;
* atores internos;
* atores externos;
* responsabilidades;
* necessidades;
* permissões;
* níveis de acesso.

## 4. Requisitos funcionais

Consolide todos os requisitos funcionais conhecidos para o projeto inteiro.

Para cada requisito relevante, deixe suficientemente claro:

* o comportamento esperado;
* o ator envolvido;
* as entradas relevantes;
* o resultado esperado;
* as principais regras;
* as exceções importantes;
* as dependências conhecidas.

Não deixe comportamentos importantes apenas implícitos.

## 5. Regras de negócio

Documente todas as regras de negócio identificadas que possam afetar:

* implementação;
* comportamento;
* validação;
* integração;
* dados.

## 6. Requisitos não funcionais

Documente os requisitos conhecidos relacionados, quando aplicáveis, a:

* segurança;
* autenticação;
* autorização;
* privacidade;
* desempenho;
* escalabilidade;
* disponibilidade;
* confiabilidade;
* resiliência;
* observabilidade;
* auditoria;
* backup;
* recuperação;
* compatibilidade;
* acessibilidade;
* manutenibilidade;
* testabilidade;
* implantação;
* operação.

Diferencie claramente:

* requisito confirmado;
* expectativa;
* recomendação;
* premissa.

## 7. Arquitetura planejada

Documente:

* visão geral da solução;
* principais componentes;
* responsabilidades;
* fronteiras entre componentes;
* comunicação;
* fluxos técnicos importantes;
* frontend;
* backend;
* persistência;
* armazenamento;
* cache;
* filas ou mensageria;
* processamento assíncrono;
* integrações;
* autenticação;
* autorização;
* infraestrutura;
* implantação;
* observabilidade.

Inclua diagramas Mermaid quando eles realmente melhorarem a compreensão.

## 8. Tecnologias

Registre todas as tecnologias definidas ou planejadas, incluindo quando aplicável:

* linguagens;
* frameworks;
* bibliotecas principais;
* bancos de dados;
* mecanismos de armazenamento;
* infraestrutura;
* containers;
* ferramentas de desenvolvimento;
* ferramentas de build;
* ferramentas de teste;
* ferramentas de observabilidade;
* serviços externos.

Para cada tecnologia relevante, explique brevemente sua função no projeto.

Não transforme a documentação em um tutorial das tecnologias.

## 9. Dados e domínio

Documente, quando aplicável:

* principais conceitos de domínio;
* entidades;
* relacionamentos;
* informações persistidas;
* origem dos dados;
* ciclo de vida;
* integridade;
* consistência;
* retenção;
* requisitos relevantes de dados.

Não invente antecipadamente tabelas, colunas ou detalhes físicos ainda não definidos.

## 10. Integrações e contratos

Documente:

* sistemas externos;
* APIs;
* serviços de terceiros;
* protocolos;
* formatos;
* principais contratos;
* dependências;
* limitações conhecidas.

## 11. Fluxos principais

Descreva as principais jornadas e fluxos necessários para compreender o funcionamento do sistema.

Dê atenção especial aos fluxos de ponta a ponta que atravessam múltiplos componentes e representam valor real para o usuário ou cliente.

## 12. Testes e qualidade

Documente a estratégia planejada para:

* testes unitários;
* testes de integração;
* testes funcionais;
* testes de contrato;
* testes E2E;
* cobertura;
* ambientes de teste;
* critérios gerais de qualidade.

Quando existirem requisitos críticos, indique como eles deverão ser validados.

## 13. Desenvolvimento e operação

Documente o que for conhecido sobre:

* desenvolvimento local;
* Docker;
* ambientes;
* configuração;
* secrets;
* infraestrutura;
* CI/CD;
* deploy;
* monitoramento;
* logs;
* métricas;
* manutenção.

## 14. Prazo, esforço, custo e expectativas

Preserve todas as informações já discutidas sobre:

* prazo total;
* esforço;
* custo;
* orçamento;
* equipe;
* composição da equipe;
* restrições de prazo;
* restrições financeiras;
* fases;
* marcos;
* prioridades;
* expectativas de entrega.

Não invente estimativas que não tenham sido realizadas anteriormente.

Quando uma estimativa ainda precisar ser produzida, registre isso explicitamente.

## 15. Riscos, pendências e incertezas

Consolide:

* riscos conhecidos;
* decisões pendentes;
* hipóteses relevantes;
* incertezas;
* dependências críticas.

Diferencie:

* bloqueadores que precisam ser resolvidos antes da implementação;
* decisões que podem ser tomadas durante a execução sem impacto significativo.

# Arquivos obrigatórios

Crie no mínimo:

1. `README.md`
2. `visao-escopo.md`
3. `arquitetura.md`
4. `spec-driven.md`

Você pode criar documentos adicionais apenas quando isso melhorar significativamente a compreensão ou evitar que um dos documentos obrigatórios se torne excessivamente grande.

Não pulverize a documentação em muitos arquivos.

# Responsabilidade dos documentos

## `README.md`

Deve ser a porta de entrada do projeto.

Uma pessoa deve conseguir compreender rapidamente:

* o que será construído;
* por que será construído;
* para quem;
* principais capacidades;
* escopo em alto nível;
* tecnologias principais;
* arquitetura em alto nível;
* expectativas gerais do projeto;
* localização das informações detalhadas.

Não duplique integralmente os demais documentos.

## `visao-escopo.md`

Deve concentrar principalmente:

* visão;
* problema;
* objetivos;
* usuários;
* atores;
* escopo;
* funcionalidades;
* requisitos funcionais;
* regras de negócio;
* requisitos não funcionais;
* entregas;
* fases;
* fora do escopo;
* premissas;
* restrições;
* prazo;
* esforço;
* custo;
* expectativas;
* riscos;
* pendências.

## `arquitetura.md`

Deve concentrar principalmente:

* solução técnica planejada;
* componentes;
* responsabilidades;
* fronteiras;
* tecnologias;
* dados;
* integrações;
* infraestrutura;
* segurança;
* comunicação;
* deploy;
* observabilidade;
* testes;
* principais decisões técnicas.

## `spec-driven.md`

Este documento possui uma finalidade operacional específica.

Ele será utilizado posteriormente como fonte para gerar o arquivo `spec.md`, consumido por um harness genérico de implementação.

O `spec-driven.md` deve funcionar como uma representação estruturada e suficientemente precisa do projeto para permitir a geração posterior de uma especificação operacional.

Ele deve servir como ponte entre:

`definição do projeto → especificação → planejamento → implementação`

Consolide nele, de forma especialmente adequada para consumo por outra LLM:

* capacidades;
* comportamentos esperados;
* requisitos funcionais;
* requisitos não funcionais;
* regras de negócio;
* fluxos;
* restrições;
* critérios de aceite;
* condições de erro relevantes;
* dependências;
* arquitetura relevante para implementação;
* componentes;
* contratos;
* integrações;
* dados;
* requisitos técnicos;
* condições necessárias para considerar o sistema corretamente implementado.

Não é necessário que o `spec-driven.md` possua o formato final esperado pelo harness.

Seu objetivo é preservar todo o conhecimento necessário para posteriormente gerar um `spec.md` preciso.

O agente que gerar o `spec.md` posteriormente não deve precisar acessar esta conversa original.

# Consistência entre os documentos

Evite duplicação excessiva.

Quando necessário, utilize referências entre documentos.

Entretanto, cada documento deve continuar compreensível dentro de sua responsabilidade.

Utilize terminologia consistente para:

* componentes;
* entidades;
* funcionalidades;
* tecnologias;
* conceitos de domínio.

Não utilize nomes diferentes para representar o mesmo conceito sem explicar explicitamente a relação.

# Revisão obrigatória

Antes de finalizar:

1. releia todo o contexto relevante da conversa;
2. confirme que as decisões finais substituíram corretamente alternativas anteriores;
3. verifique se alguma decisão importante foi omitida;
4. verifique se todos os requisitos funcionais conhecidos estão representados;
5. verifique se todos os requisitos não funcionais relevantes estão representados;
6. verifique se todas as regras de negócio conhecidas estão representadas;
7. verifique se todas as tecnologias escolhidas estão registradas;
8. verifique se todas as integrações relevantes estão registradas;
9. verifique se a arquitetura está suficientemente clara;
10. verifique se as expectativas de entrega estão claras;
11. verifique se prazo, custo e esforço discutidos foram preservados;
12. elimine contradições;
13. elimine redundâncias desnecessárias;
14. confirme que pendências não foram apresentadas como decisões;
15. confirme que existem informações suficientes para estimar o projeto;
16. confirme que existem informações suficientes para decompor o projeto em tarefas;
17. confirme que um desenvolvedor experiente conseguiria implementar o projeto completo fazendo poucas perguntas adicionais;
18. confirme que outra LLM conseguiria gerar um `spec.md` adequado sem acesso à conversa original.

Faça uma última revisão usando esta pergunta:

> Entregando somente este conjunto de arquivos para uma equipe experiente, ela compreenderia o que construir, por que construir, como a solução foi planejada e quais resultados precisam ser entregues?

Se existirem lacunas relevantes que possam ser resolvidas a partir da própria conversa, corrija-as antes de finalizar.

# Resultado final

Crie efetivamente os documentos no diretório corrente.

Não implemente código nesta etapa.

Ao terminar, apresente somente:

* arquivos criados;
* finalidade de cada arquivo em uma frase;
* pendências realmente importantes que ainda possam alterar significativamente a execução do projeto.
