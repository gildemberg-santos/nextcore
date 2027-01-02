# NextCore — Site institucional

Site institucional da **NextCore**, software house especializada em sistemas personalizados, plataformas de gestão, desenvolvimento web, APIs, integrações, automações e inteligência artificial.

**Slogan:** Tecnologia que impulsiona ideias.

Projeto em Vue 3 + TypeScript, construído como SPA (Single Page Application), com identidade visual própria derivada do briefing de marca (azul elétrico, azul profundo, preto e branco; tipografia Sora; símbolo N geométrico).

**Requisito:** Node.js `>=22.12` (recomendado Node 24 LTS). O projeto fixa a versão em `.node-version` e em `engines`.

## Stack

- Vue 3 + TypeScript (strict)
- Vite
- Vue Router
- Tailwind CSS 4 (tokens em `@theme` + CSS vars)
- ESLint + Prettier + Husky + lint-staged
- SEO por rota (título, description, canonical, Open Graph, Twitter Card e JSON-LD)

## Comandos

```bash
make install
make dev
make lint
make format
make typecheck
make build
make preview
make test
```

Equivalentes npm: `npm install`, `npm run dev`, `npm run lint`, `npm run format`, `npm run typecheck`, `npm run build`, `npm run preview`, `npm test`.

`npm run build` executa `vue-tsc`, `vite build` e o `postbuild`, que gera `dist/robots.txt` e, quando `VITE_SITE_URL` está definido, `dist/sitemap.xml` e converte as imagens OG/Twitter do HTML estático para URLs absolutas.

## Rotas

| Rota              | Conteúdo                                                         |
| ----------------- | ---------------------------------------------------------------- |
| `/`               | Home: hero, soluções, manifesto, processo, princípios e projetos |
| `/solucoes`       | Visão geral das seis frentes de atuação                          |
| `/solucoes/:slug` | Detalhe da solução, entregáveis, quando faz sentido e correlatas |
| `/projetos`       | Projetos publicados: produtos NextCore e projetos para clientes  |
| `/sobre`          | Marca, posicionamento, princípios e identidade                   |
| `/contato`        | Próximo passo, formulário de briefing e dúvidas                  |
| `/privacidade`    | Aviso de privacidade e preferências de cookies (LGPD)            |
| `/admin/*`        | Área restrita (`noindex`, fora do sitemap)                       |
| `*`               | Página não encontrada (404, `noindex`)                           |

## Admin

Assinaturas podem começar em demonstração (sem cobrança até a ativação), e o programa de parceria dá desconto na mensalidade de quem indica clientes.

O painel mostra indicadores, gráficos de caixa e a receber, compras por situação e próximos vencimentos.

Pode ser instalado como web app: abra `/admin` e use “Instalar app” (Chrome/Edge) ou “Adicionar à Tela de Início” (Safari no iPhone). Precisa de conexão.

Área restrita em `/admin` para clientes, compras de sistemas, assinaturas mensais, cobranças e fluxo de caixa. API em Go (Chi) com MongoDB em `backend/`, seguindo o padrão do projeto Brocados Lanches.

### Rodar localmente

```bash
cp .env.example .env   # preencha ADMIN_BOOTSTRAP_NAME, _EMAIL e _PASSWORD (12+ caracteres)

# Opção 1: tudo em Docker (site + API + MongoDB) em http://localhost:8081/admin
make up

# Opção 2: desenvolvimento (exige Go 1.27 e um MongoDB local)
make dev-api           # API em :8080
make dev               # site em :5173, com proxy de /api
```

### Regras

- **Compras:** a partir de “Aprovado” o valor total vira parcelas mensais. Editar a compra recalcula só o que não foi pago.
- **Assinaturas:** a mensalidade é gerada quando o mês começa (ao abrir o painel ou as cobranças). Pausar interrompe novas cobranças; reativar não cobra o período pausado.
- **Cobranças:** o pagamento é registrado manualmente. Não há integração com banco ou gateway.
- **Conta:** a senha é trocada em `/admin/conta`; a troca encerra as outras sessões. As variáveis `ADMIN_BOOTSTRAP_*` só valem para o primeiro usuário.
- **Caixa:** cobranças pagas entram sozinhas; despesas e outras entradas são lançadas à mão.

### Publicação

O `Dockerfile` gera um container único (nginx com o site e a API) e o `render.yaml` o descreve para o Render. É preciso informar `MONGODB_URI` e as variáveis `ADMIN_BOOTSTRAP_*`. Com HTTPS, use `APP_ENV=production`.

