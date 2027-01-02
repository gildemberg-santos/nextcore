import { readonly, ref } from 'vue'

export type Consent = 'granted' | 'denied'

// Bump the version when the purposes change, so visitors are asked again.
const STORAGE_KEY = 'nextcore-cookie-consent-v1'

function read(): Consent | null {
  try {
    const value = window.localStorage.getItem(STORAGE_KEY)
    return value === 'granted' || value === 'denied' ? value : null
  } catch {
    return null
  }
}

const consent = ref<Consent | null>(read())
const bannerOpen = ref(consent.value === null)
/** True when the visitor reopened the banner, which then takes focus. */
const reopened = ref(false)

/** Google Analytics cookies are set on the site's domain and its parents. */
function removeAnalyticsCookies() {
  const parts = window.location.hostname.split('.')
  const domains = ['', ...parts.map((_, index) => `; domain=.${parts.slice(index).join('.')}`)]
  for (const cookie of document.cookie.split(';')) {
    const name = cookie.split('=')[0]?.trim() ?? ''
    if (name !== '_gid' && !/^_(ga|gcl)/.test(name)) continue
    for (const domain of domains) {
      document.cookie = `${name}=; Max-Age=0; path=/${domain}`
    }
  }
}

function choose(value: Consent) {
  const withdrawn = consent.value === 'granted' && value === 'denied'
  consent.value = value
  bannerOpen.value = false
  reopened.value = false
  try {
    window.localStorage.setItem(STORAGE_KEY, value)
  } catch {
    // Private mode without storage: the choice lasts for this visit only.
  }
  if (withdrawn) {
    removeAnalyticsCookies()
    // Scripts already running only stop with a new page.
    window.location.reload()
  }
}

function reopen() {
  reopened.value = true
  bannerOpen.value = true
}

export function useConsent() {
  return {
    consent: readonly(consent),
    bannerOpen: readonly(bannerOpen),
    reopened: readonly(reopened),
    choose,
    reopen,
  }
}
