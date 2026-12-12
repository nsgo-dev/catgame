const cacheName = "catgame-offline-v1";
const root = self.registration.scope;
const index = new URL("index.html", root).href;
const writing = new Map();

self.addEventListener("activate", event => event.waitUntil(self.clients.claim()));

async function loadModule(event) {
  const request = event.request;
  const cache = await caches.open(cacheName).catch(() => null);
  const hit = await cache?.match(request, { ignoreVary: true }).catch(() => null);
  if (hit) return hit;

  // Store the response already being streamed to the game. Never prefetch another copy or both encodings.
  const response = await fetch(request);
  if (cache && response.status === 200 && !response.headers.get("Content-Type")?.includes("text/html")) {
    const write = cache.put(request, response.clone())
      .catch(error => console.warn("无法缓存游戏包", error))
      .finally(() => writing.delete(request.url));
    writing.set(request.url, write);
    event.waitUntil(write);
  }
  return response;
}

async function networkFirst(request, key) {
  const cached = () => caches.match(key, { cacheName, ignoreVary: true }).catch(() => null);
  if (!self.navigator.onLine) {
    const saved = await cached();
    if (saved) return saved;
  }
  const response = await fetch(request, { cache: "no-cache" }).catch(() => null);
  if (response?.ok) return response;
  return await cached() || response || Response.error();
}

self.addEventListener("fetch", event => {
  const request = event.request;
  if (request.method !== "GET" || !request.url.startsWith(root) || request.headers.has("Range")) return;
  const url = new URL(request.url);
  const path = url.pathname.slice(new URL(root).pathname.length);
  if (request.mode === "navigate" && (path === "" || path === "index.html")) {
    event.respondWith(networkFirst(request, index));
  } else if (/^app\.[a-f0-9]+\.wasm(\.gzip)?$/.test(path)) {
    event.respondWith(loadModule(event));
  } else if (/\.[a-f0-9]{10}\./.test(path)) {
    event.respondWith(caches.match(request, { cacheName, ignoreVary: true }).catch(() => null)
      .then(hit => hit || fetch(request)));
  } else if (/^(island(-tall)?\.webp|title\.webp|github\.svg|launch\.css|manifest\.webmanifest|nsgo\.json)$/.test(path)) {
    event.respondWith(networkFirst(request, request));
  }
});

// Publish an offline entry only after a successful first frame and a complete set of supporting files.
async function saveRelease({ mount, files }) {
  if (!self.navigator.onLine) return;
  const cache = await caches.open(cacheName);
  const html = await fetch(index, { cache: "no-cache" });
  if (!html.ok) return;
  const text = await html.clone().text();
  if (!text.includes('"' + mount + '"')) return;
  const config = await fetch(new URL("nsgo.json", root), { cache: "no-cache" });
  if (!config.ok) return;
  const app = await config.json();
  const modules = [app.wasmGzip, app.wasm].filter(Boolean).map(file => new URL(file, root).href);
  await Promise.all(modules.map(url => writing.get(url)));
  const keys = await cache.keys();
  const downloaded = keys.find(key => modules.includes(key.url));
  if (!downloaded) return;

  const manifest = await fetch(new URL("manifest.webmanifest", root), { cache: "no-cache" });
  if (!manifest.ok) return;
  const icons = (await manifest.json()).icons.map(icon => icon.src);
  const urls = new Set([...files, mount, ...icons, "nsgo.json", app.worker, ...Object.values(app.resources || {})]
    .map(file => new URL(file, root).href));
  if ([...urls].some(url => !url.startsWith(root) || url.includes(".wasm"))) return;

  const saved = await cache.match(index, { ignoreVary: true });
  const existing = new Set(keys.map(key => key.url));
  if (saved && await saved.text() === text && [...urls].every(url => existing.has(url))) return;

  await cache.addAll([...urls].map(url => new Request(url, {
    cache: /\.[a-f0-9]{10}\./.test(url) ? "force-cache" : "no-cache"
  })));
  const entry = await cache.match(new URL(mount, root), { ignoreVary: true });
  if (!entry || !(await entry.text()).includes(app.wasm)) return;
  await cache.put(index, html);
  for (const key of keys) {
    if (key.url !== index && key.url !== downloaded.url && !urls.has(key.url)) await cache.delete(key);
  }
}

self.addEventListener("message", event => {
  if (event.data?.type !== "game-ready") return;
  event.waitUntil(saveRelease(event.data).catch(error => console.warn("未更新离线版本", error)));
});
