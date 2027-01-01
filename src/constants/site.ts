import type { NavItem } from '@/types/content'

function readEnv(value: unknown) {
  return typeof value === 'string' && value.trim() ? value.trim() : ''
}

export const SITE_URL = readEnv(import.meta.env.VITE_SITE_URL).replace(/\/$/, '')

export const SITE = {
  name: 'NextCore',
  segment: 'Software house',
  slogan: 'Tecnologia que impulsiona ideias.',
  title: 'NextCore — Tecnologia que impulsiona ideias',
  description:
    'Software house especializada em sistemas personalizados, plataformas de gestão, desenvolvimento web, APIs, integrações, automações e inteligência artificial.',
  locale: 'pt_BR',
  lang: 'pt-BR',
  url: SITE_URL,
  ogImage: '/assets/brand/nextcore-og.png',
  ogImageWidth: 1200,
  ogImageHeight: 630,
  ogImageType: 'image/png',
  ogImageAlt: 'NextCore — Tecnologia que impulsiona ideias',
  copyright: `© ${new Date().getFullYear()} NextCore. Todos os direitos reservados.`,
} as const

const DEFAULT_WHATSAPP = '558591365507'

export const CONTACT = {
  email: readEnv(import.meta.env.VITE_CONTACT_EMAIL),
  whatsapp: readEnv(import.meta.env.VITE_CONTACT_WHATSAPP) || DEFAULT_WHATSAPP,
  linkedin: readEnv(import.meta.env.VITE_CONTACT_LINKEDIN),
} as const

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

export const HAS_EMAIL = Boolean(CONTACT.email && EMAIL_PATTERN.test(CONTACT.email))

export const HAS_CONTACT = Boolean(
  HAS_EMAIL || CONTACT.whatsapp.replace(/\D/g, '') || /^https?:\/\//i.test(CONTACT.linkedin),
)

export const NAV_ITEMS: NavItem[] = [
  { label: 'Soluções', to: '/solucoes' },
  { label: 'Projetos', to: '/projetos' },
  { label: 'Sobre', to: '/sobre' },
  { label: 'Contato', to: '/contato' },
  { label: 'Admin', to: '/admin' },
]
