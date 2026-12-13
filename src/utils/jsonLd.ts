import { CONTACT, HAS_EMAIL, SITE } from '@/constants/site'
import type { Service } from '@/types/content'
import { getAbsoluteSiteUrl, organizationId } from './siteUrl'

export function organizationNode(): Record<string, unknown> {
  const node: Record<string, unknown> = {
    '@type': 'Organization',
    '@id': organizationId(),
    name: SITE.name,
    url: getAbsoluteSiteUrl('/'),
    logo: {
      '@type': 'ImageObject',
      url: getAbsoluteSiteUrl('/assets/brand/nextcore-icon-512.png'),
      width: 512,
      height: 512,
    },
    description: SITE.description,
    slogan: SITE.slogan,
  }

  if (HAS_EMAIL) node.email = CONTACT.email
  if (/^https?:\/\//i.test(CONTACT.linkedin)) node.sameAs = [CONTACT.linkedin]

  return node
}

export function websiteNode(): Record<string, unknown> {
  return {
    '@type': 'WebSite',
    '@id': getAbsoluteSiteUrl('/#website'),
    name: SITE.name,
    url: getAbsoluteSiteUrl('/'),
    inLanguage: SITE.lang,
    description: SITE.description,
    publisher: { '@id': organizationId() },
  }
}

export function serviceNode(service: Service): Record<string, unknown> {
  return {
    '@type': 'Service',
    name: service.title,
    serviceType: service.title,
    description: service.description,
    url: getAbsoluteSiteUrl(`/solucoes/${service.slug}`),
    provider: {
      '@type': 'Organization',
      '@id': organizationId(),
      name: SITE.name,
      url: getAbsoluteSiteUrl('/'),
    },
  }
}

export function breadcrumbNode(
  items: Array<{ name: string; path: string }>,
): Record<string, unknown> {
  return {
    '@type': 'BreadcrumbList',
    itemListElement: items.map((item, index) => ({
      '@type': 'ListItem',
      position: index + 1,
      name: item.name,
      item: getAbsoluteSiteUrl(item.path),
    })),
  }
}
