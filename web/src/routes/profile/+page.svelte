<script lang="ts">
	import { goto } from '$app/navigation';
	import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { api, meQuery } from '#lib/api/index.ts';
	import { headingFont, headingFonts, setHeadingFont } from '#lib/font.ts';
	import type { Me } from '#lib/api/types.ts';
	import { pictureJpeg } from '#lib/picture.ts';
	import { ui } from '#lib/style.ts';
	import Alert from '#lib/ui/Alert.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import Select from '#lib/ui/Select.svelte';

	const client = useQueryClient();
	const me = createQuery(() => meQuery);
	const setMe = (m: Me) => client.setQueryData(meQuery.queryKey, m);
	const zones = Intl.supportedValuesOf('timeZone');
	let font = $state(headingFont());

	let region = $state('');
	let language = $state('');
	let timeZone = $state('');
	$effect.pre(() => {
		if (me.data) ({ region, language, timeZone } = me.data);
	});

	const save = createMutation(() => ({
		mutationFn: (p: Partial<Pick<Me, 'region' | 'language' | 'timeZone'>>) => api.send<Me>('PATCH', '/api/me', p),
		onSuccess: setMe
	}));

	const zoneOptions = $derived((timeZone && !zones.includes(timeZone) ? [timeZone, ...zones] : zones).map((z) => ({ value: z, label: z })));

	function submit(event: SubmitEvent) {
		event.preventDefault();
		// An empty Time zone means the instance one; the API only accepts an IANA name.
		save.mutate(timeZone ? { region, language, timeZone } : { region, language });
	}

	let fileInput = $state<HTMLInputElement>();
	const upload = createMutation(() => ({
		mutationFn: async (file: File) => api.send<Me>('PUT', '/api/me/picture', { jpeg: await pictureJpeg(file) }),
		onSuccess: setMe
	}));
	const removePicture = createMutation(() => ({
		mutationFn: () => api.send<Me>('DELETE', '/api/me/picture'),
		onSuccess: setMe
	}));
	const pictureError = $derived(upload.error ?? removePicture.error);

	function pick(input: HTMLInputElement) {
		const file = input.files?.[0];
		input.value = '';
		removePicture.reset();
		if (file) upload.mutate(file);
	}

	let editing = $state<'' | 'username' | 'password'>('');
	let username = $state('');
	const rename = createMutation(() => ({
		mutationFn: () => api.send<Me>('PATCH', '/api/me', { username }),
		onSuccess: (m: Me) => {
			setMe(m);
			editing = '';
		}
	}));

	let current = $state('');
	let password = $state('');
	let repeated = $state('');
	const mismatch = $derived(repeated !== '' && repeated !== password);
	const setPassword = createMutation(() => ({
		mutationFn: () => api.send('PUT', '/api/me/password', { current, new: password }),
		onSuccess: () => {
			editing = '';
			return client.invalidateQueries({ queryKey: meQuery.queryKey });
		}
	}));

	function edit(what: 'username' | 'password') {
		rename.reset();
		setPassword.reset();
		username = me.data?.username ?? '';
		[current, password, repeated] = ['', '', ''];
		editing = what;
	}

	async function logout() {
		await api.send('POST', '/api/logout');
		client.clear();
		goto('/login');
	}
</script>

