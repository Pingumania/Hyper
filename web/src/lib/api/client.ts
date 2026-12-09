export class ApiError extends Error {
	constructor(
		readonly status: number,
		message: string
	) {
		super(message);
	}
}

export interface ClientOptions {
	fetch: typeof fetch;
	/** Called on every 401, before the request rejects. */
	onUnauthorized: () => void;
}

export type Method = 'POST' | 'PUT' | 'PATCH' | 'DELETE';

export function createClient({ fetch, onUnauthorized }: ClientOptions) {
	async function request<T>(path: string, init: RequestInit): Promise<T> {
		const res = await fetch(path, init);
		if (res.status === 401) onUnauthorized();
		if (!res.ok) throw new ApiError(res.status, (await res.text()).trim() || res.statusText);
		return (res.status === 204 ? undefined : await res.json()) as T;
	}
	return {
		get: <T>(path: string) => request<T>(path, {}),
		// The API rejects writes without a JSON Content-Type, so bodyless writes send {}.
		send: <T = void>(method: Method, path: string, body: unknown = {}) =>
			request<T>(path, { method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) })
	};
}

export type Client = ReturnType<typeof createClient>;
