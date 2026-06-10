// MoneyNote service worker: offline app shell + asset caching.
// API requests always go to the network so data is never stale.
const CACHE = 'moneynote-v1'

self.addEventListener('install', (event) => {
  event.waitUntil(
    caches.open(CACHE).then((c) => c.addAll(['/', '/manifest.webmanifest'])),
  )
  self.skipWaiting()
})

self.addEventListener('activate', (event) => {
  event.waitUntil(
    caches.keys().then((keys) =>
      Promise.all(keys.filter((k) => k !== CACHE).map((k) => caches.delete(k))),
    ),
  )
  self.clients.claim()
})

self.addEventListener('fetch', (event) => {
  const req = event.request
  if (req.method !== 'GET') return
  const url = new URL(req.url)
  if (url.origin !== self.location.origin) return
  // Never cache API calls.
  if (url.pathname.startsWith('/api/')) return

  // Navigations: network-first, fall back to cached shell when offline.
  if (req.mode === 'navigate') {
    event.respondWith(
      fetch(req)
        .then((resp) => {
          caches.open(CACHE).then((c) => c.put('/', resp.clone()))
          return resp
        })
        .catch(() => caches.match('/')),
    )
    return
  }

  // Static assets and icons: cache-first, then network.
  if (url.pathname.startsWith('/assets/') || url.pathname.startsWith('/icons/')) {
    event.respondWith(
      caches.match(req).then(
        (hit) =>
          hit ||
          fetch(req).then((resp) => {
            const copy = resp.clone()
            caches.open(CACHE).then((c) => c.put(req, copy))
            return resp
          }),
      ),
    )
  }
})
