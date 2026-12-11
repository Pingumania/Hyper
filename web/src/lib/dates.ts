import type { DatePrecision } from './api/types.ts';

// Release dates are YYYY-MM-DD calendar dates: parse them by hand, never with new Date('YYYY-MM-DD').
const months = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];

function parts(date: string): [number, number, number] {
	const [y, m, d] = date.split('-').map(Number);
	return [y, m, d];
}

/** A Release date as far as its Date precision knows it, e.g. "March 2027" for month precision; an empty precision is a dropped Release. */
export function formatDate(date: string, precision: DatePrecision | ''): string {
	if (precision === '') return 'no date';
	if (!date || precision === 'tba') return 'TBA';
	const [y, m, d] = parts(date);
	switch (precision) {
		case 'day':
			return `${d} ${months[m - 1].slice(0, 3)} ${y}`;
		case 'month':
			return `${months[m - 1]} ${y}`;
		case 'quarter':
			return `Q${Math.ceil(m / 3)} ${y}`;
		case 'year':
			return String(y);
	}
}

/** Last day of the precision period, as YYYY-MM-DD; imprecise dates are stored as their period's first day. */
function periodEnd(date: string, precision: DatePrecision): string {
	const [y, m] = parts(date);
	const lastMonth = { day: 0, month: m, quarter: Math.ceil(m / 3) * 3, year: 12, tba: 0 }[precision];
	if (!lastMonth) return date;
	return new Date(Date.UTC(y, lastMonth, 0)).toISOString().slice(0, 10);
}

export function daysBetween(from: string, to: string): number {
	const [fy, fm, fd] = parts(from);
	const [ty, tm, td] = parts(to);
	return Math.round((Date.UTC(ty, tm - 1, td) - Date.UTC(fy, fm - 1, fd)) / 86_400_000);
}

/** "Released", a countdown to an exact day, or "" while the date is unknown or only roughly known. */
export function releaseStatus(date: string, precision: DatePrecision, today: string): string {
	if (!date || precision === 'tba') return '';
	if (precision !== 'day') return periodEnd(date, precision) <= today ? 'Released' : '';
	const days = daysBetween(today, date);
	if (days < 0) return 'Released';
	if (days === 0) return 'today';
	return days === 1 ? 'tomorrow' : `in ${days} days`;
}

export interface Countdown {
	label: string;
	/** soon: an exact day within 14 days; later: further or only roughly known; unknown: TBA; out: released. */
	tone: 'soon' | 'later' | 'unknown' | 'out';
}

/** The short countdown chip of a Release date. */
export function countdown(date: string, precision: DatePrecision, today: string): Countdown {
	if (!date || precision === 'tba') return { label: 'TBA', tone: 'unknown' };
	if (releaseStatus(date, precision, today) === 'Released') return { label: 'Out', tone: 'out' };
	const days = daysBetween(today, date);
	if (precision === 'day' && days <= 14) return { label: days === 0 ? 'Today' : `${days}d`, tone: 'soon' };
	const [y, m] = parts(date);
	const year = String(y) === today.slice(0, 4) ? '' : ` ’${String(y).slice(-2)}`;
	if (precision === 'year') return { label: String(y), tone: 'later' };
	if (precision === 'quarter') return { label: `Q${Math.ceil(m / 3)} ’${String(y).slice(-2)}`, tone: 'later' };
	return { label: months[m - 1].slice(0, 3) + year, tone: 'later' };
}

/** Today's calendar day in an IANA Time zone. */
export function todayIn(zone: string | undefined, now = new Date()): string {
	return new Intl.DateTimeFormat('en-CA', { timeZone: zone || undefined, year: 'numeric', month: '2-digit', day: '2-digit' }).format(now);
}
