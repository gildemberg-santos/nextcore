import type { Principle } from '@/types/content'

export const PRINCIPLES: Principle[] = [
  {
    id: 'sob-medida',
    order: '01',
    title: 'Sob medida de verdade',
    description: 'Nada de encaixar seu negócio em um molde. Cada solução parte do seu contexto.',
  },
  {
    id: 'complexidade',
    order: '02',
    title: 'Complexidade sob controle',
    description:
      'Arquitetura limpa, decisões explicáveis e código que outros times conseguem evoluir.',
  },
  {
    id: 'ia',
    order: '03',
    title: 'IA com propósito',
    description: 'Tecnologia que resolve problemas reais, não que aparece só para parecer moderna.',
  },
  {
    id: 'parceria',
    order: '04',
    title: 'Parceria de longo prazo',
    description: 'Do primeiro discovery à próxima versão, com transparência e proximidade.',
  },
]
