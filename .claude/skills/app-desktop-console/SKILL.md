---
name: app-desktop-console
description: Empacotar e distribuir aplicações desktop (GUI) e de console/CLI — identificar a plataforma alvo, gerar o instalador na melhor tecnologia para cada plataforma (MSI/MSIX/Inno no Windows, DMG assinado e notarizado no macOS, deb/rpm/AppImage/Flatpak no Linux, npm/pipx/GoReleaser/cargo-dist para CLI) e publicar um hotsite de download com detecção de SO, checksums e instruções. Use sempre que o pedido envolver instalador, setup, empacotamento, distribuição, release, "gerar executável", app desktop, Electron, Tauri, ferramenta de linha de comando ou como entregar o programa ao usuário final — mesmo que só uma dessas partes tenha sido pedida.
---

# Aplicações desktop e console: instalador + distribuição

Duas entregas sempre andam juntas aqui: **o instalador certo para a plataforma alvo** e **a página onde o usuário baixa e entende o produto**. Programa que só existe como pasta de build não foi entregue.

## Passo 1 — Identificar a plataforma alvo (antes de escolher qualquer ferramenta)

Empacotador errado é retrabalho caro. Descubra a plataforma a partir do projeto, nesta ordem:

1. Documentação do repositório: README, `docs/`, ADRs, requisitos, `situacao-atual.md`.
2. Pipeline existente: matriz de `runs-on` no CI, jobs de release, scripts de build.
3. Manifesto e configuração: `package.json` (`build.win/mac/linux`, `tauri.conf.json`), `.csproj` (`RuntimeIdentifiers`), `pyproject.toml`, `Cargo.toml`, `go.mod` + `GOOS/GOARCH`, `pom.xml`.
4. Código: chamadas a APIs específicas (registro do Windows, `NSApplication`, `systemd`, `winreg`, `/proc`), separadores de caminho, dependências nativas.
5. Contexto de uso: quem opera (usuário final, servidor, estação corporativa), existência de política de assinatura, canal de distribuição interno.

Se a plataforma ficar determinada, registre a evidência ("Windows x64 — matriz do CI e `build.win` no package.json") e siga.

### Quando não for possível determinar

Não chute. Chute aqui vira instalador que ninguém consegue usar.

- **Crie uma tarefa de identificação da plataforma alvo** e deixe-a explícita para o usuário. Use o que estiver disponível no ambiente, nesta ordem: MCP de gestão de tarefas (`11Task OS` — `create_task`), backlog MEDE (`situacao-atual.md` via `mede-backlog`), ou, na ausência dos dois, um item em `docs/pendencias.md` no repositório.
- A tarefa deve conter: pergunta objetiva (quais SOs e arquiteturas o produto precisa suportar no primeiro release?), opções plausíveis com o custo de cada uma, o que está bloqueado enquanto não houver resposta e o que já foi entregue mesmo assim.
- Enquanto ela estiver aberta, entregue o que é independente de plataforma: build reprodutível, versionamento, artefatos genéricos (tarball/zip), README e o hotsite com os slots de download pendentes.
- Avise o usuário no fim da resposta, em uma linha, que a definição está pendente e bloqueando o instalador.

## Passo 2 — Escolher a tecnologia de empacotamento

### Desktop com interface

| Plataforma | Primeira escolha | Alternativas |
|---|---|---|
| Windows | **MSIX** (Store/corporativo, atualização e desinstalação limpas) ou **WiX/MSI** (deploy por GPO/Intune) | Inno Setup para EXE simples; manifesto `winget` para `winget install` |
| macOS | **`.app` em `.dmg`**, assinado com Developer ID e **notarizado** | `.pkg` para instalação com scripts; Homebrew Cask |
| Linux | **`.deb` + `.rpm`** para repositórios | **AppImage** (portátil, sem instalação), Flatpak (sandbox, Flathub) |
| Multiplataforma | **Tauri** (binário pequeno, webview do sistema) para stack web; **electron-builder** quando o projeto já é Electron | Qt/.NET MAUI conforme o stack existente |

### Console / CLI

