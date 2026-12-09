<script lang="ts">
	import { page } from '$app/state';
	import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { api, meQuery } from '#lib/api/index.ts';
	import type { Page, Setting, User } from '#lib/api/types.ts';
	import { saveSettings } from '#lib/admin.ts';

	const client = useQueryClient();
	const me = createQuery(() => meQuery);
	const settings = createQuery(() => ({ queryKey: ['settings'], queryFn: () => api.get<Setting[]>('/api/settings') }));
	// shortcut: shows the first 200 users only, add paging when an instance outgrows that.
	const users = createQuery(() => ({ queryKey: ['users'], queryFn: () => api.get<Page<User>>('/api/users?limit=200') }));

	const groups: { title: string; note?: string; fields: [key: string, label: string][] }[] = [
		{
			title: 'OIDC',
			note: 'Saving OIDC changes runs a test login with the new settings first; they apply only if it succeeds.',
			fields: [
				['oidc_issuer', 'Issuer URL'],
				['oidc_client_id', 'Client ID'],
				['oidc_client_secret', 'Client secret'],
				['oidc_allowed_group', 'Allowed group']
			]
		},
		{
			title: 'Providers',
			fields: [
				['tmdb_api_key', 'TMDB API key'],
				['igdb_client_id', 'IGDB client ID'],
				['igdb_client_secret', 'IGDB client secret']
			]
		},
		{
			title: 'Defaults',
			fields: [
				['default_region', 'Default Region'],
				['default_language', 'Default Language']
			]
		},
		{
			title: 'Sync and storage',
			fields: [
				['sync_daily_interval', 'Daily tier interval'],
				['sync_weekly_interval', 'Weekly tier interval'],
				['sync_monthly_interval', 'Monthly tier interval'],
				['removed_grace_days', 'Removed grace period (days)'],
				['image_cache_cap_mb', 'Image cache cap (MB)']
			]
		}
	];

	let form: Record<string, string> = $state({});
	let clear: string[] = $state([]);
	$effect.pre(() => {
		if (settings.data) form = Object.fromEntries(settings.data.map((s) => [s.key, s.secret ? '' : (s.value ?? '')]));
	});
	const byKey = $derived(new Map((settings.data ?? []).map((s) => [s.key, s])));

	const save = createMutation(() => ({
		mutationFn: () => saveSettings(api, settings.data ?? [], form, clear),
		onSuccess: (r: Awaited<ReturnType<typeof saveSettings>>) => {
			clear = [];
			if (r.settings) client.setQueryData(['settings'], r.settings);
			if (r.testLogin) location.href = r.testLogin;
		}
	}));

	function submit(event: SubmitEvent) {
		event.preventDefault();
		save.mutate();
	}

	const updateUser = createMutation(() => ({
		mutationFn: ({ id, ...change }: { id: number; role?: User['role']; disabled?: boolean }) => api.send<User>('PATCH', `/api/users/${id}`, change),
		onSettled: () => client.invalidateQueries({ queryKey: ['users'] })
	}));
	const deleteUser = createMutation(() => ({
		mutationFn: (id: number) => api.send('DELETE', `/api/users/${id}`),
		onSettled: () => client.invalidateQueries({ queryKey: ['users'] })
	}));

	function remove(u: User) {
		if (confirm(`Delete ${u.username}? Their Library, Collections and Feed are deleted too. This cannot be undone.`)) deleteUser.mutate(u.id);
	}

	const input = 'rounded border border-zinc-700 bg-zinc-900 px-3 py-2 read-only:text-zinc-500';
	const button = 'rounded px-3 py-1.5 text-sm hover:bg-zinc-800 disabled:opacity-50';
</script>

<h1 class="mb-6 text-2xl font-semibold">Admin</h1>