{#snippet secret(label: string, autocomplete: 'current-password' | 'new-password', get: () => string, set: (v: string) => void, first = false)}
	<label class="flex flex-col gap-1 text-sm">
		{label}
		<!-- svelte-ignore a11y_autofocus -->
		<input type="password" {autocomplete} bind:value={get, set} required minlength={autocomplete === 'new-password' ? 8 : undefined} autofocus={first} class={ui.field} />
	</label>
{/snippet}

<h1 class="mb-6 {ui.h1}">Profile</h1>

{#if me.data}
	<div class="grid items-start gap-6 lg:grid-cols-[300px_minmax(0,1fr)]">
		<section aria-label="Picture" class="flex flex-col gap-2 {ui.panel}">
			<div class="flex flex-col items-center py-3 text-center">
				<span class="flex size-40 items-center justify-center overflow-hidden rounded-icon bg-white/8 text-soft">
					{#if me.data.picture}<img src={me.data.picture} alt="" class="size-full" />{:else}<Icon name="user" size={72} stroke={1.2} />{/if}
				</span>
				<span class="mt-5 max-w-full font-display text-2xl font-semibold wrap-anywhere">{me.data.username}</span>
				<span class={ui.muted}>{me.data.role === 'admin' ? 'Admin' : 'User'}</span>
			</div>
			{#if pictureError}<Alert>{pictureError.message}</Alert>{/if}
			<input bind:this={fileInput} type="file" accept="image/*" hidden onchange={(e) => pick(e.currentTarget)} />
			<button type="button" disabled={upload.isPending} onclick={() => fileInput?.click()} class={ui.quiet}>
				<Icon name="image" size={20} />{me.data.picture ? 'Change picture' : 'Add picture'}
			</button>
			{#if me.data.picture}
				<button type="button" disabled={removePicture.isPending} onclick={() => (upload.reset(), removePicture.mutate())} class={ui.quiet}>
					<Icon name="trash" size={20} />Remove picture
				</button>
			{/if}
			<button type="button" onclick={logout} class={ui.quiet}><Icon name="logout" size={20} />Log out</button>
		</section>

		<div class="flex min-w-0 flex-col gap-6">
			<section class={ui.panel}>
				<h2 class="mb-4 {ui.h2}">Account</h2>
				<div class="border-t border-line py-3">
					{#if editing === 'username'}
						<form onsubmit={(e) => (e.preventDefault(), rename.mutate())} class="flex flex-col gap-3">
							<label class="flex max-w-sm flex-col gap-1 text-sm">
								Username
								<!-- svelte-ignore a11y_autofocus -->
								<input bind:value={username} autocomplete="username" required maxlength="64" autofocus class={ui.field} />
							</label>
							{#if rename.error}<Alert>{rename.error.message}</Alert>{/if}
							<div class="flex gap-2">
								<button disabled={rename.isPending} class={ui.primary}>Save</button>
								<button type="button" onclick={() => (editing = '')} class="h-11! {ui.quiet}">Cancel</button>
							</div>
						</form>
					{:else}
						<div class="flex items-center gap-4 text-sm">
							<span class="w-24 shrink-0 text-muted sm:w-40">Username</span>
							<span class="min-w-0 flex-1 wrap-anywhere">{me.data.username}</span>
							<button type="button" aria-label="Change username" onclick={() => edit('username')} class={ui.quiet}>Change</button>
						</div>
					{/if}
				</div>
				<div class="border-t border-line pt-3">
					{#if editing === 'password'}
						<form onsubmit={(e) => (e.preventDefault(), mismatch || setPassword.mutate())} class="flex flex-col gap-3">
							<!-- Tells password managers which account the new password belongs to. -->
							<input value={me.data.username} autocomplete="username" readonly hidden />
							<div class="grid grid-cols-[repeat(auto-fit,minmax(min(220px,100%),1fr))] gap-4">
								{#if me.data.needsPassword}{@render secret('Current password', 'current-password', () => current, (v) => (current = v), true)}{/if}
								{@render secret('New password', 'new-password', () => password, (v) => (password = v), !me.data.needsPassword)}
								{@render secret('Repeat new password', 'new-password', () => repeated, (v) => (repeated = v))}
							</div>
							<p class={ui.muted}>At least 8 characters. Your other devices are logged out.</p>
							{#if mismatch}<Alert>The new passwords differ.</Alert>{:else if setPassword.error}<Alert>{setPassword.error.message}</Alert>{/if}
							<div class="flex gap-2">
								<button disabled={setPassword.isPending} class={ui.primary}>Save</button>
								<button type="button" onclick={() => (editing = '')} class="h-11! {ui.quiet}">Cancel</button>
							</div>
						</form>
					{:else}
						<div class="flex items-center gap-4 text-sm">
							<span class="w-24 shrink-0 text-muted sm:w-40">Password</span>
							<span class="min-w-0 flex-1">
								{#if setPassword.isSuccess}<span role="status" class={ui.ok}>Saved.</span>{:else}{me.data.hasPassword ? 'Set' : 'Not set'}{/if}
							</span>
							<button type="button" aria-label={me.data.hasPassword ? 'Change password' : 'Set password'} onclick={() => edit('password')} class={ui.quiet}>
								{me.data.hasPassword ? 'Change' : 'Set'}
							</button>
						</div>
					{/if}
				</div>
			</section>

			<form onsubmit={submit} class="flex flex-col gap-5 {ui.panel}">
				<h2 class={ui.h2}>Preferences</h2>
				<div class="grid items-end gap-5 sm:grid-cols-2">
					<label class="flex flex-col gap-1 text-sm">
						Region
						<span class="text-muted">Two-letter country code; movie Releases in this country are shown.</span>
						<input bind:value={region} required pattern={'[A-Z]{2}'} maxlength="2" class="{ui.field} uppercase" oninput={() => (region = region.toUpperCase())} />
					</label>
					<label class="flex flex-col gap-1 text-sm">
						Language
						<span class="text-muted">Language code like en or pt-BR for names and summaries.</span>
						<input bind:value={language} required pattern={'[a-z]{2}(-[A-Z]{2})?'} class={ui.field} />
					</label>
					<!-- Firefox opens its quick find on "/", which every time zone name contains. -->
					<!-- svelte-ignore a11y_no_static_element_interactions -->
					<div class="flex flex-col gap-1 text-sm" onkeydown={(e) => e.key === '/' && e.preventDefault()}>
						Time zone
						<span class="text-muted">Decides what "today" is and the Local day of episodes.</span>
						<Select value={timeZone} onchange={(v) => (timeZone = v)} label="Time zone" placeholder="Instance default" options={zoneOptions} class="{ui.select} w-full!" />
					</div>
					<div class="flex flex-col gap-1 text-sm">
						Heading font
						<span class="text-muted">Used for titles and numbers; kept in this browser.</span>
						<Select value={font} onchange={(v) => setHeadingFont((font = v))} label="Heading font" options={headingFonts} class="{ui.select} w-full!" />
					</div>
				</div>
				{#if save.error}
					<Alert>{save.error.message}</Alert>
				{:else if save.isSuccess}
					<p role="status" class={ui.ok}>Saved.</p>
				{/if}
				<button disabled={save.isPending} class="self-start {ui.primary}">Save</button>
			</form>
		</div>
	</div>
{/if}
