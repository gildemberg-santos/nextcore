import { readFile, writeFile, access, mkdir } from 'node:fs/promises'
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

/** Title and description of every public route but the home page, which index.html already has. */
async function resolvePageSeo() {
  const pages = JSON.parse(await readFile(join(root, 'src/data/seo.json'), 'utf8'))
  const source = await readFile(join(root, 'src/data/services.ts'), 'utf8')
  const services = source.matchAll(
    /slug:\s*'([^']+)',[\s\S]*?title:\s*'([^']+)',\s*subtitle:\s*'([^']+)'/g,
  )
  for (const [, slug, title, description] of services) {
    pages[`/solucoes/${slug}`] = { title, description }
  }
  return pages
}

const escapeHtml = (value) =>
  value.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('"', '&quot;')

/** Crawlers and link previews read this before any script runs; useSeo keeps it afterwards. */
function withPageHead(html, path, { title, description }) {
  const fullTitle = escapeHtml(`NextCore — ${title}`)
  let result = html.replace(/<title>[^<]*<\/title>/, () => `<title>${fullTitle}</title>`)
  const metas = {
    'name="description"': escapeHtml(description),
    'property="og:title"': fullTitle,
    'property="og:description"': escapeHtml(description),
    'name="twitter:title"': fullTitle,
    'name="twitter:description"': escapeHtml(description),
  }
  for (const [key, value] of Object.entries(metas)) {
    const tag = new RegExp(`(<meta\\s+${key}\\s+content=")[^"]*`)
    if (!tag.test(result)) throw new Error(`postbuild: meta ${key} não encontrada no index.html`)
    result = result.replace(tag, (_match, start) => `${start}${value}`)
  }
  if (!SITE_URL) return result
  const url = `${SITE_URL}${path}`
  return result.replace(
    '</head>',
    () =>
      `  <link rel="canonical" href="${url}" />\n    <meta property="og:url" content="${url}" />\n  </head>`,
  )
}

async function resolveAdminPaths() {
  const source = await readFile(join(root, 'src/data/admin.ts'), 'utf8')
  const nav = [...source.matchAll(/to:\s*'(\/admin[^']*)'/g)].map((match) => match[1])
  return ['/admin/entrar', ...nav]
}

/**
 * Static hosts that ignore SPA rewrites (Render static sites without a dashboard rule)
 * answer 404 for /projetos. A copy of index.html per known route makes every page load
 * directly; 404.html lets unknown routes show the app's own not-found page.
 */
async function writeRouteEntries(routes) {
  const html = await readFile(join(dist, 'index.html'), 'utf8')
  // The Admin installs as its own app, so its pages must declare it before any script runs.
  const adminHtml = html
    .replace('href="/manifest.webmanifest"', 'href="/admin.webmanifest"')
    .replace(
      'name="apple-mobile-web-app-title" content="NextCore"',
      'name="apple-mobile-web-app-title" content="NC Admin"',
    )
  for (const route of routes) {
    if (route === '/') continue
    const dir = join(dist, route)
    await mkdir(dir, { recursive: true })
    await writeFile(
      join(dir, 'index.html'),
      route.startsWith('/admin')
        ? adminHtml
        : pageSeo[route]
          ? withPageHead(html, route, pageSeo[route])
          : html,
      'utf8',
    )
  }
  await writeFile(join(dist, '404.html'), html, 'utf8')
}

async function ensureDist() {
  try {
    await access(join(dist, 'index.html'))
  } catch {
    throw new Error('dist/index.html não encontrado. Rode "vite build" antes do postbuild.')
  }
}

const SITE_URL = await resolveSiteUrl()
const pageSeo = await resolvePageSeo()
const paths = ['/', ...Object.keys(pageSeo)]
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

const adminPaths = await resolveAdminPaths()
await writeRouteEntries([...paths, ...adminPaths])
console.log(
  `postbuild: index.html copiado para ${paths.length - 1 + adminPaths.length} rotas e 404.html`,
)
