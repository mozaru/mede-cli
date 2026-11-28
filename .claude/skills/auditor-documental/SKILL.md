---
name: auditor-documental
description: Use only when the user explicitly requests a MEDE documentation audit, documentary audit, docs audit, or complete audit.
---

# Skill: auditor-documental

Use esta skill para realizar a auditoria documental do projeto atual contra as normas e princípios da metodologia MEDE.

> [!IMPORTANT]
> **REGRA DE EXECUÇÃO**: Esta skill **NUNCA** deve ser executada de forma automática pelo agente. Ela só deve ser ativada se for **explicitamente solicitada pelo usuário** por meio de um dos comandos abaixo:
> - `auditoria docs`
> - `auditoria mede`
> - `auditoria documental`
> - `auditoria completa` (ativa tanto esta skill quanto a de `auditor-codigo`)

---

## 1. Diretrizes de Auditoria Documental

Ao receber a solicitação de auditoria documental, o agente deve avaliar minuciosamente os seguintes pilares:

1. **Aderência aos Templates MEDE**:
   - Valide se todos os arquivos vivos (`readme.md`, `situacao-atual.md`, `entendimento-inicial.md`, `requisitos-funcionais.md`, `requisitos-nao-funcionais.md`, `modelo-de-dados.md` e `cronograma.md`) e históricos (`ata-*.md`, `adr-*.md`, `leg-*.md`) seguem os cabeçalhos, seções e a estrutura correta de seus respectivos templates.
2. **Cadeia Causal e Rastreabilidade**:
   - Todo documento vivo alterado deve ter sua origem apontada em uma Ata daquele ciclo.
   - Toda decisão estrutural (ADR) deve originar-se em uma Ata e estar listada no impacto documental esperado da Ata.
   - O Log de Entregas (LEG) deve consolidar exatamente os impactos documentais previstos na Ata e as tarefas executadas.
3. **Consistência de Nomenclatura**:
   - Atas: `ata-AAAAMMDD-NNN-descricao-curta.md`
   - ADRs: `adr-AAAAMMDD-NNN-descricao-curta.md`
   - LEGs: `leg-AAAAMMDD-NNN-descricao-ciclo.md`
   - ESMs: `esm-AAAAMMDD-NNN.md` (arquivos ESM vazios devem ser excluídos).
4. **Sincronia com o Backlog (`tarefas.md`)**:
   - O log de entregas (LEG) deve bater com as tarefas concluídas em `tarefas.md` no ciclo.
   - A `situacao-atual.md` deve resumir a quantidade e distribuição de tarefas do backlog pendentes e concluídas, de forma alinhada com `tarefas.md`.
5. **Contiguidade de IDs**:
   - Os IDs das entregas (`DEI-AAAAMMDD-NNN-NAT-TIP-NNNN`) em tabelas históricas ou do LEG devem ser contíguos, sem saltos de numeração no mesmo ciclo.
6. **Imutabilidade**:
   - Verificar se `docs/entendimento-inicial.md` ou atas/ADRs de ciclos anteriores foram indevidamente alterados. Eles são registros congelados imutáveis.

---

## 2. Formato do Relatório de Auditoria Documental

O agente deve consolidar o resultado em um relatório Markdown estruturado contendo exatamente as seguintes seções:

```markdown
# Relatório de Auditoria Técnica — Documental e MEDE

## 1. Resumo Executivo
[Aprovado | Aprovado com Ressalvas | Reprovado | Inconclusivo]. Informar a conclusão principal em linguagem direta, indicando os maiores riscos e a recomendação final de aceite documental.

## 2. Escopo Avaliado
[Listar pastas e arquivos documentais verificados].

## 3. Bloqueadores Encontrados
[Listar problemas graves que impedem o aceite, como lacunas na cadeia causal, alteração indevida de arquivos congelados ou nomes fora do padrão].

## 4. Avaliação por Pilar
- **Conformidade aos Templates**: Nota/Justificativa
- **Cadeia Causal & Rastreabilidade**: Nota/Justificativa
- **Consistência com Backlog (tarefas.md)**: Nota/Justificativa
- **Nomenclatura & Organização**: Nota/Justificativa

## 5. Evidências Técnicas
[Registrar trechos de arquivos, linhas com inconsistências e divergências encontradas].

## 6. Riscos
[Riscos operacionais ou documentais].

## 7. Recomendações
[Propor correções e melhorias].
```
