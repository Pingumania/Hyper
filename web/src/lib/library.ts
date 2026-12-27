import { queryOptions, type InfiniteData, type QueryClient, type QueryKey } from '@tanstack/svelte-query';
import { getAll, type Client } from './api/client.ts';
import type { Collection, ItemSummary, MediaType, Page } from './api/types.ts';

/** '' is the whole list, newest tracked first. */
export type List = '' | 'upcoming' | 'released';

export const libraryKey = (list: List, type: MediaType | '' = '') => ['library', list, type] as const;
export const collectionKey = (id: number, list: List = '') => ['collection', id, list] as const;
export const collectionsKey = ['collections'] as const;

export const collectionsQuery = (api: Client) => queryOptions({ queryKey: collectionsKey, queryFn: () => getAll<Collection>(api, '/api/collections') });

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

/** Applies `edit` to Item `id` in any cached shape: one Item (or one of its related Items), an array, a Page or infinite Pages. Returns `data` itself when nothing changes. */
export function editItem(data: unknown, id: number, edit: Edit): unknown {
	if (Array.isArray(data)) return data.every(isItem) ? editList(data, id, edit) : data;
	if (isItem(data)) {
		if (data.id === id) return edit(data) ?? data;
		const related = 'related' in data && Array.isArray(data.related) ? editList(data.related, id, edit) : undefined;
		return related && 'related' in data && related !== data.related ? { ...data, related } : data;
	}
	if (typeof data !== 'object' || data === null) return data;
	if ('pages' in data && Array.isArray(data.pages)) {
		const d = data as InfiniteData<unknown>;
		const pages = d.pages.map((p) => editItem(p, id, edit));
		return pages.every((p, i) => p === d.pages[i]) ? d : { ...d, pages };
	}
	if ('items' in data && Array.isArray(data.items) && data.items.every(isItem)) return editPage(data as Page<ItemSummary>, id, edit);
	return data;
}

/** Server views of the Library that the cache edits leave alone. */
const isView = (key: QueryKey) => key[0] === 'calendar' || key[0] === 'changes';
const isList = (key: QueryKey) => key[0] === 'library' || key[0] === 'collection';

/** Library mutations with optimistic cache edits: each edits the cache at once, restores it if the server refuses, then refetches. */
export function libraryActions(client: QueryClient, api: Client) {
	/** `keepLists` marks Library and Collection pages stale without refetching them, so a shown list keeps its cards until the next visit. */
	async function optimistic(id: number, edit: (key: QueryKey) => Edit | undefined, request: () => Promise<unknown>, keepLists = false) {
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
			client.invalidateQueries({ predicate: (q) => isList(q.queryKey), refetchType: keepLists ? 'none' : 'active' });
			client.invalidateQueries({ predicate: (q) => isView(q.queryKey) });
			for (const [key] of changed) if (!isList(key)) client.invalidateQueries({ queryKey: key, exact: true });
		}
	}

	const tracking = () => (i: ItemSummary) => ({ ...i, tracked: true });

	return {
		track: (id: number) => optimistic(id, tracking, () => api.send('PUT', `/api/library/${id}`), true),
		/** Removes the Item from the Library and every Collection. Shown lists keep it, marked untracked, until the next visit. */
		untrack: (id: number) => optimistic(id, () => (i) => ({ ...i, tracked: false }), () => api.send('DELETE', `/api/library/${id}`), true),
		/** Tracks the Item too. */
		addToCollection: (cid: number, id: number) => optimistic(id, tracking, () => api.send('PUT', `/api/collections/${cid}/items/${id}`)),
		removeFromCollection: (cid: number, id: number) =>
			optimistic(id, (key) => (key[0] === 'collection' && key[1] === cid ? () => null : undefined), () => api.send('DELETE', `/api/collections/${cid}/items/${id}`))
	};
}
