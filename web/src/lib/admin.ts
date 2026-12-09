import type { Client } from './api/client.ts';
import type { OIDCTest, Setting } from './api/types.ts';

type Changes = Record<string, string | null>;

/**
 * Saves the edited settings form. Locked settings are skipped; an empty secret field keeps the stored secret unless its key
 * is in `clear`, an empty plain field resets to the default. OIDC changes are not saved here: they start a test login whose URL
 * comes back as `testLogin`, and the server saves them once that login succeeds.
 */
export async function saveSettings(
	api: Client,
	current: Setting[],
	form: Record<string, string>,
	clear: string[] = []
): Promise<{ settings?: Setting[]; testLogin?: string }> {
	const plain: Changes = {};
	const oidc: Changes = {};
	for (const s of current) {
		const v = form[s.key] ?? '';
		if (s.locked || (s.secret ? v === '' && !clear.includes(s.key) : v === (s.value ?? ''))) continue;
		(s.key.startsWith('oidc_') ? oidc : plain)[s.key] = v === '' ? null : v;
	}
	const out: { settings?: Setting[]; testLogin?: string } = {};
	if (Object.keys(plain).length) out.settings = await api.send<Setting[]>('PATCH', '/api/settings', plain);
	if (Object.keys(oidc).length) out.testLogin = (await api.send<OIDCTest>('POST', '/api/settings/oidc', oidc)).url;
	return out;
}
