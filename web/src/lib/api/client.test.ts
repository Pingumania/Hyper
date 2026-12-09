import { describe, expect, it, vi } from 'vitest';
import { ApiError, createClient, getAll } from './client.ts';

describe('getAll', () => {
	it('loads every page of a paged list', async () => {
		const fetch = vi.fn(async (input: RequestInfo | URL) => {
			const offset = Number(new URL(String(input), 'http://x').searchParams.get('offset'));
			return Response.json({ items: offset === 0 ? [1, 2] : [3], total: 3 });
		});
		const api = createClient({ fetch, onUnauthorized: () => {} });

		await expect(getAll<number>(api, '/api/users', 2)).resolves.toEqual({ items: [1, 2, 3], total: 3 });
		expect(fetch.mock.calls.map(([p]) => String(p))).toEqual(['/api/users?offset=0&limit=2', '/api/users?offset=2&limit=2']);
	});
});

function fakeFetch(res: Response) {
	return vi.fn(async (_input: RequestInfo | URL, _init?: RequestInit) => res);
}

function rejection(p: Promise<unknown>): Promise<ApiError> {
	return p.then(
		() => Promise.reject(new Error('expected a rejection')),
		(e: ApiError) => e
	);
}

describe('api client', () => {
	it('returns the parsed JSON body', async () => {
		const fetch = fakeFetch(Response.json({ username: 'ada' }));
		const api = createClient({ fetch, onUnauthorized: () => {} });

		await expect(api.get('/api/me')).resolves.toEqual({ username: 'ada' });
	});

	it('sends bodies as JSON and returns undefined for 204', async () => {
		const fetch = fakeFetch(new Response(null, { status: 204 }));
		const api = createClient({ fetch, onUnauthorized: () => {} });

		await expect(api.send('PATCH', '/api/me', { region: 'DE' })).resolves.toBeUndefined();

		const init = fetch.mock.calls[0][1]!;
		expect(init.method).toBe('PATCH');
		expect(new Headers(init.headers).get('Content-Type')).toBe('application/json');
		expect(init.body).toBe('{"region":"DE"}');
	});

	it('sends an empty JSON object when a write has no body, as the server requires a JSON Content-Type', async () => {
		const fetch = fakeFetch(new Response(null, { status: 204 }));
		const api = createClient({ fetch, onUnauthorized: () => {} });

		await api.send('DELETE', '/api/library/3');

		expect(fetch.mock.calls[0][1]!.body).toBe('{}');
	});

	it('throws ApiError with the status and the server message', async () => {
		const fetch = fakeFetch(new Response('region must be a two-letter country code like US\n', { status: 400 }));
		const api = createClient({ fetch, onUnauthorized: () => {} });

		const err = await rejection(api.send('PATCH', '/api/me', { region: 'x' }));

		expect(err).toBeInstanceOf(ApiError);
		expect(err.status).toBe(400);
		expect(err.message).toBe('region must be a two-letter country code like US');
	});

	it('falls back to the status text when the error body is empty', async () => {
		const fetch = fakeFetch(new Response('', { status: 502, statusText: 'Bad Gateway' }));
		const api = createClient({ fetch, onUnauthorized: () => {} });

		await expect(api.get('/api/search?q=x')).rejects.toThrow('Bad Gateway');
	});

	it('reports 401 to onUnauthorized and still rejects', async () => {
		const onUnauthorized = vi.fn();
		const api = createClient({ fetch: fakeFetch(new Response('unauthorized\n', { status: 401 })), onUnauthorized });

		const err = await rejection(api.get('/api/me'));

		expect(onUnauthorized).toHaveBeenCalledOnce();
		expect(err).toBeInstanceOf(ApiError);
		expect(err.status).toBe(401);
	});

	it('leaves other errors alone', async () => {
		const onUnauthorized = vi.fn();
		const api = createClient({ fetch: fakeFetch(new Response('admin only', { status: 403 })), onUnauthorized });

		await expect(api.get('/api/users')).rejects.toThrow('admin only');
		expect(onUnauthorized).not.toHaveBeenCalled();
	});
});
