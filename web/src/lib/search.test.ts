import { describe, expect, it } from 'vitest';
import { scopeFor, searchPath } from './search.ts';

describe('scopeFor', () => {
	it('defaults to the page the user is on', () => {
		expect(scopeFor('/library')).toEqual({ scope: 'library' });
		expect(scopeFor('/library/upcoming')).toEqual({ scope: 'library' });
		expect(scopeFor('/collections/7')).toEqual({ scope: 'collection', collection: 7 });
		expect(scopeFor('/collections')).toEqual({ scope: 'everywhere' });
		expect(scopeFor('/')).toEqual({ scope: 'everywhere' });
		expect(scopeFor('/items/3')).toEqual({ scope: 'everywhere' });
	});
});

describe('searchPath', () => {
	it('asks only local results unless the provider step is wanted', () => {
		expect(searchPath(' dune 2 ', { scope: 'everywhere' }, '', true)).toBe('/api/search?q=dune+2&scope=everywhere&local=1');
		expect(searchPath('dune', { scope: 'everywhere' }, 'movie', false)).toBe('/api/search?q=dune&scope=everywhere&type=movie');
		expect(searchPath('dune', { scope: 'collection', collection: 7 }, 'game', false)).toBe(
			'/api/search?q=dune&scope=collection&collection=7&type=game'
		);
	});
});