Em produção, `nextcore.dev.br` e `www.nextcore.dev.br` apontam para o serviço web `nextcore-web` do Render (Docker, plano free, `https://nextcore-web.onrender.com`), que roda esse container a partir da `main`: site e Admin no mesmo domínio. `MONGODB_URI`, `ADMIN_BOOTSTRAP_*` e `VITE_CONTACT_*` ficam no painel do Render, nunca no repositório. No plano free o serviço hiberna sem acesso, e a primeira visita depois disso demora até cerca de 1 minuto.

Testes da API: `make test-api` (o teste de integração roda quando `MONGO_TEST_URI` está definido).

## Configuração

Copie `.env.example` para `.env` e preencha o que estiver confirmado:

```bash
VITE_SITE_URL=            # URL absoluta de produção, sem barra final
VITE_CONTACT_EMAIL=
VITE_CONTACT_WHATSAPP=    # opcional: padrão wa.me/558591365507
VITE_CONTACT_LINKEDIN=    # URL completa do perfil
```

- Sem `VITE_SITE_URL`, canonical e Open Graph usam a origem em que o site está aberto e o sitemap não é gerado.
- O WhatsApp já tem número confirmado como padrão; a página de contato abre a conversa com mensagem pronta para orçamento. E-mail e LinkedIn sem valor permanecem “em definição”.
- Com e-mail configurado, o formulário de briefing monta um `mailto:` local — nenhum dado é enviado a servidores.

## Estrutura

```text
src/
  components/
    layout/      # header, footer e layout padrão
    sections/    # blocos de página (hero, grid, processo, CTA…)
    shared/      # marca, skip link e utilidades visuais
    ui/          # botão, container, heading, badge, ícone…
  composables/   # SEO, scroll lock, reduced motion, scroll state
  constants/     # site, navegação e contrato de ambiente
  data/          # conteúdo centralizado (serviços, processo, marca…)
  pages/         # páginas por rota
  router/        # rotas e scroll behavior
  styles/        # Tailwind, fontes, tokens e utilitários visuais
  types/         # tipos de conteúdo e ícones
  utils/         # URL, JSON-LD e contato
public/
  assets/brand/  # símbolo, ícones e imagem Open Graph
  assets/fonts/  # Sora self-hosted (latin e latin-ext)
docs/            # briefing de marca e status do projeto
scripts/         # fontes das imagens de marca e postbuild
```

## Conteúdo e marca

- Todo o texto institucional fica em `src/data/*` e `src/constants/site.ts`; componentes não devem carregar copy grande.
- Fontes são self-hosted em `public/assets/fonts` (sem requisição a terceiros).
- Símbolo, favicon e imagem Open Graph são próprios, em `public/assets/brand`.
- As imagens de referência da marca usadas no briefing não foram inspecionadas visualmente por este projeto; a fonte de verdade é o briefing textual em `docs/00-briefing-marca.md`.

### Regerar imagens de marca

As imagens raster são geradas a partir de HTML local com o Google Chrome headless:

```bash
# Open Graph (1200×630)
google-chrome --headless=new --disable-gpu --hide-scrollbars \
  --force-device-scale-factor=1 --window-size=1200,630 \
  --screenshot=public/assets/brand/nextcore-og.png \
  "file://$PWD/scripts/og.html"

# Ícone base (512×512)
google-chrome --headless=new --disable-gpu --hide-scrollbars \
  --force-device-scale-factor=1 --window-size=512,512 \
  --screenshot=public/assets/brand/nextcore-icon-512.png \
  "file://$PWD/scripts/icon.html"

convert public/assets/brand/nextcore-icon-512.png -resize 192x192 public/assets/brand/nextcore-icon-192.png
convert public/assets/brand/nextcore-icon-512.png -resize 180x180 public/assets/brand/apple-touch-icon.png
convert public/assets/brand/nextcore-icon-512.png -resize 32x32 public/favicon-32.png
```

## Antes do lançamento oficial

- [ ] Confirmar disponibilidade do nome **NextCore** no INPI.
- [ ] Confirmar disponibilidade e registro do domínio; configurar `VITE_SITE_URL`.
- [ ] Definir e confirmar e-mail e LinkedIn oficiais (WhatsApp já configurado).
- [ ] Revisar o briefing visual e as imagens de referência com quem tem acesso a elas.
- [ ] Rodar `make test` e a verificação responsiva (375/768/1280) no build final.

## Documentação

- `AGENTS.md` — regras de trabalho, convenções e definição de pronto.
- `docs/00-briefing-marca.md` — briefing de marca consolidado.
- `docs/01-status.md` — estado atual, verificação e pendências.
