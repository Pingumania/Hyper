import { describe, expect, it } from 'vitest';
import { countdown, formatDate, releaseStatus, todayIn } from './dates.ts';

describe('formatDate', () => {
	it('shows only the part of the date its Date precision knows', () => {
		expect(formatDate('1999-03-31', 'day')).toBe('31 Mar 1999');
		expect(formatDate('2027-03-01', 'month')).toBe('March 2027');
		expect(formatDate('2026-07-01', 'quarter')).toBe('Q3 2026');
		expect(formatDate('2027-01-01', 'year')).toBe('2027');
		expect(formatDate('', 'tba')).toBe('TBA');
		expect(formatDate('', '')).toBe('no date');
	});
});

describe('releaseStatus', () => {
	it('counts down to an exact day', () => {
		expect(releaseStatus('2026-06-11', 'day', '2026-06-01')).toBe('in 10 days');
		expect(releaseStatus('2026-06-02', 'day', '2026-06-01')).toBe('tomorrow');
		expect(releaseStatus('2026-06-01', 'day', '2026-06-01')).toBe('today');
		expect(releaseStatus('2026-12-25', 'day', '2026-03-01')).toBe('in 299 days');
	});

	it('says Released once the whole precision period has passed', () => {
		expect(releaseStatus('2026-05-31', 'day', '2026-06-01')).toBe('Released');
		expect(releaseStatus('2026-05-01', 'month', '2026-06-01')).toBe('Released');
		expect(releaseStatus('2026-01-01', 'quarter', '2026-03-31')).toBe('Released');
		expect(releaseStatus('2025-01-01', 'year', '2026-06-01')).toBe('Released');
	});

	it('gives no countdown while an imprecise period is still running or the date is unknown', () => {
		expect(releaseStatus('2026-06-01', 'month', '2026-06-15')).toBe('');
		expect(releaseStatus('2026-01-01', 'quarter', '2026-03-30')).toBe('');
		expect(releaseStatus('2027-01-01', 'year', '2026-06-01')).toBe('');
		expect(releaseStatus('', 'tba', '2026-06-01')).toBe('');
	});
});

describe('todayIn', () => {
	it('gives the calendar day in the Time zone', () => {
		const instant = new Date('2026-06-01T23:30:00Z');
		expect(todayIn('Europe/Berlin', instant)).toBe('2026-06-02');
		expect(todayIn('America/New_York', instant)).toBe('2026-06-01');
	});
});

describe('countdown', () => {
	it('is solid and counts days within 14 days', () => {
		expect(countdown('2026-06-01', 'day', '2026-06-01')).toEqual({ label: 'Today', tone: 'soon' });
		expect(countdown('2026-06-03', 'day', '2026-06-01')).toEqual({ label: '2d', tone: 'soon' });
		expect(countdown('2026-06-15', 'day', '2026-06-01')).toEqual({ label: '14d', tone: 'soon' });
	});

	it('is neutral later and names the month, with the year only when it is not this year', () => {
		expect(countdown('2026-06-16', 'day', '2026-06-01')).toEqual({ label: 'Jun', tone: 'later' });
		expect(countdown('2027-02-01', 'month', '2026-12-10')).toEqual({ label: 'Feb 2027', tone: 'later' });
		expect(countdown('2027-01-01', 'quarter', '2026-12-10')).toEqual({ label: 'Q1 2027', tone: 'later' });
		expect(countdown('2027-01-01', 'year', '2026-12-10')).toEqual({ label: '2027', tone: 'later' });
	});

	it('counts a month-precision date that includes today as later, not out', () => {
		expect(countdown('2026-12-01', 'month', '2026-12-10')).toEqual({ label: 'Dec', tone: 'later' });
	});

	it('is muted while the date is unknown', () => {
		expect(countdown('', 'tba', '2026-12-10')).toEqual({ label: 'TBA', tone: 'unknown' });
	});

	it('says out once released', () => {
		expect(countdown('2026-05-31', 'day', '2026-06-01')).toEqual({ label: 'Out', tone: 'out' });
		expect(countdown('2026-04-01', 'quarter', '2026-07-01')).toEqual({ label: 'Out', tone: 'out' });
	});
});
