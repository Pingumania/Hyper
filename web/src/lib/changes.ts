import type { Change, ChangeGroup, DatePrecision } from './api/types.ts';

/** Renders a YYYY-MM-DD string at its Date precision by slicing it, never through `Date`; an empty precision is a dropped Release. */
export function dateLabel(date: string, precision: DatePrecision | ''): string {
	if (precision === '') return 'no date';
	if (precision === 'tba' || !date) return 'TBA';
	const [y, m] = date.split('-');
	if (precision === 'year') return y;
	if (precision === 'quarter') return `Q${Math.ceil(Number(m) / 3)} ${y}`;
	if (precision === 'month') return `${y}-${m}`;
	return date;
}

export function releaseLabel(c: Change): string {
	const pad = (n: number) => String(n).padStart(2, '0');
	if (c.episode !== undefined) return `S${pad(c.season ?? 0)}E${pad(c.episode)}`;
	if (c.platform) return c.region ? `${c.platform} (${c.region})` : c.platform;
	return [c.country, c.releaseType].filter(Boolean).join(' ');
}

/** Splits ChangeGroups, already sorted newest day first, into one entry per day. */
export function byDay(groups: ChangeGroup[]): { day: string; groups: ChangeGroup[] }[] {
	const days: { day: string; groups: ChangeGroup[] }[] = [];
	for (const g of groups) {
		if (days.at(-1)?.day !== g.day) days.push({ day: g.day, groups: [] });
		days.at(-1)!.groups.push(g);
	}
	return days;
}
