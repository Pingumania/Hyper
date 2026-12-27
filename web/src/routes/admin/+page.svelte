<script lang="ts">
	import { page } from '$app/state';
	import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { api, meQuery } from '#lib/api/index.ts';
	import { getAll } from '#lib/api/client.ts';
	import type { Setting, User } from '#lib/api/types.ts';
	import { saveSettings } from '#lib/admin.ts';
	import { ui } from '#lib/style.ts';
	import Maintenance from '#lib/Maintenance.svelte';
	import Alert from '#lib/ui/Alert.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';
	import Select from '#lib/ui/Select.svelte';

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

<div class="mx-auto 2xl:w-3/4">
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
					<div class="grid items-start gap-6 lg:grid-cols-2">
						{#each [0, 1] as col (col)}
						<div class="flex flex-col gap-6">
						{#each groups.filter((_, i) => i % 2 === col) as group (group.title)}
							<fieldset class="flex flex-col gap-4 {ui.panel}">
								<legend class="float-left mb-1 w-full font-display text-lg font-semibold">{group.title}</legend>
								{#if group.note}<p class={ui.muted}>{group.note}</p>{/if}
								<div class="grid gap-4 sm:grid-cols-2">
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
								</div>
							</fieldset>
						{/each}
						{#if col === 0}<Maintenance capMB={byKey.get('image_cache_cap_mb')?.value ?? ''} />{/if}
						</div>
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

		<section class={ui.panel}>
			<h2 class="mb-4 {ui.h2}">Users</h2>
			{#if updateUser.error ?? deleteUser.error}
				<Alert class="mb-4">{(updateUser.error ?? deleteUser.error)?.message}</Alert>
			{/if}
			{#if users.error}
				<Alert>{users.error.message}</Alert>
			{:else if users.data}
				<table class="w-full border-collapse text-left text-sm max-sm:block">
					<thead class="border-b border-line text-muted max-sm:sr-only">
						<tr><th class="px-1 pb-2 font-medium">User</th><th class="pb-2 font-medium">Role</th><th class="pb-2 font-medium">Status</th><th class="pb-2"><span class="sr-only">Actions</span></th></tr>
					</thead>
					<tbody class="max-sm:block">
						{#each users.data.items as u (u.id)}
							<tr class="border-t border-line first:border-t-0 max-sm:flex max-sm:flex-wrap max-sm:items-center max-sm:gap-x-3 max-sm:py-2">
								<td class="px-1 py-2.5 font-medium wrap-anywhere max-sm:w-full">{u.username}</td>
								<td class="max-sm:pl-1">
									<Select
										label="Role of {u.username}"
										value={u.role}
										disabled={updateUser.isPending}
										onchange={(role) => updateUser.mutate({ id: u.id, role })}
										options={[
											{ value: 'user', label: 'User' },
											{ value: 'admin', label: 'Admin' }
										]}
										class="h-9 w-24 rounded-control bg-raised px-3"
									/>
								</td>
								<td class={u.disabled ? 'text-muted' : 'text-soft'}>{u.disabled ? 'Disabled' : 'Active'}</td>
								<td class="py-2.5 pl-2 max-sm:ml-auto"><span class="flex flex-wrap justify-end gap-2">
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
</div>
