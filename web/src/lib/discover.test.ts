import { describe, expect, it, vi } from 'vitest';
import { MutationObserver, QueryClient } from '@tanstack/svelte-query';
import { createClient } from './api/client.ts';
import type { ItemSummary } from './api/types.ts';
import { discoverQuery, releaseLabel, trackOptions } from './discover.ts';

const item = (id: number): ItemSummary => ({
	id,
	mediaType: 'movie',
	name: `Film ${id}`,
	cover: '',
	coverBlurhash: '',
	primaryReleaseDate: '2026-09-01',
	primaryReleasePrecision: 'day',
	tracked: false
});

function setup(res: () => Promise<Response>) {
	const fetch = vi.fn(async (_input: RequestInfo | URL, _init?: RequestInit) => res());
	const api = createClient({ fetch, onUnauthorized: () => {} });
	const client = new QueryClient();
	const popular = discoverQuery(api, 'popular', 'movie').queryKey;
	const trending = discoverQuery(api, 'trending', 'movie').queryKey;
	client.setQueryData(popular, [item(1), item(2)]);
	client.setQueryData(trending, [item(2)]);
	const track = new MutationObserver(client, trackOptions(api, client));
	const tracked = (key: typeof popular) => client.getQueryData<ItemSummary[]>(key)!.map((i) => i.tracked);
	return { fetch, track, tracked, popular, trending };
}

describe('discoverQuery', () => {
	it('loads one Discover list of one Media type', async () => {
		const fetch = vi.fn(async (_input: RequestInfo | URL) => Response.json([item(1)]));
		const api = createClient({ fetch, onUnauthorized: () => {} });

		await expect(new QueryClient().fetchQuery(discoverQuery(api, 'upcoming', 'game'))).resolves.toEqual([item(1)]);
		expect(fetch.mock.calls[0][0]).toBe('/api/discover?list=upcoming&type=game');
	});
});

describe('trackOptions', () => {
	it('marks the Item tracked in every Discover list before the server answers', async () => {
		let answer!: (r: Response) => void;
		const s = setup(() => new Promise((r) => (answer = r)));

		const done = s.track.mutate(2);
		await vi.waitFor(() => expect(s.fetch).toHaveBeenCalled());

		expect(s.tracked(s.popular)).toEqual([false, true]);
		expect(s.tracked(s.trending)).toEqual([true]);
		expect(s.fetch.mock.calls[0][0]).toBe('/api/library/2');
		expect(s.fetch.mock.calls[0][1]?.method).toBe('PUT');
		answer(new Response(null, { status: 204 }));
		await done;
	});

	it('rolls back when tracking fails', async () => {
		const s = setup(async () => new Response('provider unavailable', { status: 502 }));

		await expect(s.track.mutate(2)).rejects.toThrow('provider unavailable');

		expect(s.tracked(s.popular)).toEqual([false, false]);
		expect(s.tracked(s.trending)).toEqual([false]);
	});
});

describe('releaseLabel', () => {
	it('shows only the part of the date its Date precision knows', () => {
		expect(releaseLabel('2026-09-14', 'day')).toBe('2026-09-14');
		expect(releaseLabel('2026-09-01', 'month')).toBe('2026-09');
		expect(releaseLabel('2026-07-01', 'quarter')).toBe('Q3 2026');
		expect(releaseLabel('2026-01-01', 'year')).toBe('2026');
		expect(releaseLabel('', 'tba')).toBe('TBA');
	});
});
