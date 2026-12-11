import { expect, it } from 'vitest';
import page from '../routes/design/+page.svelte?raw';
import { ui } from './style.ts';

it('shows every shared component on the design page', () => {
	const names = Object.keys(import.meta.glob('./ui/*.svelte')).map((p) => p.split('/').at(-1)!.replace('.svelte', ''));
	expect(names).not.toEqual([]);
	expect(names.filter((n) => !new RegExp(`<${n}[\\s>]`).test(page))).toEqual([]);
});

it('shows every shared style on the design page', () => {
	expect(Object.keys(ui).filter((k) => !new RegExp(`ui\\.${k}\\b`).test(page))).toEqual([]);
});
