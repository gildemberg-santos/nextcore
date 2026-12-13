import { SERVICES } from '@/data/services'

export const FOOTER_SOLUTIONS = SERVICES.map((service) => ({
  label: service.title,
  to: `/solucoes/${service.slug}`,
}))

export const FOOTER_COMPANY = [
  { label: 'Início', to: '/' },
  { label: 'Soluções', to: '/solucoes' },
  { label: 'Sobre', to: '/sobre' },
  { label: 'Contato', to: '/contato' },
]

export const FOOTER_COPY = {
  intro:
    'Sistemas, plataformas, integrações, automações e inteligência artificial para negócios que querem ir além.',
  solutionsTitle: 'Soluções',
  companyTitle: 'Empresa',
  contactTitle: 'Contato',
  madeWith: 'Feito com Vue.js',
  backToTop: 'Voltar ao topo',
}
