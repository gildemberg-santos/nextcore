import type { PaletteTone } from '@/types/content'

export const BRAND_MEANING = {
  eyebrow: '02 — O núcleo',
  title: 'Next é direção. Core é essência.',
  titleParts: {
    lead: 'Next é direção.',
    accent: 'Core é essência.',
  },
  intro:
    'NextCore nasce da união entre próximo e núcleo. É a tecnologia que enxerga o futuro sem perder a estrutura que sustenta o presente — a base que impulsiona negócios.',
  pillars: [
    {
      id: 'next',
      label: 'Next',
      title: 'Direção',
      description: 'Próximo, futuro, evolução e inovação.',
    },
    {
      id: 'core',
      label: 'Core',
      title: 'Essência',
      description: 'Núcleo, estrutura central, a base que sustenta o crescimento.',
    },
  ],
  linkLabel: 'Conheça a NextCore',
}

export const PALETTE: PaletteTone[] = [
  {
    id: 'electric',
    name: 'Azul elétrico',
    hex: '#0B63F6',
    meaning: 'Direção e movimento.',
  },
  {
    id: 'navy',
    name: 'Azul profundo',
    hex: '#0A2A6B',
    meaning: 'Estrutura e confiança.',
  },
  {
    id: 'ink',
    name: 'Preto',
    hex: '#0B0B0B',
    meaning: 'Contraste e foco.',
  },
  {
    id: 'paper',
    name: 'Branco',
    hex: '#F5F7FA',
    meaning: 'Respiro e clareza.',
    onLight: true,
  },
]
