# AGENTS.md — NextCore

**Stack:** Vue 3 + TypeScript + Vite + Tailwind CSS 4 + Vue Router (SPA)
**Aplica-se a:** todo o repositório

> Fonte de verdade para agentes e colaboradores. Em caso de conflito: **1)** este arquivo; **2)** `README.md`; **3)** `docs/`.

## 1. Contexto

Site institucional da **NextCore**, uma software house. A marca parte do briefing textual: _Next_ (direção/futuro) + _Core_ (essência/núcleo), slogan “Tecnologia que impulsiona ideias.”, paleta azul elétrico, azul profundo, preto e branco, tipografia Sora e símbolo N geométrico.

**Regra de ouro:** nenhum dado, cliente, métrica, depoimento, case, link ou canal de contato é inventado. Se faltar informação, perguntar ou marcar como pendente de forma explícita.

**Idioma:** conteúdo e documentação em pt-BR; código, identificadores e mensagens técnicas em inglês.

## 2. Como trabalhar

1. Ler `AGENTS.md`, `README.md` e `docs/01-status.md` antes de editar. Verificar `git status --short`.
2. Fazer a menor mudança que resolve o pedido.
3. Não inventar conteúdo. Usar apenas fonte confirmada.
4. Toda mudança vem com verificação: `npm run lint`, `npm run typecheck`, `npm run build` e verificação visual quando aplicável.
5. Antes de concluir: revisar `git diff`, rodar as verificações disponíveis e atualizar docs afetadas.
6. Pedir confirmação antes de adicionar serviço externo pago, analytics, coleta de dados, domínio, CMS/backend ou dependência desnecessária.
7. Não commitar segredo, `.env`, `node_modules`, `dist` ou dado pessoal não autorizado.
8. Não oficializar lançamento (domínio/INPI/canais) sem confirmação humana.

## 3. Regras inegociáveis

1. **Conteúdo real.** Nada inventado: sem clientes, números, prêmios ou depoimentos fictícios.
2. **Contato honesto.** CTA e link só existem se confirmados e funcionais; caso contrário, exibir estado “em definição”.
3. **Acessibilidade.** Semântica, `lang="pt-BR"`, um `h1` por página, hierarquia de headings, rótulos, foco visível, contraste, navegação por teclado, alvos de 44px, `prefers-reduced-motion`.
4. **Responsivo.** Validar 375, 768 e 1280 px; sem overflow horizontal.
5. **Sem regressão.** Preservar conteúdo e decisões confirmadas.
6. **Dados centralizados.** Copy em `src/data/*` e `src/constants`; tipos em `src/types`; rotas em `src/router`.
7. **Recursos próprios primeiro.** Imagens locais otimizadas, SVG para ícones, fontes self-hosted.
8. **Links externos seguros.** `target="_blank"` sempre com `rel="noopener noreferrer"` e aviso para leitor de tela.
9. **Estilo consistente.** Tokens em `src/styles/index.css` (`@theme` + CSS vars); evitar valores mágicos repetidos.
10. **Sem HTML inseguro.** Não usar `v-html`; não usar `eval`.

## 4. Stack e estrutura

| Camada        | Decisão                                     |
| ------------- | ------------------------------------------- |
| UI            | Vue 3 + TypeScript strict (Composition API) |
| Build         | Vite                                        |
| Rotas         | Vue Router (lazy loading por página)        |
| Estilo        | Tailwind CSS 4 + tokens/CSS vars            |
| Animação      | CSS + IntersectionObserver (sem biblioteca) |
| Ícones        | SVG inline em `AppIcon.vue`                 |
| Estado global | Composables locais; sem store por enquanto  |
| Qualidade     | ESLint, Prettier, Husky, lint-staged        |
| Admin (API)   | Go + Chi + MongoDB em `backend/`            |
| SEO           | Composables `useSeo` + JSON-LD por rota     |

```text
src/
  components/{layout,sections,shared,ui}/
  composables/ constants/ data/ pages/ router/ styles/ types/ utils/
public/assets/{brand,fonts}/
docs/
scripts/
```

## 5. Convenções

- Componentes `PascalCase.vue`; composables `useX.ts`; utilitários `camelCase`.
- Prefixos: `Base*` para UI genérica, `App*` para layout/ícones, nome direto para seções.
- Texto grande não vive em componente: vai para `src/data`.
- Preferir componentes pequenos e composáveis.
- `RouterLink` para navegação interna; `<a>` seguro para externa.
- Scripts `<script setup lang="ts">`; props tipadas; sem `any`.
- Classes condicionais com arrays no `:class`, sem concatenação frágil.
- `useSeo` é obrigatório em toda página, com `title`, `description` e JSON-LD quando fizer sentido.
- Páginas 404/erro usam `noindex: true`.

## 6. Comandos

| Comando             | Efeito                             |
| ------------------- | ---------------------------------- |
| `npm install`       | Instala dependências               |
| `npm run dev`       | Ambiente local                     |
| `npm run lint`      | ESLint                             |
| `npm run lint:fix`  | ESLint com correção                |
| `npm run format`    | Prettier                           |
| `npm run typecheck` | TypeScript sem emissão             |
| `npm run build`     | Build + postbuild (robots/sitemap) |
| `npm run preview`   | Preview do build                   |
| `npm test`          | lint + typecheck + build           |
| `make test-api`     | Testes da API Go                   |
| `make up`           | Site, API e MongoDB em Docker      |

## 7. Pendências externas

- **INPI:** confirmar disponibilidade/registro do nome NextCore.
- **Domínio:** `nextcore.dev.br` confirmado e `VITE_SITE_URL` definido no Render; o postbuild gera `index.html` por rota para links diretos funcionarem no site estático.
- **Contato:** e-mail, WhatsApp e LinkedIn oficiais confirmados e definidos no Render (`VITE_CONTACT_*`).
- **Referências visuais:** as imagens de marca anexadas ao briefing não foram inspecionadas por este projeto; revisar com quem tem acesso.
- **Node:** ambiente local em `v22.11.0`; Vite/ESLint pedem `>=22.12`/`^22.13`. Recomendado atualizar para Node 24 LTS.

Detalhes: `docs/01-status.md`.

## 8. Definição de pronto

- [ ] Conteúdo real e sem links falsos.
- [ ] Responsivo 375/768/1280 sem overflow.
- [ ] Acessibilidade básica verificada (teclado, foco, headings, menu mobile).
- [ ] `lint`, `typecheck` e `build` passando.
- [ ] `useSeo` presente e correto na página alterada.
- [ ] Sem segredo, artefato indevido ou dependência desnecessária.
- [ ] Documentação afetada atualizada.
