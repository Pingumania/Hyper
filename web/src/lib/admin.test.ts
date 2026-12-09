import { describe, expect, it, vi } from 'vitest';
import { createClient } from './api/client.ts';
import type { Setting } from './api/types.ts';
import { saveSettings } from './admin.ts';

const settings: Setting[] = [
	{ key: 'default_region', value: 'US', secret: false, set: true, locked: false, source: 'default', env: 'HYPER_DEFAULT_REGION' },
	{ key: 'default_language', value: 'en', secret: false, set: true, locked: false, source: 'default', env: 'HYPER_DEFAULT_LANGUAGE' },
	{ key: 'removed_grace_days', value: '30', secret: false, set: true, locked: true, source: 'env', env: 'HYPER_REMOVED_GRACE_DAYS' },
	{ key: 'tmdb_api_key', secret: true, set: true, locked: false, source: 'database', env: 'HYPER_TMDB_API_KEY' },
	{ key: 'oidc_issuer', value: '', secret: false, set: false, locked: false, source: 'default', env: 'HYPER_OIDC_ISSUER' },
	{ key: 'oidc_client_secret', secret: true, set: false, locked: false, source: 'default', env: 'HYPER_OIDC_CLIENT_SECRET' }
];

function server() {
	const fetch = vi.fn(async (input: RequestInfo | URL, _init?: RequestInit) =>
		String(input) === '/api/settings/oidc' ? Response.json({ url: 'https://id.example.com/auth' }) : Response.json(settings)
	);
	const sent = () => fetch.mock.calls.map(([path, init]) => [String(path), init?.method, JSON.parse(String(init?.body))]);
	return { fetch, sent, api: createClient({ fetch, onUnauthorized: () => {} }) };
}

const form = (changes: Record<string, string>) => ({
	default_region: 'US',
	default_language: 'en',
	removed_grace_days: '30',
	tmdb_api_key: '',
	oidc_issuer: '',
	oidc_client_secret: '',
	...changes
});

describe('saveSettings', () => {
	it('sends only changed fields, never locked ones, and keeps a secret whose field is left empty', async () => {
		const { api, sent } = server();

		const got = await saveSettings(api, settings, form({ default_region: 'DE', removed_grace_days: '7' }));

		expect(sent()).toEqual([['/api/settings', 'PATCH', { default_region: 'DE' }]]);
		expect(got).toEqual({ settings });
	});

	it('clears a stored secret that is marked for clearing', async () => {
		const { api, sent } = server();

		await saveSettings(api, settings, form({}), ['tmdb_api_key']);

		expect(sent()).toEqual([['/api/settings', 'PATCH', { tmdb_api_key: null }]]);
	});

	it('writes a typed secret and resets an emptied field to its default', async () => {
		const { api, sent } = server();

		await saveSettings(api, settings, form({ tmdb_api_key: 'k3y', default_language: '' }));

		expect(sent()).toEqual([['/api/settings', 'PATCH', { default_language: null, tmdb_api_key: 'k3y' }]]);
	});

	it('sends OIDC changes to the test login instead of saving them', async () => {
		const { api, sent } = server();

		const got = await saveSettings(api, settings, form({ default_region: 'DE', oidc_issuer: 'https://id.example.com', oidc_client_secret: 's' }));

		expect(sent()).toEqual([
			['/api/settings', 'PATCH', { default_region: 'DE' }],
			['/api/settings/oidc', 'POST', { oidc_issuer: 'https://id.example.com', oidc_client_secret: 's' }]
		]);
		expect(got).toEqual({ settings, testLogin: 'https://id.example.com/auth' });
	});

	it('sends nothing when nothing changed', async () => {
		const { api, fetch } = server();

		await expect(saveSettings(api, settings, form({}))).resolves.toEqual({});
		expect(fetch).not.toHaveBeenCalled();
	});
});
