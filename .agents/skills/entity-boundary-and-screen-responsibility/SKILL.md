---
name: entity-boundary-and-screen-responsibility
description: Use when designing or reviewing screens, routes, modules, or flows that may be mixing multiple business entities or responsibilities, such as clients and projects in the same screen. Enforces one primary entity per screen and clear boundaries between related entities.
---

# Skill: Entity Boundary & Screen Responsibility

## Objetivo

Garantir que cada tela, fluxo e módulo do sistema tenha responsabilidade clara, evitando interfaces confusas que misturam entidades, objetivos e operações sem critério.

Esta skill deve ser aplicada em qualquer revisão de produto, frontend, arquitetura de informação, modelagem de domínio ou definição de telas.

## Problema que esta skill evita

Sistemas administrativos frequentemente ficam confusos quando uma tela tenta resolver muitos objetivos ao mesmo tempo.

Exemplo típico:

```text
Uma tela chamada Clientes e Projetos que tenta cadastrar clientes, projetos, vínculos, responsáveis e status no mesmo lugar.
```

Esse tipo de tela gera problemas:

- o usuário não entende o objetivo principal;
- a navegação fica confusa;
- os formulários ficam grandes demais;
- a manutenção do código piora;
- a validação fica complexa;
- as permissões ficam ambíguas;
- os testes ficam frágeis;
- o domínio do produto fica mal representado.

## Regra principal

Cada tela deve ter uma responsabilidade principal clara.

Uma tela pode exibir informações relacionadas, mas não deve assumir o cadastro completo de múltiplas entidades principais ao mesmo tempo.

## Entidade principal da tela

Toda tela administrativa deve responder claramente:

```text
Qual entidade ou fluxo esta tela gerencia?
```

Exemplos:

- Clientes;
- Projetos;
- Usuários;
- Perfis;
- Permissões;
- Produtos;
- Contratos;
- Pedidos;
- Turmas;
- Alunos;
- Cursos;
- Matrículas.

Se a resposta tiver “e”, “com”, “junto com” ou múltiplos conceitos, a tela provavelmente está acumulando responsabilidades.

Exemplo suspeito:

```text
Clientes e Projetos
Usuários e Permissões
Produtos e Categorias
Cursos e Turmas e Alunos
```

## Diferença entre relação e mistura de responsabilidade

Entidades podem se relacionar. Isso não significa que devem ser gerenciadas integralmente na mesma tela.

### Correto

Na tela de Projetos:

- selecionar um Cliente existente;
- exibir nome do Cliente;
- filtrar projetos por Cliente;
- mostrar resumo do Cliente;
- permitir navegação para detalhes do Cliente.

### Incorreto

Na tela de Projetos:

- cadastrar todos os dados completos do Cliente;
- editar Cliente como fluxo principal;
- remover Cliente;
- gerenciar contatos, contratos e dados financeiros do Cliente dentro do formulário de Projeto.

## Regras de composição

Uma tela pode conter dados relacionados quando eles forem auxiliares à entidade principal.

Exemplo:

Na tela de Projeto, é aceitável exibir:

- cliente associado;
- responsável;
- status;
- datas;
- tarefas resumidas;
- últimos eventos;
- indicadores do projeto.

Mas a gestão completa dessas entidades deve ficar em telas próprias, quando elas tiverem ciclo de vida próprio.

## Critério de ciclo de vida próprio

Uma entidade deve ter tela própria quando possuir pelo menos uma das características abaixo:

- pode existir independentemente da entidade atual;
- tem criação, edição e remoção próprias;
- tem permissões próprias;
- tem histórico próprio;
- tem status próprio;
- tem responsáveis próprios;
- aparece em relatórios próprios;
- é usada por várias partes do sistema;
- tem regras de negócio próprias;
- tem volume suficiente para busca, filtro e listagem.

Exemplo:

Cliente tem ciclo de vida próprio.
Projeto tem ciclo de vida próprio.
Logo, Cliente e Projeto devem ter telas próprias.

## Padrão recomendado

### Para entidade independente

Criar tela própria de cadastro.

Exemplo:

```text
/clientes
/projetos
/usuarios
/perfis
```

### Para relacionamento simples

Usar select, autocomplete, combobox ou lookup.

Exemplo:

```text
No formulário de Projeto, selecionar Cliente.
```

### Para criação rápida auxiliar

Permitir ação secundária, sem substituir o cadastro completo.

Exemplo:

```text
No formulário de Projeto, botão “Criar cliente rápido”.
```

