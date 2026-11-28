---
name: standard-crud-screen
description: Use when creating, reviewing, or refactoring CRUD screens, registration screens, admin list pages, entity management pages, tables with filters, create/edit dialogs, row actions, pagination, loading states, empty states, and validation.
---

# Skill: Standard CRUD / Tela de Cadastro

## Objetivo

Padronizar todas as telas de cadastro do sistema para que sejam claras, previsíveis, reutilizáveis e adequadas a sistemas administrativos reais.

Esta skill deve ser aplicada sempre que o sistema possuir telas de gestão de entidades, como clientes, usuários, produtos, projetos, contratos, categorias, permissões, perfis, fornecedores, turmas, alunos, cursos, pedidos ou qualquer outra entidade administrativa.

## Definição de cadastro

Uma tela de cadastro é uma tela cujo objetivo principal é permitir:

- listar registros de uma entidade;
- buscar e filtrar registros;
- criar novo registro;
- editar registro existente;
- visualizar detalhes, quando necessário;
- remover, inativar ou arquivar registros;
- executar ações contextuais sobre registros.

## Regra principal

Toda tela de cadastro deve representar uma única entidade principal por vez.

Exemplos corretos:

- tela de Clientes gerencia clientes;
- tela de Projetos gerencia projetos;
- tela de Usuários gerencia usuários;
- tela de Produtos gerencia produtos.

Relacionamentos podem aparecer como referência, resumo ou ação secundária, mas não devem transformar a tela em um cadastro híbrido.

## Estrutura obrigatória da tela

Toda tela de cadastro deve conter as seguintes áreas.

### 1. Cabeçalho da página

O cabeçalho deve conter:

- título claro da entidade;
- descrição curta do propósito da tela, quando necessário;
- botão principal de ação.

Exemplos de botões principais:

- Novo Cliente;
- Novo Projeto;
- Novo Usuário;
- Novo Produto;
- Nova Categoria.

A ação principal deve ficar visível e não deve competir com ações secundárias.

### 2. Área de filtros

A área de filtros deve conter:

- campo de busca textual;
- filtros relevantes da entidade;
- botão para limpar filtros;
- indicação visual de filtros ativos, quando aplicável.

Filtros avançados podem ficar em:

- drawer;
- popover;
- painel expansível;
- área colapsável.

A área de filtros não deve poluir a tela nem ocupar mais espaço que a listagem principal sem necessidade.

### 3. Tabela principal

A tabela principal deve conter:

- colunas relevantes para a entidade;
- ordenação quando fizer sentido;
- filtros por coluna quando necessário;
- paginação;
- estado de carregamento;
- estado vazio;
- estado de erro;
- ações por linha alinhadas à direita.

Quando houver filtro por coluna, o título da coluna deve exibir um ícone de filtro alinhado à direita. Ao clicar no ícone, deve abrir um dropdown de filtragem adequado ao tipo da coluna.

Para colunas categóricas ou com domínio controlado, o dropdown deve seguir o padrão de seleção múltipla, similar ao Excel:

- lista de valores distintos da coluna;
- checkbox para cada valor;
- opção Selecionar todos;
- opção Inverter seleção;
- opção Limpar filtro;
- indicação visual de filtro ativo no cabeçalho da coluna.

Para colunas de texto livre, datas e números, o filtro deve usar controles apropriados:

- texto livre: busca parcial ou operadores como contém, começa com e termina com;
- datas: intervalo de datas, data inicial e data final;
- números: intervalo mínimo e máximo ou operadores como igual, maior que e menor que.

A filtragem por coluna não deve prejudicar a legibilidade da tabela nem substituir a busca geral da tela.

As colunas devem ser escolhidas com base na operação real do usuário, não apenas nos campos existentes no banco.

Exemplo para Clientes:

- Nome;
- Documento;
- Email;
- Telefone;
- Status;
- Criado em;
- Ações.

Exemplo para Projetos:

- Nome;
- Cliente;
- Status;
- Responsável;
- Data de início;
- Última atualização;
- Ações.

### 4. Ações por linha

Ações comuns:

- visualizar;
- editar;
- remover;
- inativar;
- arquivar;
- restaurar.

As ações devem usar ícones quando isso melhorar a leitura.

Ícones recomendados:

- visualizar: olho;
- editar: lápis;
- remover: lixeira;
- inativar: bloqueio ou círculo de pausa;
- restaurar: seta de retorno;
- abrir detalhes: seta ou ícone de página.

Ações destrutivas devem exigir confirmação.

Quando houver muitas ações, usar dropdown para evitar poluição visual.

### 5. Formulário de criação e edição

O formulário deve abrir em:

- dialog/modal para cadastros simples;
- drawer para cadastros médios;
- página dedicada para cadastros complexos.

A decisão deve considerar a complexidade da entidade.

Usar dialog/modal quando:

