import { describe, expect, it } from 'vitest';
import { isCachedAsset } from './sw.ts';

const origin = 'https://hyper.test';
const assets = new Set(['/_app/immutable/entry/app.Ab12.js']);

describe('isCachedAsset', () => {
	it('caches the hashed assets of this build', () => {
		expect(isCachedAsset(new URL('/_app/immutable/entry/app.Ab12.js', origin), origin, assets)).toBe(true);
	});

	it('never caches API, Feed or image responses', () => {
		for (const path of ['/api/me', '/feed/abc', '/images/1/abcd']) {
			expect(isCachedAsset(new URL(path, origin), origin, new Set([...assets, path]))).toBe(false);
		}
	});

	it('never caches pages, other origins or unknown chunks', () => {
		expect(isCachedAsset(new URL('/library', origin), origin, assets)).toBe(false);
		expect(isCachedAsset(new URL('/_app/immutable/entry/app.Ab12.js', 'https://cdn.test'), origin, assets)).toBe(false);
		expect(isCachedAsset(new URL('/_app/immutable/entry/old.Zz99.js', origin), origin, assets)).toBe(false);
	});
});
