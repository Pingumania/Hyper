<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { useQueryClient } from '@tanstack/svelte-query';
	import { ApiError, api } from '#lib/api/index.ts';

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
	<div class="w-full max-w-sm rounded-lg border border-zinc-800 bg-zinc-900 p-6">
		<h1 class="mb-6 text-2xl font-semibold">Sign in to Hyper</h1>
		<form onsubmit={login} class="flex flex-col gap-4">
			<label class="flex flex-col gap-1 text-sm">
				Username
				<input bind:value={username} name="username" autocomplete="username" required class="rounded border border-zinc-700 bg-zinc-950 px-3 py-2" />
			</label>
			<label class="flex flex-col gap-1 text-sm">
				Password
				<input bind:value={password} name="password" type="password" autocomplete="current-password" required class="rounded border border-zinc-700 bg-zinc-950 px-3 py-2" />
			</label>
			{#if error}
				<p role="alert" class="text-sm text-red-400">{error}</p>
			{/if}
			<button disabled={busy} class="rounded bg-sky-600 px-3 py-2 font-medium text-white hover:bg-sky-500 disabled:opacity-50">Sign in</button>
		</form>
		<div class="my-4 text-center text-xs text-zinc-500">or</div>
		<a href="/api/auth/oidc/login" data-sveltekit-reload class="block rounded border border-zinc-700 px-3 py-2 text-center hover:bg-zinc-800">Sign in with single sign-on</a>
	</div>
</main>
