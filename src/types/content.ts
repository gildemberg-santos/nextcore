export type NavItem = {
  label: string
  to: string
  hash?: string
}

export type ServiceIconName = 'systems' | 'platform' | 'code' | 'integrations' | 'automation' | 'ai'

export type Service = {
  id: string
  slug: string
  order: string
  title: string
  subtitle: string
  summary: string
  description: string
  icon: ServiceIconName
  deliverables: string[]
  fit: string[]
  related?: string[]
}

export type ProcessStep = {
  id: string
  order: string
  title: string
  description: string
  detail: string
}

export type Principle = {
  id: string
  order: string
  title: string
  description: string
}

export type PaletteTone = {
  id: string
  name: string
  hex: string
  meaning: string
  onLight?: boolean
}

export type ProjectKind = 'product' | 'client'

export type ProjectImage = {
  /** Base path without size suffix; files are `<base>-640.webp` and `<base>-1280.webp`. */
  base: string
  alt: string
}

export type Project = {
  id: string
  name: string
  kind: ProjectKind
  category: string
  summary: string
  highlights: string[]
  stack: string[]
  url: string
  image: ProjectImage
  /** Extra screens shown below the cover image. */
  extraImages?: ProjectImage[]
}
