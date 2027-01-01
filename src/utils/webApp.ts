const APPS = {
  site: { manifest: '/manifest.webmanifest', title: 'NextCore' },
  admin: { manifest: '/admin.webmanifest', title: 'NC Admin' },
}

/** Points "install app" at the Admin or the public site, following the current route. */
export function applyWebApp(path: string) {
  const app = path === '/admin' || path.startsWith('/admin/') ? APPS.admin : APPS.site
  document.querySelector('link[rel="manifest"]')?.setAttribute('href', app.manifest)
  document
    .querySelector('meta[name="apple-mobile-web-app-title"]')
    ?.setAttribute('content', app.title)
}
