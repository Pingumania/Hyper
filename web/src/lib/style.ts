import type { MediaType } from './api/types.ts';

export const mediaLabel: Record<MediaType, string> = { movie: 'Movie', series: 'Series', game: 'Game' };
export const mediaPlural: Record<MediaType, string> = { movie: 'Movies', series: 'Series', game: 'Games' };
export const mediaTypes: MediaType[] = ['movie', 'series', 'game'];

// Full class names, so Tailwind finds them in the source.
const tones: Record<MediaType, string> = {
	movie: 'bg-movie/18 text-movie',
	series: 'bg-series/18 text-series',
	game: 'bg-game/18 text-game'
};

export const mediaText: Record<MediaType, string> = { movie: 'text-movie', series: 'text-series', game: 'text-game' };

/** Tint classes of a media type: an 18% fill behind a full-colour icon. */
export const mediaTone = (type: MediaType) => tones[type];

/** Shared class strings of style 4: soft corners, tint over solid, no shadows. */
export const ui = {
	h1: 'font-display text-[32px] leading-tight font-semibold',
	h2: 'font-display text-xl font-semibold',
	panel: 'rounded-panel bg-surface p-5',
	row: 'rounded-row bg-surface',
	field: 'h-11 rounded-row border border-line bg-surface px-4 text-sm text-ink outline-none placeholder:text-muted focus:border-action read-only:text-muted',
	select: 'h-11 w-34 rounded-row border border-line bg-surface px-3.5 text-sm text-ink hover:bg-raised aria-expanded:border-action',
	primary: 'inline-flex h-11 items-center justify-center gap-2 rounded-row bg-action px-5 text-sm font-semibold text-on-accent hover:bg-action/90 disabled:opacity-50',
	quiet: 'inline-flex h-10 items-center justify-center gap-2 rounded-control bg-raised px-4 text-sm font-medium text-ink hover:bg-line disabled:opacity-50',
	segmented: 'inline-flex flex-wrap gap-0.5 rounded-row bg-surface p-1',
	segment:
		'inline-flex h-9 items-center rounded-control px-4 text-[13px] font-medium text-soft hover:text-ink aria-pressed:bg-raised aria-pressed:text-ink aria-selected:bg-raised aria-selected:text-ink aria-[current=page]:bg-raised aria-[current=page]:text-ink',
	tag: 'inline-flex items-center rounded-tag px-2 py-0.5 text-xs font-semibold',
	muted: 'text-sm text-muted',
	error: 'bg-error/15 text-error',
	ok: 'text-sm text-action'
};
