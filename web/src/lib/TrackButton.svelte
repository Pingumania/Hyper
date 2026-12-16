<script lang="ts">
	import { useQueryClient } from '@tanstack/svelte-query';
	import { api } from '#lib/api/index.ts';
	import type { ItemSummary } from '#lib/api/types.ts';
	import { libraryActions } from '#lib/library.ts';
	import IconButton from '#lib/ui/IconButton.svelte';

	/** The one control to track and untrack an Item. `onfail` gets the error message, or '' when a new attempt starts. */
	let { item, size = 32, onfail }: { item: Pick<ItemSummary, 'id' | 'name' | 'tracked'>; size?: number; onfail: (message: string) => void } = $props();

	const actions = libraryActions(useQueryClient(), api);
	let hovered = $state(false);
	let pending = false;

	async function toggle() {
		if (pending) return;
		pending = true;
		// Show the new state first; untrack appears again once the pointer comes back.
		hovered = false;
		// The button is gone by the time untracking in a list fails.
		const { id, name, tracked } = item;
		const fail = onfail;
		fail('');
		try {
			await (tracked ? actions.untrack(id) : actions.track(id));
		} catch (err) {
			fail(`Could not ${tracked ? 'untrack' : 'track'} ${name}: ${err instanceof Error ? err.message : err}`);
		} finally {
			pending = false;
		}
	}
</script>

<IconButton
	name={!item.tracked ? 'plus' : hovered ? 'close' : 'check'}
	label="{item.tracked ? 'Untrack' : 'Track'} {item.name}"
	tone="border border-black bg-button hover:bg-button-tint {!item.tracked ? 'text-action' : hovered ? 'text-error' : 'text-tracked'}"
	{size}
	onclick={toggle}
	onpointerenter={(e: PointerEvent) => (hovered = e.pointerType === 'mouse')}
	onpointerleave={() => (hovered = false)}
/>