- houver poucos campos;
- o fluxo for rápido;
- não houver abas;
- não houver dependências complexas.

Usar drawer quando:

- houver quantidade média de campos;
- for útil manter a tabela visível no contexto;
- houver edição lateral rápida.

Usar página dedicada quando:

- houver muitos campos;
- houver abas;
- houver subentidades;
- houver upload de arquivos;
- houver histórico;
- houver regras complexas;
- houver workflow de aprovação.

## Validação

Todo formulário deve ter validação explícita.

Requisitos:

- usar React Hook Form;
- usar Zod;
- indicar campos obrigatórios;
- exibir erros próximos aos campos;
- bloquear envio inválido;
- bloquear duplo envio;
- indicar estado de salvamento;
- exibir feedback após sucesso ou erro.

## Estados obrigatórios

Toda tela de cadastro deve tratar os seguintes estados:

### Loading

Exibir skeleton, spinner ou estado visual adequado durante o carregamento.

### Empty state

Quando não houver registros, exibir mensagem útil.

Exemplo:

```text
Nenhum cliente encontrado.
Cadastre o primeiro cliente para começar.
```

Quando houver filtro aplicado:

```text
Nenhum cliente encontrado para os filtros informados.
Tente ajustar os filtros ou limpar a busca.
```

### Error state

Quando houver erro, exibir mensagem clara e, quando possível, botão de tentar novamente.

### Saving state

Durante criação ou edição, o botão de salvar deve indicar processamento e evitar novo envio.

### Delete confirmation

Antes de remover, inativar ou arquivar, exibir confirmação clara.

## Separação de entidades

Uma tela de cadastro não deve acumular entidades diferentes.

### Incorreto

- Tela “Clientes e Projetos” com cadastro completo das duas entidades.
- Tabela de clientes com formulário completo de projeto misturado.
- Tela de projetos que obriga cadastrar cliente inteiro no mesmo formulário.
- Tela de usuários misturada com permissões complexas sem separação de fluxo.

### Correto

- Tela de Clientes para gerir clientes.
- Tela de Projetos para gerir projetos.
- No Projeto, selecionar um Cliente existente.
- Em Projeto, permitir criação rápida de Cliente apenas como ação auxiliar, se isso for necessário para o fluxo.
- Em Usuários, permitir associação a Perfil, mas manter a gestão completa de Perfis em tela própria.

## Padrão visual mínimo

Toda tela de cadastro deve usar:

- componentes visuais consistentes;
- ícones em ações comuns;
- tabela legível;
- espaçamento adequado;
- botões com hierarquia visual;
- toasts para sucesso e erro;
- confirmação para ação destrutiva;
- labels claros;
- mensagens de erro compreensíveis.

A tela não deve parecer improvisada, crua ou confusa.

## Bibliotecas recomendadas

- shadcn/ui para componentes visuais;
- Tailwind CSS para layout e estilos;
- TanStack Table para tabela, ordenação, paginação e filtros;
- TanStack Query para carregamento, cache, invalidação e mutações;
- React Hook Form para formulários;
- Zod para validação;
- Lucide React para ícones;
- Sonner para notificações;
- Axios para comunicação HTTP, quando o projeto adotar cliente HTTP padronizado;
- date-fns para formatação de datas.

## Critérios de aceite

Uma tela de cadastro só deve ser considerada pronta quando:

- a entidade principal da tela está clara;
- a tela não mistura cadastros de entidades diferentes;
- existe cabeçalho com título adequado;
- existe botão de criação;
- existe busca ou filtro principal;
- existe tabela com colunas relevantes;
- existem ações por linha;
- existe criação de registro;
- existe edição de registro;
- existe remoção, inativação ou arquivamento quando aplicável;
- ações destrutivas pedem confirmação;
- o formulário possui validação;
- erros aparecem próximos aos campos;
- loading, vazio e erro estão tratados;
- operações exibem feedback visual;
- a tabela é atualizada após criação, edição ou remoção;
- a interface usa ícones e componentes consistentes.

## Checklist de revisão

Antes de aprovar uma tela de cadastro, verificar:

- [ ] A tela gerencia uma única entidade principal.
- [ ] O título da tela é claro.
- [ ] O botão de novo registro está visível.
- [ ] Existe busca textual.
- [ ] Existem filtros relevantes.
- [ ] Existe botão de limpar filtros.
- [ ] A tabela tem colunas úteis para o usuário.
- [ ] A tabela tem ações por linha.
- [ ] As ações usam ícones quando adequado.
- [ ] A criação funciona.
- [ ] A edição funciona.
- [ ] A exclusão/inativação pede confirmação.
- [ ] O formulário valida campos obrigatórios.
- [ ] O formulário bloqueia duplo envio.
- [ ] Existem mensagens de sucesso e erro.
- [ ] Existem estados de loading, vazio e erro.
- [ ] A tela não parece visualmente crua.
