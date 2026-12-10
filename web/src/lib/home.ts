import type { CalendarEntry, ChangeGroup, ItemSummary } from './api/types.ts';
import { shiftMonth } from './calendar.ts';
import { daysBetween } from './dates.ts';

const pad = (n = 0) => String(n).padStart(2, '0');
const capitalize = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);

/** Entries of one Item on one date and Date precision, such as a game on several platforms. */
interface Merged {
	entry: CalendarEntry;
	where: string;
}

function merge(entries: CalendarEntry[]): Merged[] {
	const out: { entry: CalendarEntry; parts: string[] }[] = [];
	for (const e of entries) {
		const part = e.episode != null ? `S${pad(e.season)}E${pad(e.episode)}` : e.platform || capitalize(e.releaseType);
		const last = out.find((m) => m.entry.itemId === e.itemId && m.entry.date === e.date && m.entry.precision === e.precision);
		if (last) {
			if (part && !last.parts.includes(part)) last.parts.push(part);
		} else out.push({ entry: e, parts: part ? [part] : [] });
	}
	return out.map((m) => ({ entry: m.entry, where: m.parts.join(' · ') }));
}

/** The next `n` Items with a day-dated Release, earliest first, each on its own card. */
export function nextUp(entries: CalendarEntry[], today: string, n = 3): (Merged & { days: number })[] {
	const seen = new Set<number>();
	const out: (Merged & { days: number })[] = [];
	for (const m of merge(entries.filter((e) => e.precision === 'day' && e.date >= today))) {
		if (seen.has(m.entry.itemId)) continue;
		seen.add(m.entry.itemId);
		out.push({ ...m, days: daysBetween(today, m.entry.date) });
		if (out.length === n) break;
	}
	return out;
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

/** The Agenda as month groups in its own order, then a Later group for quarter, year and TBA dates. */
export function calendarGroups(agenda: { entries: CalendarEntry[]; later: CalendarEntry[] }): { label: string; rows: CalendarRow[] }[] {
	const groups: { label: string; rows: CalendarRow[] }[] = [];
	for (const m of merge(agenda.entries)) {
		const [y, mo] = m.entry.date.split('-').map(Number);
		const label = `${monthNames[mo - 1]} ${y}`;
		if (groups.at(-1)?.label !== label) groups.push({ label, rows: [] });
		groups.at(-1)!.rows.push(row(m));
	}
	if (agenda.later.length) groups.push({ label: 'Later', rows: merge(agenda.later).map(row) });
	return groups;
}

/** Releases in the next 7 days and Items with a Date change in the last 7 days, for the page header. */
export function headline(entries: CalendarEntry[], changes: ChangeGroup[], today: string): { soon: number; changed: number } {
	const soon = merge(entries.filter((e) => e.precision === 'day' && e.date >= today && daysBetween(today, e.date) <= 7)).length;
	const changed = new Set(changes.filter((g) => daysBetween(g.day, today) < 7).map((g) => g.itemId)).size;
	return { soon, changed };
}

/** Untracked Items of the upcoming Discover lists that release within 3 months, earliest first. */
export function discoverUpcoming(lists: ItemSummary[][], today: string, n = 12): ItemSummary[] {
	// YYYY-MM-DD strings compare as dates, so an end day such as 31 Feb still bounds the range.
	const end = shiftMonth(today.slice(0, 7), 3) + today.slice(7);
	const seen = new Set<number>();
	return lists
		.flat()
		.filter((i) => !i.tracked && i.primaryReleaseDate >= today && i.primaryReleaseDate <= end && !seen.has(i.id) && seen.add(i.id))
		.sort((a, b) => a.primaryReleaseDate.localeCompare(b.primaryReleaseDate))
		.slice(0, n);
}
