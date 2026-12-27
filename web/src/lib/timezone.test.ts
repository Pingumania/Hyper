import { describe, expect, it, vi } from 'vitest';
import { createClient } from './api/client.ts';
import type { Me } from './api/types.ts';
import { adoptBrowserTimeZone } from './timezone.ts';

const me: Me = { username: 'ada', role: 'user', region: 'US', language: 'en', timeZone: '', hasFeed: false, hasPassword: true, needsPassword: true, picture: '' };

function server() {
	const fetch = vi.fn(async (_input: RequestInfo | URL, init?: RequestInit) =>
		Response.json({ ...me, ...JSON.parse(String(init?.body)) })
	);
	return { fetch, api: createClient({ fetch, onUnauthorized: () => {} }) };
}

describe('adoptBrowserTimeZone', () => {
	it('saves the browser Time zone when the user has none yet', async () => {
		const { fetch, api } = server();

		const got = await adoptBrowserTimeZone(api, me, 'Europe/Berlin');

		expect(got.timeZone).toBe('Europe/Berlin');
		expect(fetch).toHaveBeenCalledOnce();
		expect(fetch.mock.calls[0][0]).toBe('/api/me');
		expect(fetch.mock.calls[0][1]?.method).toBe('PATCH');
		expect(fetch.mock.calls[0][1]?.body).toBe('{"timeZone":"Europe/Berlin"}');
	});

	it('keeps a Time zone the user already has', async () => {
		const { fetch, api } = server();
		const set = { ...me, timeZone: 'Asia/Tokyo' };

		await expect(adoptBrowserTimeZone(api, set, 'Europe/Berlin')).resolves.toBe(set);
		expect(fetch).not.toHaveBeenCalled();
	});

	it('does nothing when the browser reports no Time zone', async () => {
		const { fetch, api } = server();

		await expect(adoptBrowserTimeZone(api, me, undefined)).resolves.toBe(me);
		expect(fetch).not.toHaveBeenCalled();
	});

	it('keeps the instance Time zone when the server rejects the browser one', async () => {
		const fetch = vi.fn(async () => new Response('timeZone must be an IANA time zone like Europe/Berlin', { status: 400 }));
		const api = createClient({ fetch, onUnauthorized: () => {} });

		await expect(adoptBrowserTimeZone(api, me, 'Etc/Unknown')).resolves.toBe(me);
	});
});
