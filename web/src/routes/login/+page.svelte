<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { useQueryClient } from '@tanstack/svelte-query';
	import { ApiError, api } from '#lib/api/index.ts';
	import { ui } from '#lib/style.ts';
	import Alert from '#lib/ui/Alert.svelte';
	import Icon from '#lib/ui/Icon.svelte';

	const client = useQueryClient();
	let username = $state('');
	let password = $state('');
	let error = $state('');
	let busy = $state(false);

	// Only local paths, so a crafted link cannot send the user to another site.
	function next() {
		const n = page.url.searchParams.get('next') ?? '/';
		return n.startsWith('/') && !n.startsWith('//') && !n.startsWith('/\\') ? n : '/';
	}

	async function login(event: SubmitEvent) {
		event.preventDefault();
		busy = true;
		error = '';
		try {
			await api.send('POST', '/api/login', { username, password });
			await client.resetQueries();
			await goto(next());
		} catch (err) {
			error = err instanceof ApiError && err.status === 401 ? 'Wrong username or password.' : (err as Error).message;
		} finally {
			busy = false;
		}
	}
</script>

<main class="flex min-h-screen items-center justify-center p-4">
	<div class="w-full max-w-sm rounded-hero bg-surface p-8">
		<div class="mb-5 flex size-10 items-center justify-center rounded-[12px] bg-action text-on-accent"><Icon name="hourglass" size={22} stroke={2.2} /></div>
		<h1 class="mb-6 {ui.h1}">Sign in to Hyper</h1>
		<form onsubmit={login} class="flex flex-col gap-4">
			<label class="flex flex-col gap-1 text-sm">
				Username
				<input bind:value={username} name="username" autocomplete="username" required class={ui.field} />
			</label>
			<label class="flex flex-col gap-1 text-sm">
				Password
				<input bind:value={password} name="password" type="password" autocomplete="current-password" required class={ui.field} />
			</label>
			{#if error}
				<Alert>{error}</Alert>
			{/if}
			<button disabled={busy} class={ui.primary}>Sign in</button>
		</form>
		<div class="my-4 text-center text-xs text-muted">or</div>
		<a href="/api/auth/oidc/login" data-sveltekit-reload class="w-full {ui.quiet}">Sign in with single sign-on</a>
	</div>
</main>
