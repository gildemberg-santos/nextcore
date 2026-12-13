import { computed, onBeforeUnmount, toValue, watch, type MaybeRefOrGetter } from 'vue'
import { useRoute } from 'vue-router'
import { SITE } from '@/constants/site'
import { toAbsoluteUrl } from '@/utils/siteUrl'

type JsonLd = Record<string, unknown> | Array<Record<string, unknown>>

export type SeoOptions = {
  title?: string
  description?: string
  image?: string
  imageAlt?: string
  imageWidth?: number
  imageHeight?: number
  imageType?: string
  type?: 'website' | 'article' | 'profile'
  noindex?: boolean
  jsonLd?: JsonLd
}

const JSON_LD_ID = 'nextcore-jsonld'

function normalizePath(pathname: string) {
  if (!pathname || pathname === '/') return '/'
  return pathname.endsWith('/') ? pathname.slice(0, -1) : pathname
}

function upsertMeta(attr: 'name' | 'property', key: string, content: string) {
  let element = document.head.querySelector<HTMLMetaElement>(`meta[${attr}="${key}"]`)
  if (!element) {
    element = document.createElement('meta')
    element.setAttribute(attr, key)
    document.head.appendChild(element)
  }
  element.setAttribute('content', content)
}

function removeMeta(selector: string) {
  document.head.querySelector(selector)?.remove()
}

function upsertLink(rel: string, href: string) {
  let element = document.head.querySelector<HTMLLinkElement>(`link[rel="${rel}"]`)
  if (!element) {
    element = document.createElement('link')
    element.setAttribute('rel', rel)
    document.head.appendChild(element)
  }
  element.setAttribute('href', href)
}

function upsertJsonLd(jsonLd?: JsonLd) {
  const existing = document.getElementById(JSON_LD_ID)
  if (!jsonLd) {
    existing?.remove()
    return
  }

  const element = (existing as HTMLScriptElement | null) ?? document.createElement('script')
  element.id = JSON_LD_ID
  element.type = 'application/ld+json'
  element.textContent = JSON.stringify(jsonLd)
  if (!existing) document.head.appendChild(element)
}

export function useSeo(options: MaybeRefOrGetter<SeoOptions>) {
  const route = useRoute()
  const resolved = computed(() => toValue(options))
  const canonicalUrl = computed(() => toAbsoluteUrl(normalizePath(route.path)))

  watch(
    [resolved, canonicalUrl],
    () => {
      const seo = resolved.value
      const fullTitle = seo.title ? `${SITE.name} — ${seo.title}` : SITE.title
      const description = seo.description ?? SITE.description
      const image = seo.image ?? SITE.ogImage
      const isDefaultImage = image === SITE.ogImage
      const imageAlt = seo.imageAlt ?? (isDefaultImage ? SITE.ogImageAlt : undefined)
      const imageWidth = seo.imageWidth ?? (isDefaultImage ? SITE.ogImageWidth : undefined)
      const imageHeight = seo.imageHeight ?? (isDefaultImage ? SITE.ogImageHeight : undefined)
      const imageType = seo.imageType ?? (isDefaultImage ? SITE.ogImageType : undefined)
      const imageUrl = toAbsoluteUrl(image)

      document.title = fullTitle
      document.documentElement.lang = SITE.lang

      upsertMeta('name', 'description', description)
      upsertMeta('name', 'author', SITE.name)
      upsertMeta('property', 'og:site_name', SITE.name)
      upsertMeta('property', 'og:locale', SITE.locale)
      upsertMeta('property', 'og:type', seo.type ?? 'website')
      upsertMeta('property', 'og:title', fullTitle)
      upsertMeta('property', 'og:description', description)
      upsertMeta('property', 'og:url', canonicalUrl.value)
      upsertMeta('property', 'og:image', imageUrl)

      if (imageAlt) upsertMeta('property', 'og:image:alt', imageAlt)
      else removeMeta('meta[property="og:image:alt"]')

      if (imageWidth) upsertMeta('property', 'og:image:width', String(imageWidth))
      else removeMeta('meta[property="og:image:width"]')

      if (imageHeight) upsertMeta('property', 'og:image:height', String(imageHeight))
      else removeMeta('meta[property="og:image:height"]')

      if (imageType) upsertMeta('property', 'og:image:type', imageType)
      else removeMeta('meta[property="og:image:type"]')

      upsertMeta('name', 'twitter:card', 'summary_large_image')
      upsertMeta('name', 'twitter:title', fullTitle)
      upsertMeta('name', 'twitter:description', description)
      upsertMeta('name', 'twitter:image', imageUrl)

      if (imageAlt) upsertMeta('name', 'twitter:image:alt', imageAlt)
      else removeMeta('meta[name="twitter:image:alt"]')

      if (seo.noindex) {
        upsertMeta('name', 'robots', 'noindex, nofollow')
        removeMeta('link[rel="canonical"]')
      } else {
        removeMeta('meta[name="robots"]')
        upsertLink('canonical', canonicalUrl.value)
      }

      upsertJsonLd(seo.jsonLd)
    },
    { immediate: true },
  )

  onBeforeUnmount(() => {
    document.getElementById(JSON_LD_ID)?.remove()
  })
}
