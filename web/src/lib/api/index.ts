import { goto } from '$app/navigation';
import { QueryClient, queryOptions } from '@tanstack/svelte-query';
import { browserTimeZone, adoptBrowserTimeZone } from '../timezone.ts';
import { ApiError, createClient } from './client.ts';
import type { Me } from './types.ts';

export { ApiError };

export const api = createClient({
	fetch: (input, init) => fetch(input, init),
	onUnauthorized: () => {
		if (location.pathname !== '/login') goto(`/login?next=${encodeURIComponent(location.pathname + location.search)}`);
	}
});

export const queryClient = new QueryClient({
	defaultOptions: {
		queries: {
			retry: (failures, err) => !(err instanceof ApiError && err.status < 500) && failures < 2
		}
	}
});

/** The logged-in user; loading it also saves the browser's Time zone for a user who has none yet. */
export const meQuery = queryOptions({
	queryKey: ['me'],
	queryFn: async () => adoptBrowserTimeZone(api, await api.get<Me>('/api/me'), browserTimeZone())
});
