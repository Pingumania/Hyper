<script lang="ts">
	import { page } from '$app/state';
	import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { api, meQuery } from '#lib/api/index.ts';
	import { getAll } from '#lib/api/client.ts';
	import type { Setting, User } from '#lib/api/types.ts';
	import { saveSettings } from '#lib/admin.ts';
	import { ui } from '#lib/style.ts';
	import Alert from '#lib/ui/Alert.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';

	const client = useQueryClient();
	const me = createQuery(() => meQuery);
	const settings = createQuery(() => ({ queryKey: ['settings'], queryFn: () => api.get<Setting[]>('/api/settings') }));
	const users = createQuery(() => ({ queryKey: ['users'], queryFn: () => getAll<User>(api, '/api/users') }));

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

</script>

<h1 class="mb-6 {ui.h1}">Admin</h1>

{#if me.data && me.data.role !== 'admin'}
	<Alert>This page is for admins only.</Alert>
{:else}
	<section class="mb-10">
		<h2 class="mb-4 {ui.h2}">Settings</h2>
		{#if page.url.searchParams.get('oidc') === 'saved'}
			<p role="status" class="mb-4 {ui.ok}">Test login succeeded; the OIDC settings are saved.</p>
		{/if}
		{#if settings.error}
			<Alert>{settings.error.message}</Alert>
		{:else if settings.data}
			<form onsubmit={submit} class="flex flex-col gap-6">
				<div class="grid grid-cols-[repeat(auto-fit,minmax(min(280px,100%),1fr))] items-start gap-6">
					{#each groups as group (group.title)}
						<fieldset class="flex flex-col gap-4 {ui.panel}">
							<legend class="mb-1 font-display text-lg font-semibold">{group.title}</legend>
							{#if group.note}<p class={ui.muted}>{group.note}</p>{/if}
							{#each group.fields as [key, label] (key)}
								{@const s = byKey.get(key)}
								{#if s}
									<label class="flex flex-col gap-1 text-sm">
										{label}
										{#if s.locked}
											<span class="text-muted">Set by environment ({s.env})</span>
										{:else if s.secret}
											<span class="text-muted">{s.set ? 'A value is saved and cannot be shown; type to replace it.' : 'Not set.'}</span>
										{/if}
										{#if s.secret}
											<input type="password" autocomplete="off" bind:value={form[key]} readonly={s.locked} placeholder={s.set ? '••••••••' : ''} class={ui.field} />
											{#if s.set && !s.locked}
												<span class="flex items-center gap-2 text-muted"
													><input type="checkbox" bind:group={clear} value={key} aria-label="Clear the saved {label}" /> Clear the saved value</span
												>
											{/if}
										{:else}
											<input bind:value={form[key]} readonly={s.locked} class={ui.field} />
										{/if}
									</label>
								{/if}
							{/each}
						</fieldset>
					{/each}
				</div>
				{#if save.error}
					<Alert>{save.error.message}</Alert>
				{:else if save.isSuccess && !save.data?.testLogin}
					<p role="status" class={ui.ok}>Saved.</p>
				{/if}
				<button disabled={save.isPending} class="self-start {ui.primary}">Save</button>
			</form>
		{/if}
	</section>

	<section>
		<h2 class="mb-4 {ui.h2}">Users</h2>
		{#if updateUser.error ?? deleteUser.error}
			<Alert class="mb-4">{(updateUser.error ?? deleteUser.error)?.message}</Alert>
		{/if}
		{#if users.error}
			<Alert>{users.error.message}</Alert>
		{:else if users.data}
			<table class="w-full max-sm:block border-separate border-spacing-y-1.5 text-left text-sm">
				<thead class="text-muted max-sm:sr-only">
					<tr><th class="px-4 py-1 font-medium">User</th><th>Role</th><th>Status</th><th><span class="sr-only">Actions</span></th></tr>
				</thead>
				<tbody class="max-sm:block">
					{#each users.data.items as u (u.id)}
						<tr class="bg-surface max-sm:mb-1.5 max-sm:flex max-sm:flex-wrap max-sm:items-center max-sm:gap-x-3 max-sm:rounded-row">
							<td class="rounded-l-row px-4 py-2 font-medium wrap-anywhere max-sm:w-full">{u.username}</td>
							<td class="max-sm:pl-4">
								<select
									aria-label="Role of {u.username}"
									value={u.role}
									disabled={updateUser.isPending}
									onchange={(e) => {
										const el = e.currentTarget;
										updateUser.mutate({ id: u.id, role: el.value as User['role'] }, { onError: () => (el.value = u.role) });
									}}
									class="h-9 rounded-full bg-raised px-3"
								>
									<option value="user">User</option>
									<option value="admin">Admin</option>
								</select>
							</td>
							<td class={u.disabled ? 'text-muted' : 'text-soft'}>{u.disabled ? 'Disabled' : 'Active'}</td>
							<td class="rounded-r-row px-2 py-2 max-sm:ml-auto"><span class="flex flex-wrap justify-end gap-2">
								<button disabled={updateUser.isPending} onclick={() => updateUser.mutate({ id: u.id, disabled: !u.disabled })} class={ui.quiet}>
									{u.disabled ? 'Enable' : 'Disable'}
								</button>
								<IconButton name="trash" label="Delete {u.username}" size={40} disabled={deleteUser.isPending} onclick={() => remove(u)} />
							</span></td>
						</tr>
					{/each}
				</tbody>
			</table>
			{#if users.data.total > users.data.items.length}
				<p class="mt-2 {ui.muted}">Showing {users.data.items.length} of {users.data.total} users.</p>
			{/if}
		{/if}
	</section>
{/if}
