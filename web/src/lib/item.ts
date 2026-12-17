import { queryOptions } from '@tanstack/svelte-query';
import type { Client } from './api/client.ts';
import type { ItemDetail, Release } from './api/types.ts';
import { releaseStatus } from './dates.ts';

/** Client route of an Item's detail page. */
export const itemHref = (id: number) => `/items/${id}`;

/** GET /api/items/{id}; shared by the detail page and hover prefetch. */
export const itemQuery = (api: Client, id: number) =>
	queryOptions({ queryKey: ['item', id], queryFn: () => api.get<ItemDetail>(`/api/items/${id}`) });

const pad = (n = 0) => String(n).padStart(2, '0');

export const episodeCode = (r: Release) => `S${pad(r.season)}E${pad(r.episode)}`;

export const episodeName = (r: Release) => [episodeCode(r), r.name].filter(Boolean).join(' · ');

const capitalize = (s: string) => s.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase());

/** A movie Release as "US · Theatrical", a game Release as "PC · Europe"; worldwide is left out. */
export function releaseName(r: Release): string {
	const where = r.region === 'worldwide' ? '' : r.region;
	return [r.country ?? r.platform, r.releaseType ?? where].filter(Boolean).map((s) => capitalize(s!)).join(' · ');
}

/** The header's countdown, "Released", or a series' next episode or status. */
export function headerStatus(item: ItemDetail, today: string): string {
	if (item.mediaType === 'series') {
		const next = item.nextEpisode;
		if (next?.localDay) return `${episodeCode(next)} ${releaseStatus(next.localDay, next.precision, today)}`.trim();
		return item.seriesStatus ? capitalize(item.seriesStatus) : '';
	}
	return releaseStatus(item.primaryReleaseDate, item.primaryReleasePrecision, today);
}

/** Provider links are shown only when they are web URLs, so a javascript: link never becomes clickable. */
export const isWebUrl = (url: string) => /^https?:\/\//i.test(url);

/** Movie Releases in the user's Region; every Release when the Region has none. */
export function regionReleases(releases: Release[], region = ''): Release[] {
	const mine = releases.filter((r) => r.country === region);
	return mine.length ? mine : releases;
}

type AgeRating = { system: string; rating: string };

/** Movie and series age ratings of the user's Region; every rating when the Region has none. */
export function regionAgeRatings(ratings: AgeRating[], region = ''): AgeRating[] {
	const mine = ratings.filter((a) => a.system === region);
	return mine.length ? mine : ratings;
}

/** Episodes grouped by season in airing order, specials (season 0) last. */

export function seasons(releases: Release[]): { name: string; episodes: Release[] }[] {
	const by = new Map<number, Release[]>();
	for (const r of releases) by.set(r.season ?? 0, [...(by.get(r.season ?? 0) ?? []), r]);
	return [...by.keys()]
		.sort((a, b) => (a || Infinity) - (b || Infinity))
		.map((n) => ({ name: n ? `Season ${n}` : 'Specials', episodes: by.get(n)! }));
}

export type DateStatus = 'confirmed' | 'delayed' | 'estimated' | 'unannounced';

/** A Release is delayed while its last Date change moved it later; dates compare as YYYY-MM-DD strings. */
export function dateStatus(r: Release): DateStatus {
	if (!r.date || r.precision === 'tba') return 'unannounced';
	const last = r.history.at(-1);
	if (last?.oldDate && last.newDate > last.oldDate) return 'delayed';
	return r.precision === 'day' ? 'confirmed' : 'estimated';
}
