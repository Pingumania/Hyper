import { describe, expect, it } from 'vitest';
import type { CalendarEntry } from './api/types.ts';
import { dateLabel, entryLabel, feedUrl, monthGrid, shiftMonth, today } from './calendar.ts';

function entry(name: string, date: string, precision: CalendarEntry['precision'] = 'day'): CalendarEntry {
	return { itemId: 1, mediaType: 'movie', name, country: '', releaseType: '', date, precision };
}

describe('monthGrid', () => {
	it('lays a month out in Monday-first weeks with day entries on their day and month entries as banners', () => {
		const grid = monthGrid('2026-12', [entry('Dune', '2026-12-18'), entry('Hades II', '2026-12-01', 'month'), entry('Arcane', '2026-12-18')]);

		expect(grid.banners.map((e) => e.name)).toEqual(['Hades II']);
		expect(grid.weeks).toHaveLength(5);
		// 2026-12-01 is a Tuesday, so the first week starts on Monday 2026-11-30.
		expect(grid.weeks[0][0]).toEqual({ date: '2026-11-30', day: 30, inMonth: false, entries: [] });
		expect(grid.weeks[0][1].date).toBe('2026-12-01');
		expect(grid.weeks[4][6]).toEqual({ date: '2027-01-03', day: 3, inMonth: false, entries: [] });
		const day18 = grid.weeks.flat().find((d) => d.date === '2026-12-18');
		expect(day18?.entries.map((e) => e.name)).toEqual(['Dune', 'Arcane']);
	});

	it('handles February of a leap year starting on a Monday', () => {
		const grid = monthGrid('2027-02', []);
		expect(grid.weeks).toHaveLength(4);
		expect(grid.weeks[0][0].date).toBe('2027-02-01');
		expect(grid.weeks[3][6].date).toBe('2027-02-28');
		expect(monthGrid('2028-02', []).weeks.flat().filter((d) => d.inMonth)).toHaveLength(29);
	});
});

describe('shiftMonth', () => {
	it('steps across year boundaries', () => {
		expect(shiftMonth('2026-12', 1)).toBe('2027-01');
		expect(shiftMonth('2027-01', -1)).toBe('2026-12');
		expect(shiftMonth('2026-06', 0)).toBe('2026-06');
	});
});

describe('dateLabel', () => {
	it('shows a date only as precisely as it is known', () => {
		expect(dateLabel('2026-12-18', 'day')).toBe('2026-12-18');
		expect(dateLabel('2027-03-01', 'month')).toBe('2027-03');
		expect(dateLabel('2027-07-01', 'quarter')).toBe('Q3 2027');
		expect(dateLabel('2027-01-01', 'year')).toBe('2027');
		expect(dateLabel('', 'tba')).toBe('TBA');
	});
});

describe('entryLabel', () => {
	it('names the episode or the movie Release', () => {
		expect(entryLabel({ ...entry('Arcane', '2026-12-18'), mediaType: 'series', season: 2, episode: 3 })).toBe('Arcane S02E03');
		expect(entryLabel({ ...entry('Dune', '2026-12-18'), country: 'US', releaseType: 'digital' })).toBe('Dune (digital, US)');
		expect(entryLabel(entry('Hades II', '2026-12-18'))).toBe('Hades II');
	});
});

describe('today', () => {
	it("is the user's day in their Time zone", () => {
		const now = new Date(Date.UTC(2026, 11, 9, 23, 30));
		expect(today('Europe/Berlin', now)).toBe('2026-12-10');
		expect(today('America/New_York', now)).toBe('2026-12-09');
	});
});

describe('feedUrl', () => {
	it('adds the media type filter', () => {
		expect(feedUrl('https://h.example/feed/abc', '')).toBe('https://h.example/feed/abc');
		expect(feedUrl('https://h.example/feed/abc', 'game')).toBe('https://h.example/feed/abc?type=game');
	});
});
