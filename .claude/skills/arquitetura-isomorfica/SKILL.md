---

name: arquitetura-isomorfica
description: Use when creating or modifying systems with multiple modules, such as backend, frontend, CLI, desktop, workers, or integrations, to preserve equivalent domains, responsibilities, terminology, and dependency direction.
--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------

# Skill: Arquitetura Isomórfica

## Objetivo

Manter correspondência estrutural e conceitual entre os módulos do sistema.

Isomorfismo não significa usar as mesmas pastas ou tecnologias. Significa representar os mesmos domínios, conceitos, contratos e responsabilidades de forma reconhecível em cada módulo.

## Regras

1. Organizar os módulos pelos mesmos domínios funcionais.

```text
backend/
  clientes/
  projetos/
  usuarios/

frontend/
  clientes/
  projetos/
  usuarios/
```

2. Preservar a terminologia entre módulos.

```text
Cliente
CriarClienteRequest
ClienteResponse
StatusCliente
```

Não usar nomes diferentes para o mesmo conceito sem justificativa.

3. Respeitar as convenções de cada tecnologia.

```text
backend/clientes/
  controllers/
  services/
  repositories/

frontend/clientes/
  pages/
  components/
  services/
```

Não exigir estruturas físicas idênticas.

4. Manter as responsabilidades separadas:

* apresentação recebe entradas e delega;
* aplicação coordena casos de uso;
* domínio contém conceitos e regras centrais;
* infraestrutura implementa persistência e integrações;
* compartilhado contém apenas elementos realmente transversais.

5. Preservar a direção das dependências:

```text
apresentação → aplicação → domínio
infraestrutura → contratos internos
```

O domínio não pode depender de:

* interface;
* banco de dados;
* framework;
* transporte;
* infraestrutura externa.

6. Não acessar persistência diretamente pela apresentação.

```text
controller/page/command
    → service/use case
        → repository/gateway
```

7. Manter contratos explícitos entre módulos:

* nomes dos campos;
* tipos;
* enums;
* datas;
* paginação;
* filtros;
* erros;
* opcionalidade.

8. Ao alterar uma funcionalidade, verificar todos os módulos afetados:

* backend;
* frontend;
* CLI;
* workers;
* integrações;
* contratos;
* testes.

9. Não duplicar regras de negócio em diferentes interfaces.

10. Não criar diretórios iguais apenas para aparentar isomorfismo. A correspondência deve existir nas responsabilidades e conceitos.

## Critérios de aceite

* os mesmos domínios são facilmente localizados nos módulos relacionados;
* a terminologia é consistente;
* os contratos estão alinhados;
* as dependências apontam para o núcleo;
* a apresentação não contém regras de negócio;
* a infraestrutura não controla o domínio;
* cada tecnologia mantém suas próprias convenções;
* alterações foram propagadas aos módulos afetados.
