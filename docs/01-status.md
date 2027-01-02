# Status — NextCore

Atualizado em 2026-12-26.

## Estado

Site institucional completo em Vue 3 + TypeScript, pronto para revisão. Nenhum canal de contato real, domínio ou dado oficial foi inventado.

## Implementado

- **Rotas:** Home, Soluções, Detalhe de solução (seis slugs), Projetos, Sobre, Contato e 404 (`noindex`).
- **Layout:** header sticky com menu mobile em drawer (foco, ESC, scroll lock, `aria-expanded`), skip link, main focável na troca de rota, footer com assinatura da marca.
- **Conteúdo:** seis serviços com entregáveis e contexto, processo em quatro etapas, princípios, manifesto da marca, FAQ de contato, paleta e identidade.
- **Copy centralizada:** títulos, intros, CTAs, rótulos e textos de estado vivem em `src/data/*`; componentes e páginas apenas consomem os dados.
- **Rotas diretas:** o postbuild copia `index.html` para cada rota conhecida (`dist/projetos/index.html` etc.) e gera `404.html`, porque o site estático do Render respondia 404 a links diretos mesmo com a regra de rewrite no painel.
- **Google Search Console:** arquivo de verificação em `public/googleecf6bf4fbbfe96e7.html` (propriedade “Prefixo do URL”). Não apagar: o Google perde a verificação.
- **Google Tag Manager (2027-01-02):** contêiner `GTM-TLGZ3RKW`, pedido pelo responsável. Carrega só no site publicado (origem igual a `VITE_SITE_URL`) e nunca no Admin; entrar no Admin a partir do site recarrega a página. A CSP libera apenas Tag Manager e Analytics, então tags de “HTML personalizado” e de outros fornecedores ficam bloqueadas. Só carrega depois do consentimento.
- **Privacidade (LGPD):** banner com Aceitar/Recusar, preferências no rodapé e página `/privacidade` (textos em `src/data/privacy.ts`). Ao retirar o consentimento, os cookies `_ga*` são apagados e a página recarrega. Pendente: revisão jurídica do texto, identificação legal do controlador (razão social/CNPJ), prazo de retenção definido e conferência da retenção no Google Analytics.
- **404 real:** no container, endereço inexistente responde 404 com a página de erro do app. Toda rota nova precisa entrar no postbuild, ou o link direto para ela dá 404.
- **SEO por página no HTML:** o postbuild grava título, descrição, Open Graph e canonical de cada rota pública (fonte: `src/data/seo.json` e `src/data/services.ts`), sem depender de JavaScript. A home e a página de fallback ficam sem canonical fixo.
- **Busca orgânica (2027-01-02):** com o serviço hibernando (plano free do Render), `robots.txt` responde `Disallow: /` e as páginas, 429, o que impede o Google de indexar. Pendente decidir como manter o site sempre no ar e cadastrar o domínio no Google Search Console.
- **SEO:** `useSeo` por rota (title, description, canonical, OG, Twitter), JSON-LD (`Organization`, `WebSite`, `Service`, `BreadcrumbList`, `AboutPage`, `ContactPage`), `robots.txt` no postbuild e `sitemap.xml` quando `VITE_SITE_URL` existe.
- **Marca:** símbolo N em SVG, favicon SVG/PNG, ícones PWA 192/512, Apple touch icon e OG 1200×630.
- **Fontes:** Sora self-hosted (latin e latin-ext), preload no HTML.
- **Contato direto:** WhatsApp confirmado (`wa.me/558591365507`) com link `wa.me`, mensagem pronta para orçamento; botão no hero e card de contato da página `/contato`, além do footer.
- **Estados pendentes:** e-mail e LinkedIn sem valor exibem “Canais oficiais em definição” no painel de canais; o formulário de briefing só aparece quando existe e-mail válido; WhatsApp exige dígitos e LinkedIn exige URL `http(s)`.
- **Acessibilidade:** foco visível, alvos mínimos de 44px, `prefers-reduced-motion` respeitado em CSS e JS, links externos com `rel="noopener noreferrer"` e aviso para leitor de tela, sem `v-html`.
- **Documentação:** `README.md`, `AGENTS.md`, briefing de marca e este status.

## Projetos (2026-12-26)

Página `/projetos`, seção “05 — Projetos” na home e link no menu e no rodapé. Dados em `src/data/projects.ts`, tirados dos READMEs/docs de cada repositório; URLs conferidas como serviços com deploy ativo no Render.

