---
name: frontend-web-app-quality
description: Use when designing, implementing, reviewing, or refactoring frontend web applications, especially admin portals using React, TypeScript, Vite, Tailwind CSS, shadcn/ui, TanStack Router, TanStack Query, TanStack Table, React Hook Form, Zod, icons, notifications, and consistent UI quality.
---

# Skill: Frontend Web App Quality

## Objetivo

Garantir que todo frontend web administrativo tenha qualidade visual, usabilidade, consistência técnica e boa separação entre interface, dados, formulários e navegação.

Esta skill deve ser aplicada sempre que o projeto criar, revisar ou alterar telas web, especialmente portais administrativos, dashboards, áreas internas, backoffices, CRMs, ERPs, sistemas acadêmicos, sistemas de gestão e produtos SaaS.

## Princípios

1. A interface deve parecer um sistema profissional, não um protótipo cru.
2. Componentes devem ser reutilizáveis e consistentes.
3. A tela deve ter estados claros de carregamento, erro, vazio e sucesso.
4. A navegação deve refletir o domínio do produto.
5. A comunicação com backend deve ser padronizada.
6. Formulários devem ter validação explícita.
7. Tabelas administrativas devem oferecer busca, filtros, ordenação e ações.
8. A interface deve usar ícones e feedback visual quando isso melhorar clareza operacional.

## Stack padrão

A stack padrão para frontend web administrativo é:

- React
- TypeScript
- Vite
- Tailwind CSS
- shadcn/ui
- TanStack Router
- TanStack Query
- TanStack Table
- React Hook Form
- Zod
- Axios
- Lucide React
- Sonner
- date-fns

## Bibliotecas condicionais

As bibliotecas abaixo não devem ser instaladas por padrão em todo projeto. Devem ser usadas apenas quando existir necessidade real.

### Recharts

Usar quando houver:

- dashboards;
- gráficos;
- indicadores visuais;
- relatórios analíticos;
- comparativos temporais;
- visualização quantitativa.

### Monaco Editor

Usar quando houver edição ou visualização técnica de:

- código-fonte;
- JSON;
- YAML;
- Markdown técnico;
- SQL;
- templates;
- arquivos estruturados;
- regras configuráveis pelo usuário.

## Diretrizes visuais

Toda interface deve seguir um padrão visual consistente:

- usar componentes shadcn/ui sempre que possível;
- usar Tailwind CSS para layout e estilos;
- usar Lucide React para ícones em ações relevantes;
- evitar botões genéricos sem contexto visual;
- evitar telas formadas apenas por HTML cru;
- manter espaçamento consistente;
- manter hierarquia visual clara;
- diferenciar ação primária, secundária e destrutiva;
- usar mensagens de sucesso e erro via Sonner ou componente equivalente;
- evitar excesso de ações competindo na mesma área;
- priorizar clareza operacional.

## Diretrizes de navegação

Usar TanStack Router para definição de rotas.

As rotas devem refletir entidades, fluxos e responsabilidades reais do sistema.

Exemplos adequados:

```text
/clientes
/clientes/:id
/projetos
/projetos/:id
/usuarios
/configuracoes/perfis
/configuracoes/permissoes
```

Evitar rotas genéricas quando houver uma entidade clara.

Exemplos ruins:

```text
/gestao
/tela1
/cadastro
/admin
```

## Diretrizes de dados

Usar TanStack Query para:

- consultas;
- cache;
- invalidação;
- refetch;
- mutações;
- tratamento de loading e erro;
- sincronização entre tela e backend.

Não espalhar chamadas HTTP diretamente dentro dos componentes de tela.

A comunicação HTTP deve ficar centralizada em uma ou mais das seguintes estruturas:

- `apiClient`;
- `services`;
- `repositories` frontend;
- hooks específicos de domínio;
- camada de integração por entidade.

Usar Axios quando o projeto exigir:

- interceptors;
- autenticação JWT;
- refresh token;
- headers globais;
- tratamento padronizado de erro;
- base URL por ambiente.

## Diretrizes de formulário

Usar React Hook Form para controle dos formulários.

Usar Zod para schema de validação.

Todo formulário relevante deve ter:

- schema explícito;
- mensagens de erro claras;
- indicação de campos obrigatórios;
- validação antes de enviar;
- estado de salvamento;
- bloqueio contra duplo envio;
- feedback após sucesso ou erro;
- reset ou atualização adequada após salvar.

Os erros devem aparecer próximos aos campos correspondentes.

## Diretrizes de tabela

Usar TanStack Table para tabelas administrativas.

Toda tabela relevante deve prever:

- ordenação;
- paginação;
- busca textual;
- filtros;
- ações por linha;
- estado vazio;
- estado de carregamento;
- estado de erro;
- colunas coerentes com a entidade;
- responsividade mínima.

Quando fizer sentido, a tabela também pode ter:

- seleção de linhas;
- ações em lote;
- visibilidade configurável de colunas;
- filtros por coluna;
- exportação;
- persistência de preferências do usuário.

## Diretrizes de feedback

Toda operação assíncrona deve deixar claro o que está acontecendo.

A interface deve tratar:

- carregamento inicial;
- carregamento parcial;
- salvamento;
- exclusão;
- erro de rede;
- erro de validação;
- erro de permissão;
- ausência de dados;
- sucesso após operação.

Operações destrutivas devem pedir confirmação antes de executar.

## Separação de responsabilidade

A tela deve ter objetivo claro.

Não misturar várias entidades principais na mesma tela sem justificativa arquitetural.

Exemplo incorreto:

- uma tela chamada “Clientes e Projetos” que cadastra clientes e projetos no mesmo fluxo principal.

Exemplo correto:

- tela de Clientes para gerir clientes;
- tela de Projetos para gerir projetos;
- no cadastro de Projeto, selecionar um Cliente existente;
- opcionalmente permitir criação rápida de Cliente como ação auxiliar.

## Critérios de aceite

Uma interface frontend só deve ser considerada adequada quando:

- usa a stack definida ou justifica formalmente qualquer exceção;
- tem layout consistente;
- usa componentes reutilizáveis;
- usa ícones em ações relevantes;
- possui feedback visual para operações;
- trata loading, erro e estado vazio;
- usa validação estruturada nos formulários;
- usa tabela robusta para listagens administrativas;
- não mistura responsabilidades de entidades diferentes na mesma tela;
- não apresenta aparência crua, improvisada ou confusa.

## Checklist de revisão

Antes de considerar a tela pronta, verificar:

- [ ] A tela tem título claro.
- [ ] A tela tem descrição ou contexto quando necessário.
- [ ] A ação principal está visível.
- [ ] Os componentes seguem o padrão visual do projeto.
- [ ] Existem ícones nas ações relevantes.
- [ ] Existem estados de loading, erro e vazio.
- [ ] Formulários usam React Hook Form e Zod.
- [ ] Tabelas usam TanStack Table quando forem listagens administrativas.
- [ ] As chamadas HTTP não estão espalhadas nos componentes.
- [ ] As mutações invalidam ou atualizam os dados exibidos.
- [ ] A navegação está coerente com o domínio.
- [ ] A tela tem uma responsabilidade principal clara.
