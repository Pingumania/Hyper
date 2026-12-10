import { describe, expect, it } from 'vitest';
import type { CalendarEntry, ChangeGroup, ItemSummary } from './api/types.ts';
import { calendarGroups, discoverUpcoming, headline, nextUp } from './home.ts';

const e = (itemId: number, date: string, more: Partial<CalendarEntry> = {}): CalendarEntry => ({
	itemId,
	mediaType: 'movie',
	name: `Item ${itemId}`,
	country: '',
	releaseType: '',
	date,
	precision: 'day',
	cover: '',
	coverBlurhash: '',
	...more
});

describe('nextUp', () => {
	it('shows the next day-dated Release of the first Items, one card each, with the days left', () => {
		const got = nextUp(
			[
				e(1, '2026-12-12', { mediaType: 'game', platform: 'PC' }),
				e(1, '2026-12-12', { mediaType: 'game', platform: 'PlayStation 5' }),
				e(2, '2026-12-14', { country: 'US', releaseType: 'theatrical' }),
				e(1, '2026-12-20', { mediaType: 'game', platform: 'Switch' }),
				e(3, '2026-12-15', { mediaType: 'series', season: 2, episode: 1 }),
				e(4, '2027-01-01', { precision: 'month' }),
				e(5, '2026-12-30')
			],
			'2026-12-10'
		);
		expect(got.map((n) => [n.entry.itemId, n.days, n.where])).toEqual([
			[1, 2, 'PC · PlayStation 5'],
			[2, 4, 'Theatrical'],
			[3, 5, 'S02E01']
		]);
	});
});

describe('calendarGroups', () => {
	it('groups the Agenda by month in its order and ends with Later, one row per Item and date', () => {
		const got = calendarGroups({
			entries: [
				e(1, '2026-12-19', { mediaType: 'game', platform: 'PC' }),
				e(1, '2026-12-19', { mediaType: 'game', platform: 'PS5' }),
				e(3, '2027-01-01', { precision: 'month' }),
				e(2, '2027-01-08', { releaseType: 'digital' })
			],
			later: [e(4, '2027-01-01', { precision: 'quarter' }), e(5, '2027-01-01', { precision: 'year' }), e(6, '', { precision: 'tba' })]
		});
		expect(got.map((g) => [g.label, g.rows.map((r) => [r.entry.itemId, r.day, r.weekday, r.where])])).toEqual([
			['December 2026', [[1, '19', 'Sat', 'PC · PS5']]],
			[
				'January 2027',
				[
					[3, 'Jan', '', ''],
					[2, '8', 'Fri', 'Digital']
				]
			],
			[
				'Later',
				[
					[4, 'Q1', '', ''],
					[5, '2027', '', ''],
					[6, 'TBA', '', '']
				]
			]
		]);
	});
});

describe('headline', () => {
	it('counts Releases in the next 7 days and Items with a Date change in the last 7 days', () => {
		const group = (itemId: number, day: string) => ({ itemId, day }) as ChangeGroup;
		const got = headline(
			[e(1, '2026-12-10'), e(1, '2026-12-10', { releaseType: 'digital' }), e(2, '2026-12-17'), e(3, '2026-12-18'), e(4, '2026-12-01', { precision: 'month' })],
			[group(1, '2026-12-10'), group(2, '2026-12-04'), group(1, '2026-12-03')],
			'2026-12-10'
		);
		expect(got).toEqual({ soon: 2, changed: 2 });
	});
});

describe('discoverUpcoming', () => {
	const s = (id: number, primaryReleaseDate: string, more: Partial<ItemSummary> = {}): ItemSummary => ({
		id,
		mediaType: 'movie',
		name: `Item ${id}`,
		cover: '',
		coverBlurhash: '',
		primaryReleaseDate,
		primaryReleasePrecision: 'day',
		tracked: false,
		...more
	});

	it('keeps untracked Items releasing within 3 months, earliest first, each once', () => {
		const got = discoverUpcoming(
			[
				[s(1, '2027-02-01'), s(2, '2026-12-09'), s(3, '2026-12-20', { tracked: true })],
				[s(4, '2027-03-10'), s(5, '2027-03-11'), s(6, ''), s(1, '2027-02-01')],
				[s(7, '2026-12-10', { mediaType: 'game' })]
			],
			'2026-12-10'
		);
		expect(got.map((i) => i.id)).toEqual([7, 1, 4]);
	});
});
