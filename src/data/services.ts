import type { Service } from '@/types/content'

export const SERVICES: Service[] = [
  {
    id: 'sistemas-personalizados',
    slug: 'sistemas-personalizados',
    order: '01',
    title: 'Sistemas personalizados',
    subtitle: 'Software sob medida para processos que não cabem em soluções prontas.',
    summary:
      'Quando a operação tem regras próprias, planilhas e sistemas genéricos viram gargalo. Desenvolvemos sistemas que acompanham o seu processo — e não o contrário.',
    description:
      'Cada negócio tem uma engrenagem própria. Construímos sistemas sob medida para organizar informações, automatizar etapas e dar ao seu time uma ferramenta que realmente acompanha a operação. Do escopo à evolução, com arquitetura pensada para crescer.',
    icon: 'systems',
    deliverables: [
      'Mapeamento do processo e das regras de negócio',
      'Arquitetura e modelagem de dados',
      'Interface web responsiva',
      'Perfis e permissões de acesso',
      'Relatórios e dashboards',
      'Documentação e treinamento',
    ],
    fit: [
      'Processos específicos que nenhum SaaS atende por completo',
      'Operações que cresceram e precisam de controle',
      'Necessidade de integrar áreas e dados dispersos',
    ],
    related: ['plataformas-de-gestao', 'integracoes', 'automacoes'],
  },
  {
    id: 'plataformas-de-gestao',
    slug: 'plataformas-de-gestao',
    order: '02',
    title: 'Plataformas de gestão',
    subtitle: 'Um só lugar para acompanhar a operação e decidir com clareza.',
    summary:
      'Centralizamos dados, tarefas e indicadores em plataformas de gestão desenhadas para a rotina do seu time. Menos abas, mais visão.',
    description:
      'Quando a informação está espalhada, decidir fica mais lento. Desenhamos plataformas de gestão que reúnem o que importa: dados, pessoas, tarefas e indicadores. A operação inteira em uma visão clara, com acessos e fluxos adequados a cada área.',
    icon: 'platform',
    deliverables: [
      'Dashboards e indicadores',
      'Gestão de usuários e permissões',
      'Fluxos de aprovação e tarefas',
      'Histórico e auditoria',
      'Exportação e relatórios',
      'Integração com sistemas existentes',
    ],
    fit: [
      'Times que operam com planilhas e ferramentas desconectadas',
      'Gestores que precisam de visão em tempo real',
      'Processos internos com etapas e aprovações',
    ],
    related: ['sistemas-personalizados', 'web-e-apis', 'integracoes'],
  },
  {
    id: 'web-e-apis',
    slug: 'web-e-apis',
    order: '03',
    title: 'Desenvolvimento web e APIs',
    subtitle: 'Interfaces rápidas e APIs sólidas para produtos que precisam escalar.',
    summary:
      'Construímos aplicações web e APIs com foco em performance, segurança e manutenção. A base certa para o produto evoluir sem travar.',
    description:
      'Um produto digital é tão bom quanto a base que o sustenta. Desenvolvemos aplicações web e APIs com código organizado, boa performance e documentação. Interfaces que funcionam bem em qualquer tela e serviços preparados para integrar, crescer e evoluir.',
    icon: 'code',
    deliverables: [
      'Aplicações web responsivas',
      'APIs REST e integrações',
      'Autenticação e segurança',
      'Testes e documentação',
      'Deploy e monitoramento',
      'Evolução contínua',
    ],
    fit: [
      'Produtos digitais em criação ou reestruturação',
      'Necessidade de expor dados e serviços',
      'Sites e sistemas que precisam de performance',
    ],
    related: ['sistemas-personalizados', 'integracoes', 'inteligencia-artificial'],
  },
  {
    id: 'integracoes',
    slug: 'integracoes',
    order: '04',
    title: 'Integrações entre sistemas',
    subtitle: 'Seus sistemas conversando, sem retrabalho e sem dados soltos.',
    summary:
      'Conectamos ERPs, CRMs, plataformas e APIs para que a informação circule de forma confiável. Menos digitação, mais consistência.',
    description:
      'Quando os sistemas não se falam, o time vira ponte. Integramos ERPs, CRMs, plataformas e APIs para que os dados circulem com segurança e consistência. Cada fluxo é mapeado, validado e monitorado para reduzir erros e retrabalho.',
    icon: 'integrations',
    deliverables: [
      'Mapeamento de fluxos e dados',
      'Conectores via API, webhooks e arquivos',
      'Normalização e validação',
      'Sincronização e monitoramento',
      'Tratamento de erros e reprocessamento',
      'Documentação das integrações',
    ],
    fit: [
      'Sistemas que não se comunicam',
      'Processos manuais de exportação e importação',
      'Dados duplicados ou inconsistentes',
    ],
    related: ['automacoes', 'web-e-apis', 'plataformas-de-gestao'],
  },
  {
    id: 'automacoes',
    slug: 'automacoes',
    order: '05',
    title: 'Automações empresariais',
    subtitle: 'Fluxos que eliminam tarefas repetitivas e liberam o time.',
    summary:
      'Automatizamos etapas operacionais para reduzir erros e ganhar tempo. A tecnologia assume o trabalho repetitivo; as pessoas ficam com o que exige julgamento.',
    description:
      'Tarefas repetitivas consomem tempo e atenção. Automatizamos fluxos, notificações e rotinas para que a operação ganhe velocidade e consistência. O objetivo não é substituir pessoas, mas devolver a elas o tempo para pensar, atender e decidir.',
    icon: 'automation',
    deliverables: [
      'Mapeamento de tarefas repetitivas',
      'Automação de fluxos e notificações',
      'Integração com e-mail, WhatsApp e sistemas',
      'Regras de negócio e validações',
      'Logs e monitoramento',
      'Evolução dos fluxos',
    ],
    fit: [
      'Rotinas manuais que consomem horas',
      'Processos sujeitos a erro humano',
      'Necessidade de responder rápido e em escala',
    ],
    related: ['integracoes', 'inteligencia-artificial', 'sistemas-personalizados'],
  },
  {
    id: 'inteligencia-artificial',
    slug: 'inteligencia-artificial',
    order: '06',
    title: 'Inteligência artificial',
    subtitle: 'IA aplicada ao negócio, de agentes a análises que geram ação.',
    summary:
      'Usamos inteligência artificial para resolver problemas concretos: atendimento, classificação, busca, análise e geração de conteúdo. Com contexto, controle e propósito.',
    description:
      'Inteligência artificial só faz sentido quando resolve um problema real. Aplicamos IA em atendimento, classificação, busca, análise e geração de conteúdo, sempre com contexto, avaliação de qualidade e controle sobre o que o sistema faz. Tecnologia com propósito, não com efeito.',
    icon: 'ai',
    deliverables: [
      'Diagnóstico de oportunidades de IA',
      'Agentes e assistentes conversacionais',
      'Busca e classificação inteligente',
      'Extração e análise de dados',
      'Integração com bases e sistemas',
      'Avaliação de qualidade e segurança',
    ],
    fit: [
      'Atendimento repetitivo e de alto volume',
      'Dados que precisam virar decisão',
      'Processos que exigem leitura e classificação de conteúdo',
    ],
    related: ['automacoes', 'integracoes', 'sistemas-personalizados'],
  },
]

export function getServiceBySlug(slug: string) {
  return SERVICES.find((service) => service.slug === slug)
}

export function getRelatedServices(service: Service) {
  return (service.related ?? [])
    .map((slug) => getServiceBySlug(slug))
    .filter((related): related is Service => Boolean(related))
}
