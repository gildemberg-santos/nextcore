import { SITE_URL } from '@/constants/site'

function getSiteOrigin() {
  if (SITE_URL) return SITE_URL
  if (typeof window !== 'undefined') return window.location.origin
  return ''
}

export function toAbsoluteUrl(value: string) {
  if (/^https?:\/\//i.test(value)) return value
  const origin = getSiteOrigin()
  if (!origin) return value
  const path = value.startsWith('/') ? value : `/${value}`
  return `${origin}${path}`
}

export function getAbsoluteSiteUrl(path = '/') {
  return toAbsoluteUrl(path)
}

export function organizationId() {
  return getAbsoluteSiteUrl('/#organization')
}
