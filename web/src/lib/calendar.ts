import type { CalendarEntry, MediaType } from './api/types.ts';
import { daysBetween } from './dates.ts';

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

export function entryLabel(e: CalendarEntry): string {
	if (e.episode != null) return `${e.name} S${pad(e.season ?? 0)}E${pad(e.episode)}`;
	if (e.releaseType) return `${e.name} (${e.releaseType}, ${e.country})`;
	if (e.platform) return `${e.name} (${e.platform}, ${e.region})`;
	return e.name;
}

/** Today as YYYY-MM-DD in the IANA zone, or the browser's zone when empty. */
export function today(timeZone: string, now = new Date()): string {
	return new Intl.DateTimeFormat('en-CA', { timeZone: timeZone || undefined, year: 'numeric', month: '2-digit', day: '2-digit' }).format(now);
}

export function feedUrl(url: string, type: MediaType | ''): string {
	return type ? `${url}?type=${type}` : url;
}

const capitalize = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);

/** Entries of one Item on one date and Date precision, such as a game on several platforms. */
interface Merged {
	entry: CalendarEntry;
	where: string;
}

function merge(entries: CalendarEntry[]): Merged[] {
	const out: { entry: CalendarEntry; parts: string[] }[] = [];
	for (const e of entries) {
		const part = e.episode != null ? `S${pad(e.season ?? 0)}E${pad(e.episode)}` : e.platform || capitalize(e.releaseType);
		const last = out.find((m) => m.entry.itemId === e.itemId && m.entry.date === e.date && m.entry.precision === e.precision);
		if (last) {
			if (part && !last.parts.includes(part)) last.parts.push(part);
		} else out.push({ entry: e, parts: part ? [part] : [] });
	}
	return out.map((m) => ({ entry: m.entry, where: m.parts.join(' · ') }));
}

const monthNames = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];
const weekdays = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];

export interface CalendarRow extends Merged {
	/** Day of month for exact dates, else what is known: month, quarter, year or TBA. */
	day: string;
	weekday: string;
}

function row(m: Merged): CalendarRow {
	const { date, precision } = m.entry;
	const [y, mo, d] = date.split('-').map(Number);
	const day = { day: String(d), month: monthNames[mo - 1]?.slice(0, 3), quarter: `Q${Math.ceil(mo / 3)}`, year: String(y), tba: 'TBA' }[precision];
	// Date.UTC on the parts keeps the calendar day free of any time-zone shift.
	const weekday = precision === 'day' ? weekdays[new Date(Date.UTC(y, mo - 1, d)).getUTCDay()] : '';
	return { ...m, day: date ? day : 'TBA', weekday };
}

/** The Agenda as the next 7 days, then month groups in its own order, then a Later group for quarter, year and TBA dates. */
export function calendarGroups(agenda: { entries: CalendarEntry[]; later: CalendarEntry[] }, today: string): { label: string; rows: CalendarRow[] }[] {
	const soon = (e: CalendarEntry) => e.precision === 'day' && daysBetween(today, e.date) <= 7;
	const groups = [{ label: 'Next 7 days', rows: merge(agenda.entries.filter(soon)).map(row) }];
	for (const m of merge(agenda.entries.filter((e) => !soon(e)))) {
		const [y, mo] = m.entry.date.split('-').map(Number);
		const label = `${monthNames[mo - 1]} ${y}`;
		if (groups.at(-1)!.label !== label) groups.push({ label, rows: [] });
		groups.at(-1)!.rows.push(row(m));
	}
	groups.push({ label: 'Later', rows: merge(agenda.later).map(row) });
	return groups.filter((g) => g.rows.length);
}
