---

name: qualidade-software
description: Use when creating, reviewing, testing, or refactoring code to enforce minimum standards for build, code quality, security, privacy, testing, and operational reliability.
--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------

# Skill: Qualidade de Software

Esta skill define critérios mínimos e verificáveis de qualidade para qualquer entrega de código.

## Critérios obrigatórios

### Compilação e qualidade

* o código deve compilar ou executar sem erros;
* lint, formatação e análise estática devem passar;
* o código deve seguir as convenções idiomáticas da linguagem;
* warnings relevantes devem ser corrigidos;
* código morto, duplicado ou sem uso deve ser removido;
* erros devem ser tratados explicitamente;
* não ocultar falhas com blocos vazios ou retornos silenciosos.

### Arquitetura

* respeitar as camadas e a direção das dependências;
* não colocar regras de negócio na apresentação;
* não acessar persistência diretamente pela interface;
* centralizar integrações externas;
* evitar acoplamento circular;
* manter responsabilidades claras;
* aplicar a skill `arquitetura-isomorfica` quando houver múltiplos módulos.

### Segurança

* validar e sanitizar entradas externas;
* prevenir SQL injection, command injection e path traversal;
* não concatenar entradas do usuário em comandos, consultas ou caminhos;
* usar APIs parametrizadas;
* proteger autenticação e autorização;
* não expor secrets, tokens, senhas ou chaves;
* não registrar dados sensíveis em logs;
* usar algoritmos criptográficos adequados;
* limitar upload, tamanho de entrada e tipos de arquivo;
* definir timeout e cancelamento para operações externas.

### Arquivos e processos externos

Quando houver manipulação de arquivos ou execução de processos:

* validar caminhos;
* restringir acesso aos diretórios permitidos;
* usar diretórios temporários isolados;
* remover temporários após sucesso ou falha;
* passar argumentos sem interpretação de shell;
* capturar código de saída, stdout e stderr;
* aplicar timeout;
* não executar entrada externa como código ou comando.

### Privacidade e telemetria

* não transmitir dados sem necessidade funcional;
* telemetria deve ser explícita e documentada;
* respeitar a política de privacidade do produto;
* coletar apenas os dados necessários;
* não incluir identificadores pessoais em logs sem justificativa;
* aplicações offline devem permanecer offline quando isso fizer parte do requisito.

### Testes

* fluxos críticos devem possuir testes automatizados;
* correções de bugs devem incluir teste de regressão;
* novas funcionalidades devem incluir testes proporcionais ao risco;
* testes devem cobrir sucesso, erro e casos de borda;
* integração com banco, arquivos, filas ou APIs deve ser testada quando relevante;
* testes E2E devem cobrir os principais fluxos do produto;
* usar ambiente isolado ou containers quando necessário.

### Cobertura

* buscar pelo menos 80% de cobertura quando definido pelo projeto;
* não perseguir cobertura artificial;
* priorizar regras de negócio, segurança e fluxos críticos;
* não considerar cobertura alta como substituta de testes relevantes;
* registrar módulos críticos sem cobertura suficiente.

### Operação e confiabilidade

* estados de erro devem ser previsíveis;
* operações devem ser idempotentes quando aplicável;
* evitar perda ou corrupção de dados;
* transações devem ser usadas quando necessário;
* operações longas devem possuir timeout ou cancelamento;
* logs devem permitir diagnóstico sem expor dados sensíveis;
* falhas externas não devem deixar o sistema em estado inconsistente.

## Verificações

Quando disponíveis, executar:

* build;
* testes;
* lint;
* formatação;
* análise estática;
* verificação de cobertura;
* auditoria de dependências;
* testes de integração;
* testes E2E.

Não declarar que uma verificação passou sem executá-la.

## Critérios de aceite

Uma entrega só pode ser considerada pronta quando:

* compila ou executa corretamente;
* testes relevantes passam;
* lint e análise estática passam;
* não possui vulnerabilidades críticas conhecidas;
* não contém secrets;
* valida entradas externas;
* trata erros e falhas;
* respeita a arquitetura;
* possui cobertura adequada nas áreas críticas;
* não introduz regressões conhecidas;
* limitações e riscos restantes estão documentados.
