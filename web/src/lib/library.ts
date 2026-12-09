import { queryOptions, type InfiniteData, type QueryClient, type QueryKey } from '@tanstack/svelte-query';
import type { Client } from './api/client.ts';
import type { Collection, DatePrecision, ItemSummary, Page } from './api/types.ts';

/** '' is the whole list, newest tracked first. */
export type List = '' | 'upcoming' | 'released';

export const libraryKey = (list: List) => ['library', list] as const;
export const collectionKey = (id: number, list: List = '') => ['collection', id, list] as const;
export const collectionsKey = ['collections'] as const;

// shortcut: loads the first 200 Collections only, add paging when users keep more.
export const collectionsQuery = (api: Client) => queryOptions({ queryKey: collectionsKey, queryFn: () => api.get<Page<Collection>>('/api/collections?limit=200') });

/** A Primary release date as precisely as it is known; works on the YYYY-MM-DD string, so no time-zone shift. */
export function dateLabel(date: string, precision: DatePrecision): string {
	if (!date || precision === 'tba') return 'TBA';
	const [y, m] = date.split('-');
	if (precision === 'year') return y;
	if (precision === 'quarter') return `Q${Math.ceil(Number(m) / 3)} ${y}`;
	if (precision === 'month') return `${y}-${m}`;
	return date;
}

/** Returns the edited Item, or null to drop it from lists. */
type Edit = (item: ItemSummary) => ItemSummary | null;

function isItem(v: unknown): v is ItemSummary {
	return typeof v === 'object' && v !== null && 'id' in v && 'mediaType' in v && 'tracked' in v;
}

function editList(items: ItemSummary[], id: number, edit: Edit): ItemSummary[] {
	return items.some((i) => i.id === id) ? items.flatMap((i) => (i.id === id ? (edit(i) ?? []) : [i])) : items;
}

function editPage(p: Page<ItemSummary>, id: number, edit: Edit): Page<ItemSummary> {
	const items = editList(p.items, id, edit);
	return items === p.items ? p : { items, total: p.total - (p.items.length - items.length) };
}

/** Applies `edit` to Item `id` in any cached shape: one Item, an array, a Page or infinite Pages. Returns `data` itself when nothing changes. */
export function editItem(data: unknown, id: number, edit: Edit): unknown {
	if (Array.isArray(data)) return data.every(isItem) ? editList(data, id, edit) : data;
	if (isItem(data)) return data.id === id ? (edit(data) ?? data) : data;
	if (typeof data !== 'object' || data === null) return data;
	if ('pages' in data && Array.isArray(data.pages)) {
		const d = data as InfiniteData<unknown>;
		const pages = d.pages.map((p) => editItem(p, id, edit));
		return pages.every((p, i) => p === d.pages[i]) ? d : { ...d, pages };
	}
	if ('items' in data && Array.isArray(data.items) && data.items.every(isItem)) return editPage(data as Page<ItemSummary>, id, edit);
	return data;
}

const isList = (key: QueryKey) => key[0] === 'library' || key[0] === 'collection';

/** Library mutations with optimistic cache edits: each edits the cache at once, restores it if the server refuses, then refetches. */
export function libraryActions(client: QueryClient, api: Client) {
	async function optimistic(id: number, edit: (key: QueryKey) => Edit | undefined, request: () => Promise<unknown>) {
		const changed: [QueryKey, unknown, unknown][] = [];
		for (const [key, data] of client.getQueriesData({})) {
			const e = edit(key);
			const next = e ? editItem(data, id, e) : data;
			if (next !== data) changed.push([key, data, next]);
		}
		await Promise.all(changed.map(([key]) => client.cancelQueries({ queryKey: key, exact: true })));
		for (const [key, , next] of changed) client.setQueryData(key, next);
		try {
			await request();
		} catch (err) {
			for (const [key, data] of changed) client.setQueryData(key, data);
			throw err;
		} finally {
			client.invalidateQueries({ predicate: (q) => isList(q.queryKey) });
			for (const [key] of changed) if (!isList(key)) client.invalidateQueries({ queryKey: key, exact: true });
		}
	}

	const setTracked = (tracked: boolean) => (i: ItemSummary) => ({ ...i, tracked });
	const tracking = (key: QueryKey) => (isList(key) ? undefined : setTracked(true));

	return {
		track: (id: number) => optimistic(id, tracking, () => api.send('PUT', `/api/library/${id}`)),
		/** Removes the Item from the Library and every Collection. */
		untrack: (id: number) => optimistic(id, (key) => (isList(key) ? () => null : setTracked(false)), () => api.send('DELETE', `/api/library/${id}`)),
		/** Tracks the Item too. */
		addToCollection: (cid: number, id: number) => optimistic(id, tracking, () => api.send('PUT', `/api/collections/${cid}/items/${id}`)),
		removeFromCollection: (cid: number, id: number) =>
			optimistic(id, (key) => (key[0] === 'collection' && key[1] === cid ? () => null : undefined), () => api.send('DELETE', `/api/collections/${cid}/items/${id}`))
	};
}
