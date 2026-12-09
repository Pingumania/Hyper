import { type QueryClient, queryOptions } from '@tanstack/svelte-query';
import type { Client } from './api/client.ts';
import type { DatePrecision, ItemSummary, MediaType } from './api/types.ts';

export const discoverLists = ['upcoming', 'popular', 'trending'] as const;
export type DiscoverList = (typeof discoverLists)[number];

export const discoverQuery = (api: Client, list: DiscoverList, type: MediaType) =>
	queryOptions({
		queryKey: ['discover', list, type],
		queryFn: () => api.get<ItemSummary[]>(`/api/discover?list=${list}&type=${type}`)
	});

/** Tracks an Item by id, marking it tracked in every cached Discover list until the server answers; a failure restores the lists. */
export const trackOptions = (api: Client, client: QueryClient) => ({
	mutationFn: (id: number) => api.send('PUT', `/api/library/${id}`),
	onMutate: async (id: number) => {
		await client.cancelQueries({ queryKey: ['discover'] });
		const before = client.getQueriesData<ItemSummary[]>({ queryKey: ['discover'] });
		client.setQueriesData<ItemSummary[]>({ queryKey: ['discover'] }, (items) =>
			items?.map((i) => (i.id === id ? { ...i, tracked: true } : i))
		);
		return before;
	},
	onError: (_err: Error, _id: number, before?: [readonly unknown[], ItemSummary[] | undefined][]) => {
		for (const [key, items] of before ?? []) client.setQueryData(key, items);
	},
	onSettled: () =>
		Promise.all([client.invalidateQueries({ queryKey: ['discover'] }), client.invalidateQueries({ queryKey: ['library'] })])
});

/** Splits the YYYY-MM-DD string rather than parsing it, so no time zone shifts the day. */
export function releaseLabel(date: string, precision: DatePrecision): string {
	if (!date || precision === 'tba') return 'TBA';
	const [y, m] = date.split('-');
	if (precision === 'year') return y;
	if (precision === 'quarter') return `Q${Math.ceil(Number(m) / 3)} ${y}`;
	if (precision === 'month') return `${y}-${m}`;
	return date;
}
