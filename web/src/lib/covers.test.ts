import { expect, it } from 'vitest';
import { coverLayout } from './covers.ts';

it.each([
	[2408, 28, {}, 9, 27], // the cover size depends on the width only
	[2408, 20, {}, 9, 18],
	[1288, 20, {}, 5, 20],
	[1288, 13, {}, 5, 10],
	[1288, 13, { all: true }, 5, 13],
	[2408, 19, { all: true }, 9, 19],
	[2408, 3, {}, 9, 3], // less than a row shows as is
	[2408, 60, { target: 12 }, 9, 18],
	[288, 5, {}, 2, 4],
	[0, 5, {}, 2, 4],
	[2408, 0, {}, 9, 0]
])('%i px, %i covers, %o: %i columns, %i shown', (width, available, options, cols, shown) => {
	expect(coverLayout(width, available, options)).toEqual({ cols, shown });
});
