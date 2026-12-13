export const CONTACT_PAGE = {
  hero: {
    eyebrow: 'Contato',
    title: 'Vamos construir o próximo núcleo?',
    intro:
      'Conte o que você quer construir. O caminho mais rápido para orçamento e primeiras dúvidas é o WhatsApp — a conversa abre com uma mensagem pronta.',
  },
  whatsapp: {
    eyebrow: 'Contato direto',
    title: 'Prefere conversar agora?',
    description:
      'Chame no WhatsApp para falar sobre orçamento, prazos e o que você quer construir. A mensagem já vai preenchida — você revisa antes de enviar.',
    cta: 'Falar no WhatsApp',
    message: 'Olá! Vim pelo site da NextCore e gostaria de falar sobre um orçamento.',
  },
  steps: {
    eyebrow: '01 — Próximo passo',
    title: 'O que acontece depois.',
    tipsTitle: 'O que ajuda a conversar',
    items: [
      {
        id: 'conversa',
        order: '01',
        title: 'Você conta o desafio',
        description:
          'Contexto, objetivo e o que já existe. Não precisa ter tudo definido — a conversa ajuda a organizar.',
      },
      {
        id: 'direcao',
        order: '02',
        title: 'Nós organizamos o caminho',
        description:
          'Avaliamos o cenário, as possibilidades e o que faz sentido construir primeiro.',
      },
      {
        id: 'construcao',
        order: '03',
        title: 'Construímos juntos',
        description: 'Escopo, arquitetura e entregas em ciclos curtos, com acompanhamento próximo.',
      },
    ],
    tips: [
      'O problema ou a oportunidade que você quer resolver',
      'Como o processo funciona hoje',
      'Sistemas e ferramentas já utilizados',
      'Prazo ou janela desejada',
      'Restrições e prioridades do negócio',
    ],
  },
  launch: {
    badge: 'Em breve',
    title: 'Canais oficiais em definição.',
    description:
      'A NextCore está em fase de lançamento. Em breve, nossos canais de atendimento estarão disponíveis. Enquanto isso, explore as soluções e volte para conversar.',
  },
  channels: {
    eyebrow: 'Outros canais',
    linkLabel: 'Explorar soluções',
  },
  form: {
    eyebrow: 'Briefing',
    title: 'Conte sobre o projeto.',
    intro:
      'Preencha os campos abaixo. O envio abre seu aplicativo de e-mail com o briefing pronto para revisar.',
    fields: {
      name: { label: 'Nome', placeholder: 'Seu nome' },
      email: { label: 'E-mail', placeholder: 'voce@empresa.com' },
      company: { label: 'Empresa', placeholder: 'Nome da empresa' },
      service: { label: 'Solução de interesse', placeholder: 'Selecione uma frente' },
      message: {
        label: 'Mensagem',
        placeholder: 'Contexto, objetivo e o que você quer construir.',
      },
    },
    submit: 'Preparar e-mail',
    privacy:
      'Nenhum dado é enviado para servidores da NextCore. O briefing é montado localmente no seu aplicativo de e-mail.',
  },
  faq: {
    eyebrow: '02 — Dúvidas',
    title: 'Antes de começar.',
    items: [
      {
        id: 'pequenos-negocios',
        question: 'Vocês atendem pequenos negócios?',
        answer:
          'Sim. A NextCore está preparada para desenvolver desde soluções específicas para pequenos negócios até plataformas tecnológicas mais complexas.',
      },
      {
        id: 'orcamento',
        question: 'Como funciona o orçamento?',
        answer:
          'Cada projeto começa pela descoberta. A partir do escopo e das prioridades, organizamos uma proposta com etapas e entregas claras.',
      },
      {
        id: 'ia',
        question: 'Vocês trabalham com inteligência artificial?',
        answer:
          'Sim. Aplicamos IA a problemas concretos, com contexto, avaliação de qualidade e integração aos sistemas do negócio.',
      },
      {
        id: 'prazo',
        question: 'Qual é o prazo de um projeto?',
        answer:
          'Depende do escopo e do ritmo de validação. O plano é definido na etapa de direção, com entregas em ciclos curtos.',
      },
    ],
  },
}
