---
name: consolidar-documentacao-inicial
description: Use este skill sempre que a definição de um projeto tiver amadurecido em conversa (ou existirem documentos soltos sobre ele) e o usuário pedir para consolidar esse conhecimento em documentação inicial, ANTES de qualquer implementação começar. Dispare para pedidos como "consolide a documentação do projeto", "crie a documentação inicial", "gere o README, visão e escopo, arquitetura e spec-driven", "documente o que decidimos até agora", "chegamos a uma definição madura do projeto, documente" ou qualquer solicitação para transformar conversa + documentos soltos em README.md, visao-escopo.md, arquitetura.md e spec-driven.md prontos para virar entrada do MEDE-CLI. NÃO use para atualizar documentação de um projeto já em implementação, nem para gerar plano de tarefas/backlog (isso é o skill planejar-tarefas-mede).
---

# Consolidar Documentação Inicial do Projeto

Este skill transforma o conhecimento disperso sobre um projeto — a conversa atual, documentos soltos anexados, decisões tomadas ao longo do tempo — em um pacote de documentação inicial coeso, que sobrevive à conversa e permite que qualquer pessoa ou agente de LLM entenda, estime, planeje e implemente o projeto sem precisar reabrir o histórico.

Esta documentação é **temporária e operacional**: depois será usada como entrada para o MEDE-CLI e para o skill `planejar-tarefas-mede`. Priorize completude, clareza e consistência — não formalismo documental.

Para o checklist exaustivo de conteúdo obrigatório por seção (usuários/atores, RF, RN, RNF, arquitetura, dados, integrações, testes, operação, prazo/custo/equipe, riscos), consulte `references/checklist-completo.md`. Use este SKILL.md para o fluxo geral e recorra à referência quando precisar confirmar se cobriu algo com profundidade suficiente.

## Teste de qualidade principal

> Se todo o histórico desta conversa desaparecesse e apenas os documentos criados permanecessem, um desenvolvedor sênior experiente conseguiria compreender, estimar, planejar e implementar o projeto completo com alto grau de confiança?

Se a resposta for negativa, a documentação ainda não está pronta.

## Fonte de conhecimento

Use toda a conversa disponível (e quaisquer documentos anexados pelo usuário) como fonte. **Não** produza um resumo cronológico. Consolide apenas o **estado final** das decisões:

- Extraia e normalize: decisões tomadas, requisitos, funcionalidades, regras, restrições, premissas, arquitetura, tecnologias, expectativas, riscos, estimativas discutidas, decisões pendentes.
- Quando uma decisão recente substituir uma anterior, documente só a atual.
- Remova alternativas descartadas e discussões intermediárias, exceto quando forem necessárias para explicar uma restrição, decisão ou risco existente.
- **Não invente requisitos ou decisões.**

## Escopo da documentação

Documente **todo o projeto planejado**, não apenas o MVP ou a primeira entrega — a menos que a conversa tenha definido explicitamente que esse é o escopo total. Se existirem fases, versões, MVP ou evolução posterior, registre claramente a relação entre elas.

## Nível de detalhe

Completo, mas não burocrático nem redundante. Não antecipe cada linha de código. Um desenvolvedor experiente pode tomar decisões locais de baixo impacto durante a execução, desde que elas não alterem requisitos, comportamento, escopo, contratos, decisões arquiteturais, prazo/custo ou requisitos não funcionais relevantes. Tudo que puder afetar significativamente produto, comportamento, arquitetura, segurança, dados, integrações, desempenho, operação, prazo ou custo deve estar documentado.

## Tratamento de lacunas

Quando faltar uma decisão:

- **Decisão local, reversível e de baixo impacto** → registre como premissa ou recomendação, deixando explícito que é uma suposição sua.
- **Decisão com impacto relevante ainda não tomada** → registre como `PENDENTE`, explicando o que precisa ser decidido, por que importa, qual impacto pode gerar, e uma recomendação quando houver uma segura. Nunca transforme a recomendação em decisão automaticamente.
- **Informação inferível com alta confiança** a partir de outras decisões → pode consolidar, mas deixe a premissa explícita se tiver impacto significativo.

