import { describe, expect, it } from 'vitest';
import type { ItemDetail, Release } from './api/types.ts';
import { dateStatus, episodeCode, episodeName, headerStatus, isWebUrl, regionAgeRatings, regionReleases, releaseName, seasons } from './item.ts';

const item: ItemDetail = {
	id: 1,
	mediaType: 'movie',
	name: 'Dune: Part Three',
	cover: '',
	coverBlurhash: '',
	primaryReleaseDate: '2026-12-18',
	primaryReleasePrecision: 'day',
	tracked: false,
	releases: [],
	source: 'tmdb',
	collections: []
};

const episode = (season: number, ep: number, date = '2026-06-10'): Release => ({
	season,
	episode: ep,
	date,
	localDay: date,
	precision: 'day',
	history: []
});

describe('headerStatus', () => {
	it('counts down to the Primary release date', () => {
		expect(headerStatus(item, '2026-12-08')).toBe('in 10 days');
		expect(headerStatus(item, '2027-01-01')).toBe('Released');
	});

	it('counts a series down to its next episode by Local day', () => {
		const series: ItemDetail = { ...item, mediaType: 'series', seriesStatus: 'returning', nextEpisode: { ...episode(2, 3, '2026-06-04'), localDay: '2026-06-05' } };
		expect(headerStatus(series, '2026-06-01')).toBe('S02E03 in 4 days');
	});

	it('shows a series status when no next episode is known', () => {
		const series: ItemDetail = { ...item, mediaType: 'series', primaryReleaseDate: '2008-01-20' };
		expect(headerStatus({ ...series, seriesStatus: 'ended' }, '2026-06-01')).toBe('Ended');
		expect(headerStatus({ ...series, seriesStatus: 'returning' }, '2026-06-01')).toBe('Returning');
		expect(headerStatus(series, '2026-06-01')).toBe('');
	});
});

describe('seasons', () => {
	it('groups episodes by season, specials last', () => {
		const got = seasons([episode(0, 1), episode(1, 1), episode(1, 2), episode(2, 1)]);
		expect(got.map((s) => [s.name, s.episodes.length])).toEqual([
			['Season 1', 2],
			['Season 2', 1],
			['Specials', 1]
		]);
	});
});

describe('releaseName', () => {
	it('names a Release by its key', () => {
		expect(releaseName({ country: 'US', releaseType: 'theatrical', date: '', precision: 'tba', history: [] })).toBe('US · Theatrical');
		expect(releaseName({ platform: 'PlayStation 5', region: 'north_america', date: '', precision: 'tba', history: [] })).toBe(
			'PlayStation 5 · North America'
		);
		expect(releaseName({ platform: 'PC', region: 'worldwide', date: '', precision: 'tba', history: [] })).toBe('PC');
		expect(episodeCode(episode(1, 2))).toBe('S01E02');
	});

	it('names an episode by its code and the provider name when there is one', () => {
		expect(episodeName({ ...episode(5, 16), name: 'Felina' })).toBe('S05E16 · Felina');
		expect(episodeName(episode(1, 2))).toBe('S01E02');
	});
});

describe('isWebUrl', () => {
	it('accepts only http and https links', () => {
		expect(isWebUrl('https://www.imdb.com/title/tt0133093')).toBe(true);
		expect(isWebUrl('http://example.com')).toBe(true);
		expect(isWebUrl('javascript:alert(1)')).toBe(false);
		expect(isWebUrl('//evil.example')).toBe(false);
	});
});

describe('dateStatus', () => {
	const rel = (date: string, precision: Release['precision'], history: Release['history'] = []): Release => ({ date, precision, history });
	const change = (oldDate: string, newDate: string) => ({ oldDate, oldPrecision: 'day' as const, newDate, newPrecision: 'day' as const, changedAt: 1 });

	it('calls an exact day confirmed and a rough one estimated', () => {
		expect(dateStatus(rel('2026-12-18', 'day'))).toBe('confirmed');
		expect(dateStatus(rel('2027-02-01', 'month'))).toBe('estimated');
	});

	it('calls a TBA Release not announced', () => {
		expect(dateStatus(rel('', 'tba'))).toBe('unannounced');
	});

	it('calls a Release delayed when its last Date change moved it later', () => {
		expect(dateStatus(rel('2026-12-24', 'day', [change('2026-12-18', '2026-12-24')]))).toBe('delayed');
		expect(dateStatus(rel('2026-12-11', 'day', [change('2026-12-18', '2026-12-11')]))).toBe('confirmed');
		expect(dateStatus(rel('2026-12-24', 'day', [change('2026-12-18', '2026-12-24'), change('2026-12-24', '2026-12-20')]))).toBe('confirmed');
	});
});

describe('regionReleases', () => {
	const r = (country: string): Release => ({ country, releaseType: 'theatrical', date: '2026-03-05', precision: 'day', history: [] });

	it('keeps only the Region', () => {
		expect(regionReleases([r('US'), r('DE'), r('FR')], 'DE')).toEqual([r('DE')]);
	});

	it('keeps all when the Region has none', () => {
		expect(regionReleases([r('US'), r('FR')], 'DE')).toEqual([r('US'), r('FR')]);
	});
});

describe('regionAgeRatings', () => {
	const a = (system: string) => ({ system, rating: '12' });

	it('keeps only the Region', () => {
		expect(regionAgeRatings([a('US'), a('DE')], 'DE')).toEqual([a('DE')]);
	});

	it('keeps all when the Region has none', () => {
		expect(regionAgeRatings([a('US'), a('FR')], 'DE')).toEqual([a('US'), a('FR')]);
	});
});
