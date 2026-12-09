import { version } from '$app/env';
import { immutable } from '$app/manifest';
import { self } from '$app/service-worker';
import { isCachedAsset } from '#lib/sw.ts';

const CACHE = `hyper-${version}`;
const ASSETS = new Set(immutable.map((f) => new URL(f.path, self.registration.scope).pathname));

self.addEventListener('install', (event) => {
	event.waitUntil(caches.open(CACHE).then((cache) => cache.addAll([...ASSETS])));
});

self.addEventListener('activate', (event) => {
	event.waitUntil(
		caches.keys().then((keys) => Promise.all(keys.filter((k) => k !== CACHE).map((k) => caches.delete(k))))
	);
});

self.addEventListener('fetch', (event) => {
	if (event.request.method !== 'GET' || !isCachedAsset(new URL(event.request.url), self.location.origin, ASSETS)) return;
	event.respondWith(
		caches.open(CACHE).then(async (cache) => (await cache.match(event.request)) ?? fetch(event.request))
	);
});
