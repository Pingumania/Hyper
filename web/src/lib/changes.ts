import type { Change, ChangeGroup } from './api/types.ts';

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
