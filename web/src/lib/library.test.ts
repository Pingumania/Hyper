import { QueryClient, QueryObserver, type InfiniteData } from '@tanstack/svelte-query';
import { describe, expect, it, vi } from 'vitest';
import { createClient } from './api/client.ts';
import type { ItemSummary, Page } from './api/types.ts';
import { libraryActions, libraryKey } from './library.ts';

function item(id: number, name: string, tracked = true): ItemSummary {
	return { id, mediaType: 'movie', name, cover: '', coverBlurhash: '', primaryReleaseDate: '', primaryReleasePrecision: 'tba', tracked };
}

function pages(...items: ItemSummary[]): InfiniteData<Page<ItemSummary>, number> {
	return { pages: [{ items, total: items.length }], pageParams: [0] };
}

function names(data: InfiniteData<Page<ItemSummary>, number> | undefined) {
	return data?.pages.flatMap((p) => p.items.map((i) => i.name));
}

function tracked(data: InfiniteData<Page<ItemSummary>, number> | undefined) {
	return data?.pages.flatMap((p) => p.items.map((i) => i.tracked));
}

/** A server whose every response waits for `respond` to be called. */
function server(status = 204) {
	let respond = () => {};
	const fetch = vi.fn(
		(_input: RequestInfo | URL, _init?: RequestInit) =>
			new Promise<Response>((resolve) => (respond = () => resolve(new Response(status === 204 ? null : 'boom', { status }))))
	);
	const client = new QueryClient();
	const actions = libraryActions(client, createClient({ fetch, onUnauthorized: () => {} }));
	return { fetch, client, actions, respond: () => respond() };
}

describe('untrack', () => {
	it('keeps the Item on cached Library and Collection pages, marked untracked, before the server answers', async () => {
		const { fetch, client, actions, respond } = server();
		client.setQueryData(libraryKey('upcoming'), pages(item(1, 'Dune'), item(2, 'Alien')));
		client.setQueryData(['collection', 7, ''], pages(item(1, 'Dune')));

		const done = actions.untrack(1);
		await vi.waitFor(() => expect(fetch).toHaveBeenCalled());

		expect(fetch.mock.calls[0][0]).toBe('/api/library/1');
		expect(fetch.mock.calls[0][1]?.method).toBe('DELETE');
		expect(tracked(client.getQueryData(libraryKey('upcoming')))).toEqual([false, true]);
		expect(tracked(client.getQueryData(['collection', 7, '']))).toEqual([false]);
		respond();
		await done;
	});

	it('marks a shown Library page stale without refetching it, so the card stays until the next visit', async () => {
		const { fetch, client, actions, respond } = server();
		const queryFn = vi.fn(async () => pages(item(1, 'Dune')));
		const unsubscribe = new QueryObserver(client, { queryKey: libraryKey('upcoming'), queryFn }).subscribe(() => {});
		await vi.waitFor(() => expect(queryFn).toHaveBeenCalledTimes(1));

		const done = actions.untrack(1);
		await vi.waitFor(() => expect(fetch).toHaveBeenCalled());
		respond();
		await done;

		expect(queryFn).toHaveBeenCalledTimes(1);
		expect(client.getQueryState(libraryKey('upcoming'))?.isInvalidated).toBe(true);
		unsubscribe();
	});

	it('marks a related Item untracked on the detail page of another', async () => {
		const { client, actions, respond } = server();
		client.setQueryData(['item', 2], { ...item(2, 'Alien'), related: [{ ...item(1, 'Dune'), relation: 'similar' }, { ...item(3, 'Arrival'), relation: 'similar' }] });

		const done = actions.untrack(1);
		const tracked = () => client.getQueryData<{ tracked: boolean; related: ItemSummary[] }>(['item', 2]);
		await vi.waitFor(() => expect(tracked()?.related.map((i) => i.tracked)).toEqual([false, true]));
		expect(tracked()?.tracked).toBe(true);
		respond();
		await done;
	});

	it('marks the Item untracked in other cached lists, such as search results', async () => {
		const { client, actions, respond } = server();
		client.setQueryData(['search', 'dune'], [item(1, 'Dune'), item(3, 'Dune Part Two')]);

		const done = actions.untrack(1);
		await vi.waitFor(() => expect(client.getQueryData<ItemSummary[]>(['search', 'dune'])?.[0].tracked).toBe(false));

		expect(client.getQueryData<ItemSummary[]>(['search', 'dune'])?.[1].tracked).toBe(true);
		respond();
		await done;
	});

	it('restores the cached pages when the server refuses', async () => {
		const { client, actions, respond } = server(500);
		client.setQueryData(libraryKey('upcoming'), pages(item(1, 'Dune'), item(2, 'Alien')));

		const done = actions.untrack(1);
		await vi.waitFor(() => expect(tracked(client.getQueryData(libraryKey('upcoming')))).toEqual([false, true]));
		respond();

		await expect(done).rejects.toThrow('boom');
		expect(tracked(client.getQueryData(libraryKey('upcoming')))).toEqual([true, true]);
	});
});

describe('track', () => {
	it('marks the Item tracked in cached lists before the server answers', async () => {
		const { fetch, client, actions, respond } = server();
		client.setQueryData(['search', 'dune'], [item(1, 'Dune', false)]);

		const done = actions.track(1);
		await vi.waitFor(() => expect(fetch).toHaveBeenCalled());

		expect(fetch.mock.calls[0][0]).toBe('/api/library/1');
		expect(fetch.mock.calls[0][1]?.method).toBe('PUT');
		expect(client.getQueryData<ItemSummary[]>(['search', 'dune'])?.[0].tracked).toBe(true);
		respond();
		await done;
	});
});

describe('addToCollection', () => {
	it('tracks the Item at once, since adding to a Collection tracks it', async () => {
		const { fetch, client, actions, respond } = server();
		client.setQueryData(['item', 1], item(1, 'Dune', false));

		const done = actions.addToCollection(7, 1);
		await vi.waitFor(() => expect(fetch).toHaveBeenCalled());

		expect(fetch.mock.calls[0][0]).toBe('/api/collections/7/items/1');
		expect(fetch.mock.calls[0][1]?.method).toBe('PUT');
		expect(client.getQueryData<ItemSummary>(['item', 1])?.tracked).toBe(true);
		respond();
		await done;
	});
});

describe('removeFromCollection', () => {
	it('drops the Item from that Collection only and keeps it tracked', async () => {
		const { fetch, client, actions, respond } = server();
		client.setQueryData(['collection', 7, ''], pages(item(1, 'Dune'), item(2, 'Alien')));
		client.setQueryData(['collection', 8, ''], pages(item(1, 'Dune')));
		client.setQueryData(libraryKey(''), pages(item(1, 'Dune')));

		const done = actions.removeFromCollection(7, 1);
		await vi.waitFor(() => expect(fetch).toHaveBeenCalled());

		expect(fetch.mock.calls[0][0]).toBe('/api/collections/7/items/1');
		expect(fetch.mock.calls[0][1]?.method).toBe('DELETE');
		expect(names(client.getQueryData(['collection', 7, '']))).toEqual(['Alien']);
		expect(names(client.getQueryData(['collection', 8, '']))).toEqual(['Dune']);
		expect(names(client.getQueryData(libraryKey('')))).toEqual(['Dune']);
		respond();
		await done;
	});
});
