import { queryOptions } from '@tanstack/svelte-query';
import type { Client } from './api/client.ts';
import type { ItemSummary, MediaType } from './api/types.ts';

export const discoverLists = ['upcoming', 'popular', 'trending'] as const;
export type DiscoverList = (typeof discoverLists)[number];

export const discoverQuery = (api: Client, list: DiscoverList, type: MediaType) =>
	queryOptions({
		queryKey: ['discover', list, type],
		queryFn: () => api.get<ItemSummary[]>(`/api/discover?list=${list}&type=${type}`)
	});