## Arquivos a criar

Crie, no diretório de saída, exatamente estes quatro arquivos (documentos adicionais só se isso evitar que um deles fique gigantesco — não pulverize):

### `README.md`
Porta de entrada do projeto. Uma pessoa deve entender rapidamente: o que será construído, por quê, para quem, principais capacidades, escopo em alto nível, tecnologias principais, arquitetura em alto nível, expectativas gerais e para onde ir para mais detalhe. Não duplique integralmente os outros documentos.

### `visao-escopo.md`
Concentra: visão, problema, objetivos, usuários/atores, escopo completo, funcionalidades, requisitos funcionais, regras de negócio, requisitos não funcionais, entregas, fases, fora do escopo, premissas, restrições, prazo, esforço, custo, equipe, expectativas, riscos e pendências.

### `arquitetura.md`
Concentra: solução técnica planejada, componentes, responsabilidades, fronteiras, tecnologias, dados, integrações, segurança, infraestrutura, comunicação, deploy, observabilidade, estratégia técnica de testes e principais decisões técnicas. Use Mermaid quando isso realmente melhorar a compreensão.

### `spec-driven.md`
Ponte entre `definição do projeto → especificação → planejamento → implementação`. Representação estruturada e precisa que outra LLM usará depois para gerar um `spec.md` consumido por um harness de implementação, **sem acessar esta conversa**. Inclua o contexto necessário para derivar: capacidades, requisitos e comportamentos, regras, restrições, fluxos, critérios de aceite, condições de erro relevantes, dependências, contratos e integrações, dados, arquitetura relevante para implementação, e condições necessárias para considerar o sistema corretamente implementado. Não precisa ter o formato final do harness — só precisa preservar o conhecimento.

## Consistência entre documentos

Evite duplicação excessiva; use referências cruzadas quando fizer sentido, mas cada documento deve continuar compreensível sozinho dentro de sua responsabilidade. Use terminologia consistente para componentes, entidades, funcionalidades, tecnologias e conceitos de domínio — nunca dois nomes diferentes para o mesmo conceito sem explicar a relação.

## Revisão obrigatória antes de finalizar

1. Releia todo o contexto relevante disponível.
2. Confirme que decisões finais substituíram corretamente alternativas anteriores.
3. Verifique se alguma decisão importante foi omitida.
4. Verifique se todos os RF, RNF e regras de negócio conhecidos estão representados.
5. Verifique se tecnologias e integrações relevantes estão registradas.
6. Verifique se a arquitetura está suficientemente clara.
7. Verifique se prazo, custo e esforço discutidos foram preservados.
8. Elimine contradições e redundâncias desnecessárias.
9. Confirme que pendências não foram apresentadas como decisões.
10. Confirme que há informação suficiente para estimar e decompor o projeto em tarefas depois.
11. Confirme que outra LLM conseguiria gerar um `spec.md` adequado sem acessar a conversa original.

Pergunta final de checagem:

> Entregando somente este conjunto de arquivos para uma equipe experiente, ela compreenderia o que construir, por que construir, como a solução foi planejada e quais resultados precisam ser entregues?

Se houver lacunas relevantes resolvíveis a partir do próprio contexto disponível, corrija antes de finalizar.

## Execução

1. Verifique com o usuário (ou infira do contexto) o diretório onde os arquivos devem ser criados — no ambiente de chat, use `/mnt/user-data/outputs` como padrão se nada for informado.
2. Crie efetivamente os quatro arquivos. **Não implemente código nesta etapa.**
3. Apresente os arquivos ao usuário.
4. Ao finalizar, informe apenas: arquivos criados, finalidade de cada um em uma frase, e as pendências (`PENDENTE`) realmente importantes que ainda podem alterar significativamente a execução do projeto. Não narre todo o processo de revisão.
