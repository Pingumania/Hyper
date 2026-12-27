import { createQuery, keepPreviousData } from '@tanstack/svelte-query';
import { api } from './api/index.ts';
import type { ItemSummary, MediaType } from './api/types.ts';
import { searchPath, type Scope } from './search.ts';

/** Search results that follow typing: local ones at once, those of the providers when typing pauses. Call it while a component initialises. */
export function liveSearch(input: () => { q: string; scope: Scope; type: MediaType | '' }) {
	const { q, scope, type } = $derived(input());
	let settled = $state('');
	$effect(() => {
		const next = q;
		const t = setTimeout(() => (settled = next), 300);
		return () => clearTimeout(t);
	});

	const local = createQuery(() => ({
		queryKey: ['search', q.trim(), scope, type, 'local'],
		queryFn: () => api.get<ItemSummary[]>(searchPath(q, scope, type, true)),
		enabled: q.trim() !== '',
		placeholderData: keepPreviousData
	}));
	const everywhere = createQuery(() => ({
		queryKey: ['search', settled.trim(), scope, type],
		queryFn: () => api.get<ItemSummary[]>(searchPath(settled, scope, type, false)),
		enabled: scope.scope === 'everywhere' && settled.trim() !== ''
	}));

	return {
		get results() {
			return scope.scope === 'everywhere' && settled === q && everywhere.data ? everywhere.data : local.data;
		},
		/** The providers still have to answer. */
		get searching() {
			return scope.scope === 'everywhere' && (settled !== q || everywhere.isFetching);
		},
		get error() {
			return everywhere.error ?? local.error;
		}
	};
}
