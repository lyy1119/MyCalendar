// The Go entry supplies the public directory even on deep links.
// Standalone static builds use the relative marker unchanged.
const marker = document.querySelector<HTMLMetaElement>('meta[name="app-base"]')
const directory = new URL(marker?.content || './', document.baseURI)

if (directory.pathname === location.pathname + '/') {
  history.replaceState(history.state, '', directory.pathname + location.search + location.hash)
}

export function appPath(path: string): string {
  return new URL(path.replace(/^\/+/, ''), directory).pathname
}

const configured = import.meta.env.VITE_API_BASE?.trim()
const apiRoot = configured ? new URL(configured.replace(/\/+$/, '') + '/', directory) : directory

export function apiURL(path: string): string {
  return new URL(path.replace(/^\/+/, ''), apiRoot).href
}