| Projeto             | Tipo                 | URL publicada                                            |
| ------------------- | -------------------- | -------------------------------------------------------- |
| Cardápio            | Produto NextCore     | `https://cardapio-web-7ei6.onrender.com`                 |
| Agenda              | Produto NextCore     | `https://agenda-web-xnj6.onrender.com/barbearia-exemplo` |
| Oficina Mecânica    | Produto NextCore     | `https://oficina-mecanica-web.onrender.com`              |
| Brocados Lanches    | Projeto para cliente | `https://brocados-lanches.onrender.com`                  |
| Esquina da Panelada | Projeto para cliente | `https://esquina-da-panelada.onrender.com`               |
| Matheus Oliveira    | Projeto para cliente | `https://matheus-oliveira.onrender.com`                  |

Divulgação de Brocados Lanches e Matheus Oliveira autorizada pelos clientes (confirmado pelo responsável em 2026-12-26). Esquina da Panelada adicionada em 2026-12-27 como projeto da NextCore, a pedido do responsável; dados do README e de `docs/01-status.md` do repositório, capturas da home e do cardápio do dia em produção (sem o Admin).

Capturas (2026-12-27): cada card mostra a tela pública do projeto em produção, capturada a 1280×800 e salva em `public/assets/projects/<id>-{640,1280}.webp`. Agenda mostra a página pública da conta de demonstração “Barbearia Exemplo” (`/barbearia-exemplo`), para onde o link do card também aponta; Oficina Mecânica mostra o detalhe de uma OS da “Oficina Exemplo”, criada pelo seed do próprio projeto numa instância local, com dados fictícios, porque o sistema não tem página pública nem conta demo em produção (o link do card segue para o login de produção); Cardápio mostra a página pública da “Hamburgueria Exemplo”, uma das lojas do seed do projeto, também capturada numa instância local com dados fictícios (o link do card segue para o site de produção); Brocados Lanches mostra a página inicial e o cardápio público (`extraImages`, sem o Admin, que tem dados reais de clientes); Matheus Oliveira mostra a página inicial.

Pendente: trocar as URLs `onrender.com` por domínios próprios quando existirem; capturas das páginas públicas das lojas e do Admin dos produtos (sem dados reais de clientes).

## Admin (2026-12-22)

Backend e coleta de dados de clientes confirmados pelo responsável: Go + MongoDB, cobrança registrada manualmente e “caixa” como fluxo dcaixa e conta (troca de senha).

- Item “Admin” no menu do cabeçalho (desktop e mobile), apontando para `/admin`; sem sessão, cai no login.
- Web app: o Admin instala como app próprio (“NextCore Admin”, `public/admin.webmanifest`, abre em `/admin`, janela standalone). Precisa de conexão; não há service worker nem cache offline de dados.
- Painel: indicadores com comparação ao mês anterior, gráficos dos últimos 6 meses (entradas × saídas e saldo em caixa), a receber nos próximos 6 meses (só cobranças já geradas; mensalidades futuras não entram), compras por situação, vencimentos em 30 dias e vencidas. Gráficos em HTML/CSS próprios (`AdminColumnChart`), com tabela equivalente.
- Menu do Admin: barra lateral fixa a partir de 1024px; em telas menores, cabeçalho fixo com o nome da página e gaveta (`<dialog>`), com foco preso, ESC e trava de rolagem.
- Demonstração: assinatura em situação “Demonstração”, com início e fim, sem cobrança. O painel conta os dias; a cobrança só começa quando alguém ativa (se o vencimento do mês já passou, no mês seguinte). Prazo livre, confirmação manual (decisão do responsável).
- Programa de parceria (`/admin/parcerias`, só no Admin): 10% por indicado ativo e pagando, em toda mensalidade de quem indicou, até 100% (decisão do responsável). “Pagando” = assinatura ativa, ao menos uma mensalidade paga e nenhuma vencida. Aplicado quando a mensalidade é gerada; mensalidade zerada nasce como paga e não entra no caixa.
- Rotas `/admin` com login, painel, clientes, compras, assinaturas, cobranças e caixa.
- Sessão opaca em cookie `HttpOnly`, senha com Argon2id, checagem de origem e limite de tentativas de login.
- Verificado: `gofmt`, `go vet`, testes com `-race` contra MongoDB 8, `lint`, `typecheck`, `build`, fluxo completo no Chromium em 375/768/1280 usando nginx + API.
- Não verificado: `docker build` do `Dockerfile` completo (sem rede dentro do build no ambiente usado) e publicação.

