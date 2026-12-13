import { CONTACT, HAS_EMAIL } from '@/constants/site'
import type { IconName } from '@/types/icons'

export type ContactLink = {
  id: string
  label: string
  href: string
  icon: IconName
  external?: boolean
}

export function getContactLinks(): ContactLink[] {
  const links: ContactLink[] = []

  if (HAS_EMAIL) {
    links.push({
      id: 'email',
      label: CONTACT.email,
      href: `mailto:${CONTACT.email}`,
      icon: 'mail',
    })
  }

  if (CONTACT.whatsapp) {
    const digits = CONTACT.whatsapp.replace(/\D/g, '')
    if (digits) {
      links.push({
        id: 'whatsapp',
        label: 'WhatsApp',
        href: `https://wa.me/${digits}`,
        icon: 'whatsapp',
        external: true,
      })
    }
  }

  if (CONTACT.linkedin && /^https?:\/\//i.test(CONTACT.linkedin)) {
    links.push({
      id: 'linkedin',
      label: 'LinkedIn',
      href: CONTACT.linkedin,
      icon: 'linkedin',
      external: true,
    })
  }

  return links
}
