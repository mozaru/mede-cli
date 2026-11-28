---
name: web-estatico
description: Construir aplicações web de saída 100% estática — landing pages, hotsites, sites institucionais, blogs, documentação, páginas de campanha e portais sem backend — usando componentização (Astro, Next.js export ou Vite+React) e design tokens para garantir padronização dentro de cada tela e entre telas. Use sempre que o pedido envolver landing page, hotsite, one-page, site institucional, página de captura, página de produto/download, site de evento, blog estático ou "site sem servidor", mesmo que o usuário não fale em React, componentes ou build — e também quando pedirem para revisar/padronizar um site estático existente.
---

# Web estático componentizado

Site estático não é sinônimo de HTML solto. A saída é estática; a autoria é componentizada. Isso resolve o problema real desse tipo de projeto: o mesmo botão com três alturas diferentes, o rodapé duplicado em cinco arquivos e a segunda página que "quase" parece a primeira.

## Regra de saída (não negociável)

O build gera artefatos servíveis por CDN ou nginx, sem runtime no servidor: sem SSR, sem API routes, sem middleware, sem sessão no servidor.

Valide antes de entregar:

```bash
npm run build && npx --yes serve dist   # ou out/, conforme o framework
```

Se a aplicação exigir código executando por requisição, ela não é deste tipo — pare e alinhe com o usuário antes de continuar.

## Escolha da tecnologia

Decida pelo tipo de página, não por preferência:

| Situação | Escolha |
|---|---|
| Conteúdo predominante, SEO e performance no centro (landing, hotsite, institucional, blog, docs) | **Astro** — HTML por padrão, React apenas nas ilhas interativas (`client:load`, `client:visible`) |
| Design system em React já existente, muitas rotas, roteamento e layout compartilhados | **Next.js** com `output: 'export'` |
| Peça única e muito interativa (configurador, calculadora, quiz), SEO secundário | **Vite + React** (SPA), com `index.html` pré-renderizado |
| Uma página, sem repetição de UI, entrega em horas | HTML + CSS com partials — **mas os tokens continuam obrigatórios** |

Astro é o padrão para landing/hotsite: entrega zero JS quando não há interação, e ainda assim permite componentes React onde eles ganham. Só suba para Next/Vite com uma razão declarada.

Versões de Node, imagens e actions: siga a skill `stack-moderna`. Nunca fixe versão de memória.

## Design tokens antes de qualquer componente

Crie a camada de tokens no primeiro commit — depois disso, valor mágico em componente é bug de revisão.

Defina: paleta (semântica: `--color-bg`, `--color-fg`, `--color-brand`, `--color-muted`, estados), escala de espaçamento, escala tipográfica com line-height, raios, sombras, breakpoints, durações e easings de transição.

- Tailwind: tokens no `theme` do config; classes arbitrárias (`p-[13px]`, `text-[#1a1a1a]`) são proibidas fora de exceção documentada.
- CSS puro/CSS Modules: custom properties em `:root`, importadas antes de tudo.

Duas telas que usam o mesmo token não divergem por acidente. É esse o ponto.

## Componentes

Estrutura mínima:

```
src/
├── layouts/Base.astro        # UM layout com <head>, Header e Footer
├── components/
│   ├── ui/                   # Button, Heading, Card, Field, Badge...
│   └── sections/             # Hero, Features, Pricing, FAQ, CTA, Footer
├── styles/tokens.css
├── content/                  # textos/coleções — conteúdo fora do markup
└── pages/
```

Regras que evitam a bagunça típica:

- Elemento que aparece em duas telas vira componente. Sem exceção.
- Variação visual do mesmo elemento vira `variant` (`primary`/`secondary`/`ghost`), nunca um segundo componente.
- Seções de página são componentes com props de conteúdo; a página só compõe seções e passa dados.
- Texto vem de `content/` ou de props, não fica cravado dentro do componente de UI.
- Só um `Layout` define `<head>`, Header e Footer. Se existe um segundo Header, é duplicação.

Quando usar React dentro do Astro: menu mobile, carrossel, formulário com validação, filtros, abas, contadores. Para o resto, componente `.astro` — mais rápido e sem hidratação.

## Padronização entre telas

Antes de entregar, confira nas páginas geradas:

- Espaçamento vertical de seção vem do mesmo token em todas as telas.
- Hierarquia tipográfica idêntica: um `h1` por página, mesma escala de `h2`/`h3`.
- Estados de foco, hover e disabled existem e são iguais em todos os elementos clicáveis.
- Mesma largura de container e mesmo comportamento nos breakpoints.
- Header e Footer byte a byte iguais (consequência do layout único).

## Baseline obrigatório

**SEO** — `<title>` e meta description por página, canonical, Open Graph e Twitter Card com imagem 1200×630, `sitemap.xml`, `robots.txt`, dados estruturados JSON-LD (`Organization`, `Product`, `FAQPage` conforme o caso), `lang` correto.

**Performance** — imagens em AVIF/WebP com `width`/`height` e `loading="lazy"` (exceto a imagem do hero), fontes self-hosted com `font-display: swap` e `preload` da principal, CSS crítico inline pelo framework, zero dependência pesada só para uma animação. Meta: Lighthouse ≥ 95 em Performance, Acessibilidade, Boas práticas e SEO; LCP < 2,5 s.

**Acessibilidade** — HTML semântico, contraste AA, navegação completa por teclado, `alt` em toda imagem informativa, `label` em todo campo, skip link, `prefers-reduced-motion` respeitado.

## Formulários sem backend

Site estático não guarda segredo: qualquer chave no bundle é pública.

Aponte o formulário para um endpoint externo (função serverless, Formspree, API própria já existente) e mantenha no cliente apenas a URL pública. Faça validação no cliente por usabilidade e no endpoint por segurança. Use honeypot ou captcha e rate limit no endpoint. Trate os três estados na UI: enviando, sucesso, erro.

Analytics e pixels só depois de consentimento (LGPD), com banner que bloqueia scripts até o aceite.

## Entrega

- `dist/` (ou `out/`) publicável em CDN/S3/Pages/nginx.
- Cache: assets com hash → imutável por 1 ano; HTML → `no-cache`.
- README com comandos de dev, build e preview, e onde alterar tokens e conteúdo.
- Preview de build no CI a cada PR, quando houver pipeline.

## Checklist final

- [ ] `npm run build` gera saída estática e ela roda servida como arquivos
- [ ] Nenhum valor de cor/espaçamento fora dos tokens
- [ ] Header/Footer em layout único; nenhum markup duplicado entre páginas
- [ ] Componentes com variants; nada de cópia com ajuste
- [ ] Meta tags, OG, sitemap, robots e JSON-LD presentes
- [ ] Lighthouse ≥ 95 nas quatro categorias
- [ ] Teclado, contraste e `alt` verificados
- [ ] Formulário com estados de envio/sucesso/erro e sem segredo no bundle
- [ ] Sem chave privada, sem endpoint interno exposto no bundle
