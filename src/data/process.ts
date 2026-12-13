import type { ProcessStep } from '@/types/content'

export const PROCESS_STEPS: ProcessStep[] = [
  {
    id: 'descoberta',
    order: '01',
    title: 'Descoberta',
    description:
      'Entendemos o negócio, o processo e o problema real antes de escrever a primeira linha.',
    detail:
      'Conversamos com quem vive a operação, mapeamos o contexto e separamos sintoma de causa. O ponto de partida é sempre o problema certo.',
  },
  {
    id: 'direcao',
    order: '02',
    title: 'Direção',
    description:
      'Definimos arquitetura, escopo e prioridades. Um plano claro, sem promessas vazias.',
    detail:
      'Traduzimos a descoberta em decisões técnicas e de produto. Você sabe o que será construído, por quê e em qual ordem.',
  },
  {
    id: 'construcao',
    order: '03',
    title: 'Construção',
    description:
      'Design e desenvolvimento em ciclos curtos, com entregas visíveis e feedback contínuo.',
    detail:
      'Trabalhamos em incrementos. Cada entrega pode ser vista, testada e ajustada antes da próxima etapa — sem caixas-pretas.',
  },
  {
    id: 'evolucao',
    order: '04',
    title: 'Evolução',
    description: 'Medimos, ajustamos e escalamos. O produto continua vivo depois do lançamento.',
    detail:
      'Lançar é o começo. Acompanhamos o uso, identificamos melhorias e evoluímos a solução junto com o seu negócio.',
  },
]
