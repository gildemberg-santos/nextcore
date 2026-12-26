import { readFile, writeFile, access } from 'node:fs/promises'
import { join } from 'node:path'

const root = process.cwd()
const dist = join(root, 'dist')

function parseEnvFile(content) {
  const values = {}
  for (const line of content.split(/\r?\n/)) {
    const match = line.match(/^\s*([\w.-]+)\s*=\s*(.*)\s*$/)
    if (!match) continue
    const [, key, raw] = match
    const value = raw.trim().replace(/^['"]|['"]$/g, '')
    values[key] = value
  }
  return values
}

async function readEnv(name) {
  try {
    const content = await readFile(join(root, name), 'utf8')
    return parseEnvFile(content)
  } catch {
    return {}
  }
}

async function resolveSiteUrl() {
  if (process.env.VITE_SITE_URL?.trim()) return process.env.VITE_SITE_URL.trim().replace(/\/$/, '')

  for (const file of ['.env.local', '.env.production', '.env']) {
    const env = await readEnv(file)
    if (env.VITE_SITE_URL?.trim()) return env.VITE_SITE_URL.trim().replace(/\/$/, '')
  }

  return ''
}

async function resolveServiceSlugs() {
  const source = await readFile(join(root, 'src/data/services.ts'), 'utf8')
  return [...source.matchAll(/slug:\s*'([^']+)'/g)].map((match) => match[1])
}

async function ensureDist() {
  try {
    await access(join(dist, 'index.html'))
  } catch {
    throw new Error('dist/index.html não encontrado. Rode "vite build" antes do postbuild.')
  }
}

const SITE_URL = await resolveSiteUrl()
const slugs = await resolveServiceSlugs()
const paths = [
  '/',
  '/solucoes',
  '/projetos',
  '/sobre',
  '/contato',
  ...slugs.map((slug) => `/solucoes/${slug}`),
]
const today = new Date().toISOString().slice(0, 10)

await ensureDist()

const robots = SITE_URL
  ? `User-agent: *\nAllow: /\nDisallow: /admin\n\nSitemap: ${SITE_URL}/sitemap.xml\n`
  : 'User-agent: *\nAllow: /\nDisallow: /admin\n'

await writeFile(join(dist, 'robots.txt'), robots, 'utf8')

if (SITE_URL) {
  const indexPath = join(dist, 'index.html')
  const html = await readFile(indexPath, 'utf8')
  const absoluteImage = `${SITE_URL}/assets/brand/nextcore-og.png`
  const updatedHtml = html.replaceAll(
    'content="/assets/brand/nextcore-og.png"',
    `content="${absoluteImage}"`,
  )
  if (updatedHtml !== html) await writeFile(indexPath, updatedHtml, 'utf8')

  const urls = paths
    .map(
      (path) =>
        `  <url>\n    <loc>${SITE_URL}${path}</loc>\n    <lastmod>${today}</lastmod>\n    <changefreq>${path === '/' ? 'weekly' : 'monthly'}</changefreq>\n    <priority>${path === '/' ? '1.0' : path === '/solucoes' ? '0.9' : '0.8'}</priority>\n  </url>`,
    )
    .join('\n')

  const sitemap = `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls}\n</urlset>\n`

  await writeFile(join(dist, 'sitemap.xml'), sitemap, 'utf8')
  console.log(`postbuild: robots.txt, sitemap.xml e OG absoluto gerados para ${SITE_URL}`)
} else {
  console.log(
    'postbuild: VITE_SITE_URL não definido. robots.txt gerado sem sitemap; canonical/OG absolutos ficam pendentes.',
  )
}
