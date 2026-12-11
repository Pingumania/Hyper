import { expect, it } from 'vitest';
import { coverLayout } from './covers.ts';

it.each([
	[2408, 28, {}, 14, 28], // full rows at the smallest size
	[2408, 20, {}, 10, 20], // larger covers fill the rows
	[1288, 20, {}, 5, 20],
	[1288, 13, {}, 6, 12], // no size fits 13, so one is hidden
	[1288, 13, { all: true }, 7, 13],
	[2408, 19, { all: true }, 10, 19],
	[2408, 3, {}, 9, 3], // less than a row: largest covers
	[2408, 60, { target: 12 }, 12, 12],
	[288, 5, {}, 2, 4],
	[0, 5, {}, 2, 4],
	[2408, 0, {}, 14, 0]
])('%i px, %i covers, %o: %i columns, %i shown', (width, available, options, cols, shown) => {
	expect(coverLayout(width, available, options)).toEqual({ cols, shown });
});