{#if me.data && me.data.role !== 'admin'}
	<p role="alert" class="text-red-400">This page is for admins only.</p>
{:else}
	<section class="mb-10">
		<h2 class="mb-4 text-xl font-semibold">Settings</h2>
		{#if page.url.searchParams.get('oidc') === 'saved'}
			<p role="status" class="mb-4 text-sm text-emerald-400">Test login succeeded; the OIDC settings are saved.</p>
		{/if}
		{#if settings.error}
			<p role="alert" class="text-red-400">{settings.error.message}</p>
		{:else if settings.data}
			<form onsubmit={submit} class="flex max-w-xl flex-col gap-6">
				{#each groups as group (group.title)}
					<fieldset class="flex flex-col gap-4">
						<legend class="mb-2 font-medium">{group.title}</legend>
						{#if group.note}<p class="text-sm text-zinc-400">{group.note}</p>{/if}
						{#each group.fields as [key, label] (key)}
							{@const s = byKey.get(key)}
							{#if s}
								<label class="flex flex-col gap-1 text-sm">
									{label}
									{#if s.locked}
										<span class="text-amber-400">Set by environment ({s.env})</span>
									{:else if s.secret}
										<span class="text-zinc-400">{s.set ? 'A value is saved and cannot be shown; type to replace it.' : 'Not set.'}</span>
									{/if}
									{#if s.secret}
										<input type="password" autocomplete="off" bind:value={form[key]} readonly={s.locked} placeholder={s.set ? '••••••••' : ''} class={input} />
										{#if s.set && !s.locked}
											<span class="flex items-center gap-2 text-zinc-400"
												><input type="checkbox" bind:group={clear} value={key} aria-label="Clear the saved {label}" /> Clear the saved value</span
											>
										{/if}
									{:else}
										<input bind:value={form[key]} readonly={s.locked} class={input} />
									{/if}
								</label>
							{/if}
						{/each}
					</fieldset>
				{/each}
				{#if save.error}
					<p role="alert" class="text-sm text-red-400">{save.error.message}</p>
				{:else if save.isSuccess && !save.data?.testLogin}
					<p role="status" class="text-sm text-emerald-400">Saved.</p>
				{/if}
				<button disabled={save.isPending} class="self-start rounded bg-sky-600 px-4 py-2 font-medium text-white hover:bg-sky-500 disabled:opacity-50">Save</button>
			</form>
		{/if}
	</section>

	<section>
		<h2 class="mb-4 text-xl font-semibold">Users</h2>
		{#if updateUser.error ?? deleteUser.error}
			<p role="alert" class="mb-4 text-sm text-red-400">{(updateUser.error ?? deleteUser.error)?.message}</p>
		{/if}
		{#if users.error}
			<p role="alert" class="text-red-400">{users.error.message}</p>
		{:else if users.data}
			<table class="w-full max-w-3xl text-left text-sm">
				<thead class="text-zinc-400">
					<tr><th class="py-2">User</th><th>Role</th><th>Status</th><th><span class="sr-only">Actions</span></th></tr>
				</thead>
				<tbody>
					{#each users.data.items as u (u.id)}
						<tr class="border-t border-zinc-800">
							<td class="py-2">{u.username}</td>
							<td>
								<select
									aria-label="Role of {u.username}"
									value={u.role}
									disabled={updateUser.isPending}
									onchange={(e) => {
										const el = e.currentTarget;
										updateUser.mutate({ id: u.id, role: el.value as User['role'] }, { onError: () => (el.value = u.role) });
									}}
									class="rounded border border-zinc-700 bg-zinc-900 px-2 py-1"
								>
									<option value="user">User</option>
									<option value="admin">Admin</option>
								</select>
							</td>
							<td class={u.disabled ? 'text-amber-400' : 'text-zinc-300'}>{u.disabled ? 'Disabled' : 'Active'}</td>
							<td class="text-right">
								<button disabled={updateUser.isPending} onclick={() => updateUser.mutate({ id: u.id, disabled: !u.disabled })} class="{button} text-zinc-300">
									{u.disabled ? 'Enable' : 'Disable'}
								</button>
								<button disabled={deleteUser.isPending} onclick={() => remove(u)} class="{button} text-red-400">Delete</button>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
			{#if users.data.total > users.data.items.length}
				<p class="mt-2 text-sm text-zinc-400">Showing {users.data.items.length} of {users.data.total} users.</p>
			{/if}
		{/if}
	</section>
{/if}