Acessibilidade revisada (2026-12-26): botões de linha com nome que inclui o item (“Editar Cliente X”, “Receber Parcela 1, Cliente, R$ 100,00”); aviso de sucesso em região `role="status"` sempre presente; foco volta ao botão que abriu o formulário e vai para o conteúdo quando o item clicado some; campos obrigatórios marcados; erros de login e de troca de senha ligados aos campos com `aria-invalid`/`aria-describedby`. Verificado com axe-core (WCAG 2.1 AA, sem violações) em 375/1280 e fluxo de teclado no Chromium com a API simulada.

Publicação (2026-12-27): o Admin está no ar em `nextcore.dev.br/admin`. O domínio passou do site estático `nextcore` para o serviço web `nextcore-web` (Docker, plano free, Oregon, health check `/healthz`), conectado ao MongoDB Atlas (banco `nextcore`), com o primeiro usuário criado por `ADMIN_BOOTSTRAP_*`. Verificado: `/healthz` 200, páginas com um `h1` e login respondendo pela API. O site estático `nextcore` e o serviço provisório `nextcore-app` (suspenso) ficaram sem uso e podem ser apagados.

Pendente: trocar as senhas do banco e do Admin compartilhadas na conversa de configuração, rotina de backup, aviso de privacidade/LGPD para os dados de clientes, outros usuários e recuperação de senha esquecida.

## Verificação executada

- `npm run lint` — sem erros ou avisos.
- `npm run typecheck` — sem erros.
- `npm run build` — concluído; postbuild gerou `robots.txt` (sem sitemap enquanto o domínio não existe).
- Verificação em Chrome headless, rotas principais + 404, nas larguras **375, 768 e 1280**:
  - sem overflow horizontal no documento;
  - um `h1` por página;
  - sem erros de console ou exceções;
  - `lang="pt-BR"`, description, canonical e OG presentes (404 sem canonical);
  - menu mobile abre, foca o botão fechar, trava o scroll e fecha com ESC, devolvendo o scroll.
- Revisão final aplicada: copy centralizada em `src/data`, foco visível reforçado em faixas coloridas, alvos de 44px em todos os links, `Organization` com `@id`/logo e `sameAs` apenas quando configurado, ícones não usados removidos.
- Build de teste com env preenchido: `sitemap.xml`, `robots.txt`, canonical/OG absolutos e formulário de contato com canais reais funcionando.

## Pendências

| Item                | Situação                                      | Ação                                                                                      |
| ------------------- | --------------------------------------------- | ----------------------------------------------------------------------------------------- |
| Nome no INPI        | Não verificado                                | Consultar/registrar antes do lançamento oficial                                           |
| Domínio             | Confirmado: `nextcore.dev.br`                 | `VITE_SITE_URL` definido no Render; rotas servidas por cópias de `index.html` (postbuild) |
| E-mail oficial      | Confirmado: gildemberg.santos@gmail.com       | `VITE_CONTACT_EMAIL` no Render                                                            |
| WhatsApp oficial    | Confirmado: wa.me/558591365507                | Padrão em `src/constants/site.ts`; sobrescrever via `VITE_CONTACT_WHATSAPP` se mudar      |
| LinkedIn oficial    | Confirmado: linkedin.com/in/gildemberg-santos | `VITE_CONTACT_LINKEDIN` no Render                                                         |
| Referências visuais | Imagens anexadas não inspecionadas            | Revisar com quem tem acesso                                                               |
| Node local          | `v22.11.0`                                    | Atualizar para Node 24 LTS (Vite/ESLint pedem versões mais novas)                         |

## Observações

- Canonical/OG usam `window.location.origin` quando `VITE_SITE_URL` está vazio; em produção, definir a variável para fixar a URL correta.
- O formulário de contato monta um `mailto:` local, sem backend nem coleta de dados.
- Textos são derivados do briefing; nenhum cliente, case, métrica ou depoimento foi criado.

## Próximos passos sugeridos

1. Confirmar INPI e domínio.
2. Preencher canais de contato no `.env` e revisar os estados de contato.
3. Revisar copy e identidade visual com o time.
4. Rodar `make test` e nova verificação responsiva no build de produção.
