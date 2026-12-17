/** Heading fonts a user can pick; the pick is kept in this browser under `fontKey` and read again by app.html before the first paint. */
export const headingFonts = [
	{ value: 'space-grotesk', label: 'Space Grotesk' },
	{ value: 'sora', label: 'Sora' },
	{ value: 'readex-pro', label: 'Readex Pro' },
	{ value: 'poppins', label: 'Poppins' }
];

export const fontKey = 'hyper-font';

export function headingFont(): string {
	return localStorage.getItem(fontKey) ?? headingFonts[0].value;
}

export function setHeadingFont(font: string) {
	localStorage.setItem(fontKey, font);
	document.documentElement.dataset.font = font;
}
