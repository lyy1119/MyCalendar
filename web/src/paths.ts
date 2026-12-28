// All client routes are single segments. Freeze the directory before the
// history API changes location. The public origin and prefix come from the URL.
const directory = new URL('./', document.baseURI)

export function appPath(path: string): string {
  return new URL(path.replace(/^\/+/, ''), directory).pathname
}

const configured = import.meta.env.VITE_API_BASE?.trim()
const apiRoot = configured ? new URL(configured.replace(/\/+$/, '') + '/', directory) : directory

export function apiURL(path: string): string {
  return new URL(path.replace(/^\/+/, ''), apiRoot).href
}
