import { SITE_URL } from '@/constants/site'

const CONTAINER_ID = 'GTM-TLGZ3RKW'

let loaded = false

export const isAdminPath = (path: string) => path === '/admin' || path.startsWith('/admin/')

export const hasTagManager = () => loaded

/**
 * Loads Google Tag Manager on the published public site only: never in development
 * and never on the Admin, which shows customer data.
 */
export function loadTagManager(path: string) {
  if (loaded || isAdminPath(path) || !SITE_URL) return
  if (window.location.origin !== SITE_URL) return
  loaded = true
  const scope = window as typeof window & { dataLayer?: Array<Record<string, unknown>> }
  scope.dataLayer = scope.dataLayer ?? []
  scope.dataLayer.push({ 'gtm.start': Date.now(), event: 'gtm.js' })
  const script = document.createElement('script')
  script.async = true
  script.src = `https://www.googletagmanager.com/gtm.js?id=${CONTAINER_ID}`
  document.head.appendChild(script)
}
