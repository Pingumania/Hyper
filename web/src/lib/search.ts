import type { MediaType } from './api/types.ts';

export type Scope = { scope: 'everywhere' | 'library' } | { scope: 'collection'; collection: number };

/** The search scope of the page at `pathname`: a Collection page searches that Collection, Library pages the Library. */
export function scopeFor(pathname: string): Scope {
	const collection = pathname.match(/^\/collections\/(\d+)/);
	if (collection) return { scope: 'collection', collection: Number(collection[1]) };
	if (/^\/library(\/|$)/.test(pathname)) return { scope: 'library' };
	return { scope: 'everywhere' };
}

/** GET /api/search URL; `local` skips the provider step of an everywhere search. */
export function searchPath(q: string, s: Scope, type: MediaType | '', local: boolean): string {
	const p = new URLSearchParams({ q: q.trim(), scope: s.scope });
	if (s.scope === 'collection') p.set('collection', String(s.collection));
	if (type) p.set('type', type);
	if (local) p.set('local', '1');
	return '/api/search?' + p;
}
