// Duotone glyphs on a 24 px grid: the <svg> strokes and fills with currentColor at 28%; open lines set fill="none".
const line = (d: string) => `<path d="${d}" fill="none"/>`;
const ticket = '<path d="M3 8a2 2 0 0 0 0 4v0a2 2 0 0 0 0 4v2h18v-2a2 2 0 0 1 0-4 2 2 0 0 1 0-4V6H3z"/><path d="M14 6v12" stroke-dasharray="2 2"/>';
const sidebar = '<path d="M9 4H6a3 3 0 0 0-3 3v10a3 3 0 0 0 3 3h3z"/>' + line('M9 4h9a3 3 0 0 1 3 3v10a3 3 0 0 1-3 3H9');
const calendar = '<rect x="3" y="5" width="18" height="16" rx="3"/>';

export const icons = {
	// movie, series and game from Keyline Icons, (c) 2026 Keyline Icons, MIT License: https://github.com/keyline-icons/keyline-icons/blob/main/LICENSE
	movie: '<rect x="3" y="3" width="18" height="18" rx="3"/>' + line('M8 3v18M16 3v18M3 12h18M3 7.5h5M16 7.5h5M3 16.5h5M16 16.5h5'),
	series: '<rect x="2" y="8" width="20" height="13" rx="3"/>' + line('m8 3 4 5 4-5'),
	game: '<circle cx="16" cy="7" r="3"/><rect x="3" y="14" width="18" height="6" rx="2"/>' + line('m14.78 9.74-1.56 3.52'),
	check: line('m5 12 5 5 9-10'),
	delayed: '<path d="M12 3 2 20h20z"/>' + line('M12 10v4M12 17h.01'),
	clock: '<circle cx="12" cy="12" r="9"/>' + line('M12 7v5l3 2'),
	unknown: '<circle cx="12" cy="12" r="9"/>' + line('M9.5 9.5a2.5 2.5 0 1 1 3.5 2.3c-.6.3-1 .8-1 1.5v.2M12 17h.01'),
	hourglass: line('M7 3h10M7 21h10M8 3c0 5 8 5 8 9s-8 4-8 9M16 3c0 5-8 5-8 9s8 4 8 9'),
	library: '<rect x="3" y="3" width="7" height="7" rx="2"/><rect x="14" y="3" width="7" height="7" rx="2"/><rect x="3" y="14" width="7" height="7" rx="2"/><rect x="14" y="14" width="7" height="7" rx="2"/>',
	calendar: calendar + line('M3 10h18M8 3v4M16 3v4'),
	calendarAdd: calendar + line('M3 10h18M8 3v4M16 3v4M12 13v5M9.5 15.5h5'),
	discover: '<circle cx="12" cy="12" r="9"/><path d="m15.5 8.5-2 5-5 2 2-5z"/>',
	search: '<circle cx="11" cy="11" r="7"/>' + line('m20 20-3.5-3.5'),
	collection: '<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>',
	collectionAdd:
		'<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z" fill-opacity="1"/><path d="M12 10v6M9 13h6" fill="none" stroke="var(--color-button)"/>',
	preferences: line('M4 6h10M18 6h2M4 12h4M12 12h8M4 18h12') + '<circle cx="16" cy="6" r="2"/><circle cx="10" cy="12" r="2"/><circle cx="18" cy="18" r="2"/>',
	about: '<circle cx="12" cy="12" r="9"/>' + line('M12 11v5M12 8h.01'),
	logout: line('M15 4h3a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2h-3M10 17l-5-5 5-5M5 12h11'),
	user: '<circle cx="12" cy="8" r="4"/><path d="M4 21a8 8 0 0 1 16 0"/>',
	theatrical: ticket,
	digital: '<path d="M7 18a4 4 0 0 1-.5-8 6 6 0 0 1 11.5 1.5A3.5 3.5 0 0 1 17.5 18z"/>' + line('M12 11v5M10 14l2 2 2-2'),
	physical: '<circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="2.5"/>',
	play: '<path d="M8 5v14l11-7z"/>',
	cast: '<circle cx="9" cy="8" r="3.5"/><path d="M2.5 20a6.5 6.5 0 0 1 13 0"/>' + line('M16 4.5a3.5 3.5 0 0 1 0 7M18 14.5a6.5 6.5 0 0 1 3.5 5.5'),
	crew: '<path d="M3 10v4h4l8 5V5L7 10z"/>' + line('M18 9a4 4 0 0 1 0 6'),
	studio: '<rect x="4" y="3" width="16" height="18" rx="2"/>' + line('M9 7h1M14 7h1M9 11h1M14 11h1M9 15h1M14 15h1'),
	rating: '<path d="M12 3 4 6v6c0 5 3.5 8 8 9 4.5-1 8-4 8-9V6z"/>',
	genre: '<path d="M3 12V4h8l10 10-8 8z"/><circle cx="7.5" cy="8.5" r="1.2"/>',
	globe: '<circle cx="12" cy="12" r="9"/>' + line('M3 12h18M12 3c3 3 3 15 0 18M12 3c-3 3-3 15 0 18'),
	language: line('M4 5h9M8.5 3v2M6 5c1 4 4 7 7 8M11 5c-1 4-4 7-7 8') + line('m13 21 4-9 4 9M14.5 18h5'),
	external: line('M14 4h6v6M20 4l-9 9M18 14v5a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V7a1 1 0 0 1 1-1h5'),
	music: '<circle cx="7" cy="18" r="3"/><circle cx="17" cy="16" r="3"/>' + line('M10 18V5l10-2v13'),
	star: '<path d="m12 3 2.7 5.6 6.1.9-4.4 4.3 1 6.1L12 17l-5.5 2.9 1-6.1-4.4-4.3 6.1-.9z"/>',
	close: line('M6 6l12 12M18 6 6 18'),
	trash: '<path d="M6 7l1 13h10l1-13z"/>' + line('M4 7h16M10 11v6M14 11v6M9 7V4h6v3'),
	edit: '<path d="M4 20h4L19 9l-4-4L4 16z"/>',
	plus: line('M12 5v14M5 12h14'),
	prev: line('m15 6-6 6 6 6'),
	next: line('m9 6 6 6-6 6'),
	sync: line('M20 11a8 8 0 0 0-14-4.5L4 9M4 4v5h5M4 13a8 8 0 0 0 14 4.5L20 15M20 20v-5h-5'),
	collapse: sidebar + line('m16.5 9-3 3 3 3'),
	expand: sidebar + line('m13.5 9 3 3-3 3'),
	copy: '<rect x="8" y="8" width="12" height="12" rx="2"/>' + line('M16 8V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h2'),
	feed: line('M5 11a8 8 0 0 1 8 8M5 5a14 14 0 0 1 14 14') + '<circle cx="6" cy="18" r="1.5"/>',
	image: '<rect x="3" y="5" width="18" height="14" rx="3"/><circle cx="8.5" cy="10" r="1.5"/>' + line('m21 16-5-5-8 8'),
	error: '<circle cx="12" cy="12" r="9"/>' + line('M12 7v6M12 16.5h.01'),
	removed: '<circle cx="12" cy="12" r="9"/>' + line('M8 12h8')
};

export type IconName = keyof typeof icons;
