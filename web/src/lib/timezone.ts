import { ApiError, type Client } from './api/client.ts';
import type { Me } from './api/types.ts';

export function browserTimeZone(): string | undefined {
	return Intl.DateTimeFormat().resolvedOptions().timeZone || undefined;
}

/** Saves the browser's Time zone for a user who has none yet, and returns the resulting Me. */
export async function adoptBrowserTimeZone(api: Client, me: Me, zone: string | undefined): Promise<Me> {
	if (me.timeZone || !zone) return me;
	try {
		return await api.send<Me>('PATCH', '/api/me', { timeZone: zone });
	} catch (err) {
		// A zone the server does not know leaves the instance Time zone in place; the user can pick one on the Profile page.
		if (err instanceof ApiError && err.status === 400) return me;
		throw err;
	}
}
