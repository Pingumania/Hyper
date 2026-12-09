import { describe, expect, it } from 'vitest';
import type { Change, ChangeGroup } from './api/types.ts';
import { byDay, dateLabel, releaseLabel } from './changes.ts';

const base: Change = { country: '', releaseType: '', oldDate: '', oldPrecision: 'day', newDate: '', newPrecision: 'day', changedAt: 0 };

describe('dateLabel', () => {
	it('renders each Date precision without shifting the day', () => {
		expect(dateLabel('2026-01-01', 'day')).toBe('2026-01-01');
		expect(dateLabel('2026-07-01', 'month')).toBe('2026-07');
		expect(dateLabel('2026-10-01', 'quarter')).toBe('Q4 2026');
		expect(dateLabel('2026-01-01', 'year')).toBe('2026');
		expect(dateLabel('', 'tba')).toBe('TBA');
	});

	it('shows a dropped Release as no date', () => {
		expect(dateLabel('', '')).toBe('no date');
	});
});

describe('releaseLabel', () => {
	it('names movie, game and episode Releases', () => {
		expect(releaseLabel({ ...base, country: 'US', releaseType: 'theatrical' })).toBe('US theatrical');
		expect(releaseLabel({ ...base, platform: 'PC', region: 'europe' })).toBe('PC (europe)');
		expect(releaseLabel({ ...base, season: 0, episode: 3 })).toBe('S00E03');
		expect(releaseLabel({ ...base, season: 2, episode: 11 })).toBe('S02E11');
	});
});

describe('byDay', () => {
	it('groups ChangeGroups by day, keeping order', () => {
		const g = (itemId: number, day: string) => ({ itemId, day }) as ChangeGroup;
		expect(byDay([g(1, '2026-06-02'), g(2, '2026-06-02'), g(1, '2026-06-01')])).toEqual([
			{ day: '2026-06-02', groups: [g(1, '2026-06-02'), g(2, '2026-06-02')] },
			{ day: '2026-06-01', groups: [g(1, '2026-06-01')] }
		]);
	});
});
