import { SERVICES } from '@/data/services'

export const FOOTER_SOLUTIONS = SERVICES.map((service) => ({
  label: service.title,
  to: `/solucoes/${service.slug}`,
}))

export const FOOTER_COMPANY = [
  { label: 'Soluções', to: '/solucoes' },
  { label: 'Projetos', to: '/projetos' },
  { label: 'Sobre', to: '/sobre' },
  { label: 'Contato', to: '/contato' },
]

export const FOOTER_COPY = {
  intro:
    'Sistemas, plataformas, integrações, automações e inteligência artificial para negócios que querem ir além.',
  solutionsTitle: 'Soluções',
  companyTitle: 'Navegação',
  contactTitle: 'Contato',
  privacy: 'Aviso de privacidade',
  cookies: 'Preferências de cookies',
  madeWith: 'Feito com Vue.js',
  backToTop: 'Voltar ao topo',
}
