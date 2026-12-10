import type { MediaType } from './api/types.ts';

export const mediaLabel: Record<MediaType, string> = { movie: 'Movie', series: 'Series', game: 'Game' };

// Full class names, so Tailwind finds them in the source.
const tones: Record<MediaType, string> = {
	movie: 'bg-movie/18 text-movie',
	series: 'bg-series/18 text-series',
	game: 'bg-game/18 text-game'
};

/** Tint classes of a media type: an 18% fill behind a full-colour icon. */
export const mediaTone = (type: MediaType) => tones[type];