| Stack | Distribuição | Binário standalone |
|---|---|---|
| Node | publicar no npm (`npx ferramenta`) | SEA do Node ou `pkg` quando o alvo não tem Node |
| Python | **pipx** a partir do PyPI | PyInstaller/Briefcase quando não pode haver Python na máquina |
| Go | **GoReleaser** — binários por SO/arch, deb/rpm, Homebrew tap, checksums | binário único já é a entrega |
| Rust | **cargo-dist** + `cargo install` | binário único |
| .NET | `dotnet tool install -g` | publish self-contained + single-file |
| Java | **jpackage** gerando instalador nativo por plataforma | fat JAR só como fallback |

Container é complemento, não substituto: bom para CI e servidores, ruim como única forma de instalar uma ferramenta de estação de trabalho.

Versões de runtime, imagem base e actions: siga a skill `stack-moderna`.

## Passo 3 — Requisitos do instalador

Independente da tecnologia:

- Versão semântica única, vinda de uma só fonte (tag do Git), gravada no artefato e exibida por `--version`.
- Nome padronizado: `produto-1.4.2-windows-x64.msi`, `produto-1.4.2-macos-arm64.dmg`, `produto-1.4.2-linux-amd64.deb`.
- Arquiteturas: x64 e arm64 quando a plataforma tiver as duas (macOS arm64 é obrigatório hoje).
- Assinatura: Authenticode no Windows, Developer ID + notarização no macOS (sem isso o Gatekeeper bloqueia), GPG nos repositórios deb/rpm. Sem certificado, documente o aviso que o usuário vai ver e como prosseguir.
- `SHA256SUMS` publicado junto dos artefatos.
- Desinstalação limpa, e instalação silenciosa documentada (`/quiet`, `--silent`) para deploy corporativo.
- Atualização: updater embutido (Tauri/Squirrel/Sparkle) ou gerenciador de pacotes; nunca "baixe de novo e sobrescreva a pasta".
- Console: adicionar ao PATH, completions de shell (bash/zsh/fish), exit codes coerentes (0 sucesso, ≠0 falha), `--help` útil, respeitar `NO_COLOR` e saída não interativa em pipe.
- Verificação pós-build: instale o artefato em máquina/VM limpa, execute, desinstale, confira que não sobrou lixo.

## Passo 4 — Hotsite de download

Construa com a skill `web-estatico` (componentização e tokens valem aqui também). Conteúdo mínimo:

- O que o produto faz, em uma frase, acima da dobra — e uma captura de tela ou GIF real.
- **Botão de download primário com detecção do SO do visitante** (`navigator.userAgentData.platform`, com fallback para `userAgent`), rotulado "Baixar para Windows (x64)". Se a detecção falhar, mostre a lista completa.
- Lista secundária com todas as plataformas, arquiteturas, tamanho do arquivo e versão.
- Instruções de instalação por plataforma, incluindo o que fazer diante do aviso do SmartScreen/Gatekeeper quando não houver assinatura.
- Requisitos de sistema e comando de verificação do checksum.
- Link para changelog e para versões anteriores.
- Para CLI, o comando de instalação copiável em destaque (`pipx install produto`, `npx produto`, `brew install ...`).

Como o site é estático, resolva a versão em tempo de build (consulta à API de releases no pipeline, gerando um `releases.json` versionado) ou publique um `latest.json` estável ao lado dos artefatos e consuma no cliente. Não deixe a página buscar dado autenticado.

## Passo 5 — Pipeline de release

Uma tag dispara: build por plataforma na matriz do CI → assinatura → geração dos instaladores → `SHA256SUMS` → publicação no GitHub Releases (ou repositório interno) → rebuild e deploy do hotsite com a nova versão.

Registre a decisão de empacotamento em ADR: qual tecnologia, para qual plataforma, por quê, o que foi descartado.

## Checklist final

- [ ] Plataforma alvo determinada com evidência, **ou** tarefa de identificação criada e comunicada
- [ ] Instalador nativo gerado para cada plataforma alvo, x64 e arm64 quando aplicável
- [ ] Assinatura e notarização feitas, ou limitação documentada
- [ ] Nome de artefato padronizado e `SHA256SUMS` publicado
- [ ] Instalação, execução e desinstalação testadas em ambiente limpo
- [ ] Estratégia de atualização definida
- [ ] Hotsite no ar com detecção de SO, todas as plataformas, checksums e instruções
- [ ] Release automatizado a partir da tag e ADR registrada
