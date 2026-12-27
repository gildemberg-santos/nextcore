import type { Project } from '@/types/content'

export const PROJECTS: Project[] = [
  {
    id: 'cardapio',
    name: 'Cardápio',
    kind: 'product',
    category: 'Alimentação',
    summary:
      'Cardápio digital e gestão de pedidos para pizzarias, hamburguerias, restaurantes, cafeterias e outros negócios de alimentação.',
    highlights: [
      'Pedido pelo link da loja e pelo QR code da mesa, sem criar conta',
      'Pedidos, balcão, mesas, caixa, estoque e tela da cozinha',
      'Cardápio, bairros e taxas, cupons, relatórios e usuários',
    ],
    stack: ['Go', 'MongoDB', 'Vue 3', 'TypeScript', 'Tailwind CSS'],
    url: 'https://cardapio-web-7ei6.onrender.com',
    image: {
      base: '/assets/projects/cardapio',
      alt: 'Cardápio público da Hamburgueria Exemplo, loja de demonstração com dados fictícios: categorias, busca e hambúrgueres com descrição e preço.',
    },
  },
  {
    id: 'agenda',
    name: 'Agenda',
    kind: 'product',
    category: 'Beleza e serviços',
    summary:
      'Agendamento online para barbearias, manicures e serviços de beleza, com várias empresas e dados isolados.',
    highlights: [
      'Cliente marca, consulta e cancela pela página da empresa',
      'Agenda por profissional, bloqueios, clientes, caixa e estoque',
      'Serviços, horários, comissões e regras de agendamento',
    ],
    stack: ['Go', 'MongoDB', 'Vue 3', 'TypeScript', 'Tailwind CSS'],
    url: 'https://agenda-web-xnj6.onrender.com/barbearia-exemplo',
    image: {
      base: '/assets/projects/agenda',
      alt: 'Página pública de agendamento da Barbearia Exemplo, conta de demonstração da Agenda, com serviços e preços.',
    },
  },
  {
    id: 'oficina-mecanica',
    name: 'Oficina Mecânica',
    kind: 'product',
    category: 'Automotivo',
    summary:
      'Gestão de oficinas mecânicas na web: clientes, veículos, ordens de serviço, estoque, caixa e painel.',
    highlights: [
      'Orçamento com validade, aprovação por item e conversão em OS',
      'Contas a receber com sinal, parcelas, fiado e taxa de cartão',
      'Impressão da OS com a logo da oficina',
    ],
    stack: ['Go', 'MongoDB', 'Vue 3', 'TypeScript', 'Tailwind CSS'],
    url: 'https://oficina-mecanica-web.onrender.com',
    image: {
      base: '/assets/projects/oficina-mecanica',
      alt: 'Ordem de serviço da Oficina Exemplo, empresa de demonstração com dados fictícios: troca de óleo, filtro e óleo aprovados, alinhamento recusado pelo cliente e saldo a pagar.',
    },
  },
  {
    id: 'brocados-lanches',
    name: 'Brocados Lanches',
    kind: 'client',
    category: 'Delivery',
    summary:
      'Site de pedidos da Brocados Lanches, com cardápio, personalização, carrinho, checkout e envio do pedido pelo WhatsApp.',
    highlights: [
      'Cotação de entrega calculada no servidor',
      'Pedido salvo e acompanhado por link',
      'Painel com catálogo, loja, pedidos, usuários e auditoria',
    ],
    stack: ['Go', 'MongoDB', 'Vue 3', 'TypeScript'],
    url: 'https://brocados-lanches.onrender.com',
    image: {
      base: '/assets/projects/brocados-lanches',
      alt: 'Página inicial da Brocados Lanches, com o destaque de um combo de hambúrgueres e o botão para abrir o cardápio.',
    },
    extraImages: [
      {
        base: '/assets/projects/brocados-lanches-cardapio',
        alt: 'Cardápio público da Brocados Lanches, com as categorias, a busca e os combos em promoção com foto.',
      },
    ],
  },
  {
    id: 'esquina-da-panelada',
    name: 'Esquina da Panelada',
    kind: 'client',
    category: 'Restaurante',
    summary:
      'Autoatendimento do restaurante self-service Esquina da Panelada: o cliente monta a refeição ou pede a panelada e acompanha o pedido em tempo real.',
    highlights: [
      'Refeição com 1 ou 2 misturas, acompanhamentos e extras, para retirada ou entrega',
      'Cardápio do dia com QR Code nas mesas e acompanhamento ao vivo',
      'Painel com fila da cozinha, cardápio, taxas, caixa e impressão térmica',
    ],
    stack: ['Go', 'MongoDB', 'WebSockets', 'Vue 3', 'TypeScript', 'Tailwind CSS'],
    url: 'https://esquina-da-panelada.onrender.com',
    image: {
      base: '/assets/projects/esquina-da-panelada',
      alt: 'Página inicial da Esquina da Panelada, com o logo, o horário do dia e as opções de ver o cardápio ou fazer o pedido.',
    },
    extraImages: [
      {
        base: '/assets/projects/esquina-da-panelada-cardapio',
        alt: 'Cardápio de hoje da Esquina da Panelada, com os preços da refeição e da panelada e as misturas do dia.',
      },
    ],
  },
  {
    id: 'matheus-oliveira',
    name: 'Matheus Oliveira',
    kind: 'client',
    category: 'Portfólio',
    summary:
      'Portfólio pessoal de Matheus Oliveira, com trajetória, linha do tempo e páginas de cases.',
    highlights: [
      'Páginas próprias para cada case',
      'SEO por página, JSON-LD e sitemap',
      'Animações que respeitam a preferência por menos movimento',
    ],
    stack: ['React 19', 'TypeScript', 'Vite', 'Tailwind CSS'],
    url: 'https://matheus-oliveira.onrender.com',
    image: {
      base: '/assets/projects/matheus-oliveira',
      alt: 'Página inicial do portfólio de Matheus Oliveira, com o título “Product Designer para pessoas, produtos e novas possibilidades”.',
    },
  },
]

export const PROJECT_KIND_LABEL: Record<Project['kind'], string> = {
  product: 'Produto NextCore',
  client: 'Projeto para cliente',
}

export const PROJECTS_COPY = {
  hero: {
    eyebrow: 'Projetos',
    title: 'Sistemas no ar, feitos pela NextCore.',
    intro:
      'Produtos próprios para segmentos que se repetem e projetos sob medida para clientes. Cada um nasce de uma operação real e continua evoluindo.',
    primaryCta: 'Iniciar um projeto',
    secondaryCta: 'Explorar soluções',
  },
  list: {
    eyebrow: '01 — Portfólio',
    title: 'O que já está funcionando.',
    intro:
      'Os produtos atendem várias empresas, cada uma com seus dados isolados. Os links abrem a versão publicada de cada projeto.',
  },
  home: {
    eyebrow: '05 — Projetos',
    title: 'Ideias que já viraram sistema.',
    intro:
      'Cardápio digital, agendamento, gestão de oficina, delivery, autoatendimento de restaurante e portfólio: projetos publicados que mostram como trabalhamos.',
    linkLabel: 'Ver todos os projetos',
  },
  card: {
    visit: 'Ver projeto',
    imageWidth: 1280,
    imageHeight: 800,
    stackLabel: 'Tecnologias',
  },
  cta: {
    title: 'Seu negócio pode ser o próximo projeto.',
    description:
      'Conte o desafio. A NextCore avalia se um dos produtos já resolve ou se o caminho é um sistema sob medida.',
  },
}
