import type { CalendarEntry, DatePrecision, MediaType } from './api/types.ts';

export interface GridDay {
	date: string;
	day: number;
	inMonth: boolean;
	entries: CalendarEntry[];
}

const pad = (n: number) => String(n).padStart(2, '0');

// Date.UTC arithmetic on numeric parts keeps calendar dates free of any time-zone shift.
function isoUTC(ms: number): string {
	const d = new Date(ms);
	return `${d.getUTCFullYear()}-${pad(d.getUTCMonth() + 1)}-${pad(d.getUTCDate())}`;
}

/** Monday-first weeks covering `month` (YYYY-MM), with day-precision entries on their day and month-precision entries as banners. */
export function monthGrid(month: string, entries: CalendarEntry[]): { weeks: GridDay[][]; banners: CalendarEntry[] } {
	const [y, m] = month.split('-').map(Number);
	const first = Date.UTC(y, m - 1, 1);
	const last = Date.UTC(y, m, 0);
	const dayMs = 86_400_000;
	const start = first - ((new Date(first).getUTCDay() + 6) % 7) * dayMs;
	const weeks: GridDay[][] = [];
	for (let t = start; t <= last; t += 7 * dayMs) {
		weeks.push(
			Array.from({ length: 7 }, (_, i) => {
				const date = isoUTC(t + i * dayMs);
				return {
					date,
					day: Number(date.slice(8)),
					inMonth: date.startsWith(month),
					entries: entries.filter((e) => e.precision === 'day' && e.date === date)
				};
			})
		);
	}
	return { weeks, banners: entries.filter((e) => e.precision === 'month') };
}

/** The month `delta` months from `month`, both YYYY-MM. */
export function shiftMonth(month: string, delta: number): string {
	const [y, m] = month.split('-').map(Number);
	return isoUTC(Date.UTC(y, m - 1 + delta, 1)).slice(0, 7);
}

/** A YYYY-MM-DD date shown only as precisely as it is known; imprecise dates hold the period's first day. */
export function dateLabel(date: string, precision: DatePrecision): string {
	const [y, m] = date.split('-');
	switch (precision) {
		case 'day':
			return date;
		case 'month':
			return `${y}-${m}`;
		case 'quarter':
			return `Q${Math.floor((Number(m) - 1) / 3) + 1} ${y}`;
		case 'year':
			return y;
		default:
			return 'TBA';
	}
}

export function entryLabel(e: CalendarEntry): string {
	if (e.episode != null) return `${e.name} S${pad(e.season ?? 0)}E${pad(e.episode)}`;
	if (e.releaseType) return `${e.name} (${e.releaseType}, ${e.country})`;
	return e.name;
}

/** Today as YYYY-MM-DD in the IANA zone, or the browser's zone when empty. */
export function today(timeZone: string, now = new Date()): string {
	return new Intl.DateTimeFormat('en-CA', { timeZone: timeZone || undefined, year: 'numeric', month: '2-digit', day: '2-digit' }).format(now);
}

export function feedUrl(url: string, type: MediaType | ''): string {
	return type ? `${url}?type=${type}` : url;
}
