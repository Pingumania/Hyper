import { describe, expect, it } from 'vitest';
import { mediaTone, mediaLabel } from './style.ts';

describe('mediaTone', () => {
	it('tints each media type in its own colour: coral movie, lavender series, mint game', () => {
		expect(mediaTone('movie')).toBe('bg-movie/18 text-movie');
		expect(mediaTone('series')).toBe('bg-series/18 text-series');
		expect(mediaTone('game')).toBe('bg-game/18 text-game');
	});

	it('names the media type for its tooltip', () => {
		expect(mediaLabel.series).toBe('Series');
	});
});
