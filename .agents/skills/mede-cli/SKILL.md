---
name: mede-cli
description: Use when operating mede-cli for MEDE-governed project documentation workflows, including cycles, stages, change-sets, review, approval, rejection, validation, commit, or rollback.
---

# Skill: mede-cli

Use esta skill para operar o `mede-cli` durante trabalhos agentic que envolvam evolução documental de projeto governada pela MEDE.

---

## 1. Objetivo

Garantir que a documentação do projeto evolua por meio da MEDE, usando o `mede-cli`, sem edição direta de documentos vivos.

O agente deve:
1. reconhecer eventos documentais relevantes;
2. acionar o `mede-cli` com uma intenção causal adequada;
3. respeitar a hierarquia operacional e metodológica da MEDE;
4. revisar cada etapa;
5. revisar cada change-set de cada etapa;
6. aprovar, rejeitar ou refinar com base em evidência;
7. nunca editar documentos vivos diretamente;
8. não determinar manualmente quais documentos serão impactados.

---

## 2. Regra de Acúmulo e Frequência de Ciclos (Throttling)

Para evitar a criação excessiva de pequenos ciclos e atas durante o desenvolvimento automatizado por agentes de IA, o agente deve seguir as seguintes regras operacionais:

- **Gatilhos para Ata**: Uma ata deve ser criada sempre que:
  1. Uma decisão for tomada (seja uma decisão interna em que a própria IA escolheu um caminho/solução técnica que precisa ser registrada, ou por meio de interação/escolha do usuário).
  2. Uma entrega for concluída (gerando a ata de entrega e o correspondente LOG de Entregas).
- **Regra Geral de Acúmulo (Throttling)**: Para minimizar atas frequentes sob agentes de IA, o agente **deve acumular de 7 a 15 decisões E de 7 a 15 entregas** antes de iniciar um ciclo MEDE geral. Caso contrário, cada decisão ou entrega individual iniciaria um novo ciclo imediatamente, gerando overhead documental.
- **Trabalho em Paralelo Proibido**: Enquanto um ciclo MEDE estiver em andamento (fases `cycle`, `pending`, `approve` até o `commit`), **absolutamente nenhum outro trabalho de código ou documentação pode ser feito em paralelo**. Toda a atividade deve se concentrar de forma exclusiva em revisar, refinar, aprovar e commitar o ciclo.
- **Exceção de Alto Impacto (Ciclo Imediato)**:
  - Se uma decisão isolada for de **grande impacto arquitetural ou técnico**, ela pode, por si só, gerar um ciclo MEDE de imediato.
  - Se uma entrega for **uma entrega grande**, ela pode, por si só, gerar um ciclo MEDE de imediato, sem necessidade de acúmulo.


---

## 3. Regra Central de Execução

Como o `mede-cli` local é um aplicativo executado via Node.js, os comandos no terminal devem ser chamados da seguinte forma:

```bash
node "D:\projetos\11Tech - Projetos\mede-cli\dist\cli\index.mjs" <comando>
```

Para carregar a chave da API localizada em `.chave.txt` no diretório raiz do projeto, o agente deve ler o arquivo e definir a variável de ambiente `OPENAI_API_KEY` (ou a correspondente configurada no `mede.config.json`) antes de rodar o comando.

---

## 4. Hierarquia Operacional da MEDE

O MEDE opera em três níveis:

```text
CICLO
└── ETAPA
    └── CHANGE-SET
```

### 4.1 Ciclo
O ciclo representa uma unidade causal de evolução documental. Um ciclo consolida evidências, decisões, entregas, discussões, mudanças de entendimento ou eventos relevantes do projeto.

### 4.2 Etapa
A etapa representa uma fase metodológica dentro do ciclo. Exemplos de etapas: `ATA`, `ADR`, `ESM`, `LEG`, `requisitos funcionais`, `requisitos não funcionais`, `modelo de dados`, `cronograma`, `visão e escopo`, `README`, `situação atual`.

### 4.3 Change-set
O change-set representa uma proposta concreta de alteração documental dentro de uma etapa. Cada change-set deve ser avaliado individualmente por meio de diff.

---

## 5. Dois Loops Obrigatórios

O agente deve operar dois loops aninhados:

```text
loop do ciclo
  └── loop de etapas
        └── loop de change-sets
```

Nunca trate um ciclo como um único diff. Nunca aprove uma etapa sem resolver seus change-sets. Nunca aprove um change-set sem analisar seu diff. Nunca aprove em lote.

---

## 6. Prompt Causal

O prompt passado ao `mede-cli cycle -p` deve ser curto, causal e neutro, descrevendo o evento sem determinar previamente os documentos impactados.

Formato recomendado:
```text
consolidar <evento, evidência ou bloco de trabalho> e atualizar a documentação do projeto quando aplicável
```

---

## 7. Comandos Básicos do Compilador MEDE

- Verificar estado:
  ```bash
  node "D:\projetos\11Tech - Projetos\mede-cli\dist\cli\index.mjs" status
  ```
- Iniciar ou continuar um ciclo:
  ```bash
  node "D:\projetos\11Tech - Projetos\mede-cli\dist\cli\index.mjs" cycle -p "<prompt causal>"
  ```
- Obter o diff do change-set pendente:
  ```bash
  node "D:\projetos\11Tech - Projetos\mede-cli\dist\cli\index.mjs" pending
  ```
- Aprovar change-set/etapa atual:
  ```bash
  node "D:\projetos\11Tech - Projetos\mede-cli\dist\cli\index.mjs" approve
  ```
- Rejeitar change-set/etapa atual:
  ```bash
  node "D:\projetos\11Tech - Projetos\mede-cli\dist\cli\index.mjs" reject
  ```
- Efetuar commit de todas as aprovações e fechar o ciclo:
  ```bash
  node "D:\projetos\11Tech - Projetos\mede-cli\dist\cli\index.mjs" commit
  ```
- Descartar o ciclo atual e reverter as alterações temporárias:
  ```bash
  node "D:\projetos\11Tech - Projetos\mede-cli\dist\cli\index.mjs" rollback
  ```

---

## 8. Quando Parar e Reportar

Pare e reporte em vez de aprovar quando houver:
* conflito entre documentos vivos, ou entre proposta e insumo/ADR anterior;
* impacto arquitetural, contratual, jurídico, de segurança ou privacidade alto;
* evidência insuficiente ou proposta ambígua;
* falha do executável `mede-cli`.

---

## 9. Resposta Final Obrigatória

Ao finalizar o uso desta skill, responda com:

```markdown
## Resultado MEDE

### Ciclo
- Status:
- Prompt causal usado:

### Etapas processadas
- Aprovadas:
- Rejeitadas:
- Refinadas:
- Pendentes:

### Change-sets
- Aprovados:
- Rejeitados:
- Refinados:
- Pendentes:

### Documentos alterados pelo MEDE
- 

### Riscos ou alertas
- 

### Próxima ação
- 
```