Esse fluxo deve pedir apenas os campos mínimos e depois retornar ao cadastro principal.

### Para relacionamento complexo

Usar aba, subpágina ou área dedicada, desde que a entidade principal continue clara.

Exemplo:

```text
/projetos/:id/tarefas
/projetos/:id/membros
/projetos/:id/documentos
```

## Sinais de alerta

Revisar a tela quando aparecerem os seguintes sinais:

- o título possui múltiplas entidades;
- o formulário ficou grande demais;
- existem muitos botões principais;
- ações de entidades diferentes aparecem com o mesmo peso visual;
- o usuário precisa entender várias regras antes de salvar;
- a tela tem mais de uma tabela principal;
- permissões de entidades diferentes se misturam;
- os nomes das rotas são genéricos;
- o componente principal tem responsabilidades demais;
- testes da tela precisam preparar muitos domínios diferentes.

## Decisões de design de tela

Ao projetar uma tela, seguir esta ordem:

1. Identificar a entidade ou fluxo principal.
2. Identificar entidades relacionadas.
3. Separar o que é gestão principal do que é referência.
4. Definir se relações serão select, autocomplete, lookup, aba, subpágina ou tela própria.
5. Garantir que a ação principal da tela pertence à entidade principal.
6. Garantir que a rota representa a responsabilidade da tela.

## Exemplos

### Clientes e Projetos

Incorreto:

```text
Tela: Clientes e Projetos
Objetivo: cadastrar clientes e projetos na mesma tela.
```

Correto:

```text
Tela: Clientes
Objetivo: gerenciar clientes.

Tela: Projetos
Objetivo: gerenciar projetos.

No formulário de Projeto:
- selecionar Cliente existente;
- opcionalmente criar Cliente rápido;
- abrir detalhes do Cliente em link separado.
```

### Usuários e Permissões

Incorreto:

```text
Tela: Usuários e Permissões
Objetivo: cadastrar usuários, perfis, permissões e regras de acesso no mesmo formulário.
```

Correto:

```text
Tela: Usuários
Objetivo: gerenciar usuários e associar perfis.

Tela: Perfis
Objetivo: gerenciar perfis.

Tela: Permissões
Objetivo: gerenciar permissões ou matriz de acesso.
```

### Produtos e Categorias

Incorreto:

```text
Tela: Produtos
Objetivo: cadastrar produto e gerenciar toda a árvore de categorias no mesmo formulário.
```

Correto:

```text
Tela: Produtos
Objetivo: gerenciar produtos e selecionar categoria.

Tela: Categorias
Objetivo: gerenciar categorias.
```

## Impacto na arquitetura frontend

A separação de responsabilidade deve refletir no código.

Evitar:

- componentes gigantes;
- tela com múltiplos services não relacionados;
- mutations de entidades diferentes no mesmo componente principal;
- formulários com schemas de múltiplas entidades independentes;
- rotas genéricas;
- nomes vagos como `ManagementPage`, `AdminScreen`, `GeneralForm`.

Preferir:

- componentes por entidade;
- hooks por domínio;
- schemas por formulário;
- services por recurso;
- rotas explícitas;
- componentes menores e testáveis.

## Critérios de aceite

Uma tela passa nesta skill quando:

- possui uma entidade ou fluxo principal claro;
- o título representa essa responsabilidade;
- a rota representa essa responsabilidade;
- ações principais pertencem à entidade principal;
- entidades relacionadas aparecem como referência, seleção ou fluxo auxiliar;
- entidades com ciclo de vida próprio possuem tela própria;
- a tela não mistura cadastros independentes;
- o código não concentra múltiplos domínios sem necessidade;
- permissões e validações não ficam ambíguas.

## Checklist de revisão

Antes de aprovar a tela, verificar:

- [ ] A tela possui uma única responsabilidade principal.
- [ ] A entidade principal está clara no título.
- [ ] A rota está coerente com a entidade ou fluxo.
- [ ] As ações principais pertencem à entidade principal.
- [ ] Entidades relacionadas não viraram cadastros completos dentro da tela.
- [ ] Entidades com ciclo de vida próprio possuem tela própria.
- [ ] Relacionamentos simples usam select, autocomplete ou lookup.
- [ ] Criação rápida, quando existir, é auxiliar e limitada.
- [ ] A tela não possui múltiplas tabelas principais sem justificativa.
- [ ] O código está separado por domínio ou recurso.
- [ ] A tela é compreensível sem explicação externa.
