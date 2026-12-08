// Mirrors the Go response structs in internal/httpapi.

/** GET /api/me */
export interface Me {
	username: string;
	role: 'user' | 'admin';
	/** Two-letter country code; PATCH /api/me {"region": "DE"} changes it. */
	region: string;
	/** Language code like en or pt-BR, the instance default unless overridden; PATCH /api/me {"language": "de"} changes it. */
	language: string;
	/** IANA time zone like Europe/Berlin, empty until set (then the instance time zone applies); PATCH /api/me {"timeZone": "Europe/Berlin"} changes it. */
	timeZone: string;
}

/**
 * Admin only. GET /api/users returns Page<User>; PATCH /api/users/{id} {"role"?, "disabled"?} returns User; DELETE removes the user and their data.
 * Both answer 409 when the change would leave no enabled admin. */
export interface User {
	id: number;
	username: string;
	role: 'user' | 'admin';
	disabled: boolean;
}

export type MediaType = 'movie' | 'series' | 'game';
export type DatePrecision = 'day' | 'month' | 'quarter' | 'year' | 'tba';

/** One slice of a list endpoint, requested with ?offset= and ?limit= (default 50, at most 200). `total` counts the whole list and is 0 when offset is past its end. */
export interface Page<T> {
	items: T[];
	total: number;
}

/** GET /api/collections returns Page<Collection>; POST creates and PATCH /api/collections/{id} renames with {"name"}. */
export interface Collection {
	id: number;
	name: string;
}

/**
 * An Item in GET /api/search?q= (array; optional scope=everywhere|library|collection with collection={id}, and type=movie|series|game) and in Page<ItemSummary> from GET /api/library and GET /api/collections/{id}/items,
 * which take ?list=upcoming|released. Dates are YYYY-MM-DD strings: never pass them to `new Date()`. */
export interface ItemSummary {
	id: number;
	mediaType: MediaType;
	name: string;
	/** Image route URL (/images/...), empty when the Item has no cover. */
	cover: string;
	/** BlurHash of the cover, empty until the cover is first loaded. */
	coverBlurhash: string;
	/** Empty when no date is known. */
	primaryReleaseDate: string;
	primaryReleasePrecision: DatePrecision;
	tracked: boolean;
}

/** Movie Releases carry country and releaseType; game Releases carry platform and IGDB region, one per platform for the user's Region; episodes carry season (0 = specials) and episode. */
export interface Release {
	country?: string;
	releaseType?: 'theatrical' | 'digital' | 'physical';
	platform?: string;
	region?: string;
	season?: number;
	episode?: number;
	/** Empty for TBA. */
	date: string;
	precision: DatePrecision;
	/** Episodes only: the Local day in the user's Time zone, empty for TBA; `date` stays the provider's day. */
	localDay?: string;
	/** Date changes of this Release, oldest first. */
	history: DateChange[];
}

/** A recorded Date change. `changedAt` is unix seconds. An empty `newPrecision` means the provider dropped the Release (no date). */
export interface DateChange {
	oldDate: string;
	oldPrecision: DatePrecision;
	newDate: string;
	newPrecision: DatePrecision | '';
	changedAt: number;
}

export interface Change extends DateChange {
	country: string;
	releaseType: 'theatrical' | 'digital' | 'physical' | '';
	/** Set for game Releases. */
	platform?: string;
	region?: string;
	/** Set for episodes. */
	season?: number;
	episode?: number;
}

/** One Item's Date changes on one day; GET /api/changes returns the last 30 days, newest first. */
export interface ChangeGroup {
	itemId: number;
	mediaType: MediaType;
	name: string;
	cover: string;
	coverBlurhash: string;
	/** YYYY-MM-DD */
	day: string;
	/** The Item became Removed on this day. */
	removed?: boolean;
	changes: Change[];
}

/** GET /api/items/{id} */
export interface ItemDetail extends ItemSummary {
	summary: string;
	tagline: string;
	/** In the user's Language, else the instance Language. */
	genres: string[];
	keywords: string[];
	details: { runtime?: number };
	releases: Release[];
	/** Unix seconds when the Item became Removed; absent while the provider has it. */
	removedAt?: number;
	/** Series only; absent when unknown. */
	seriesStatus?: 'returning' | 'ended';
	/** Series only: the first episode airing today or later. */
	nextEpisode?: Release;
}

/** One entry of GET /api/settings (settings.Setting). Secrets never carry a value; `set` says whether one exists. */
export interface Setting {
	key: string;
	value?: string;
	secret: boolean;
	set: boolean;
	locked: boolean;
	source: 'default' | 'database' | 'env';
	env: string;
}

/** POST /api/settings/oidc: open `url` to run the test login; the OIDC settings are saved once it succeeds. */
export interface OIDCTest {
	url: string;
}

/**
 * One Release in GET /api/calendar/month?month=YYYY-MM, /year?year=YYYY and /agenda; each takes an optional `type` filter.
 * In month data, `precision: 'month'` marks a banner across the month.
 */
export interface CalendarEntry {
	itemId: number;
	mediaType: MediaType;
	name: string;
	/** Empty when the Item has no Releases and shows its Primary release date. */
	country: string;
	releaseType: '' | 'theatrical' | 'digital' | 'physical';
	/** Set for episodes. */
	season?: number;
	episode?: number;
	/** Local day as YYYY-MM-DD, empty for TBA. */
	date: string;
	precision: DatePrecision;
}

/** GET /api/calendar/agenda: upcoming day and month precision entries, then the Later group (quarter, year, TBA). */
export interface Agenda {
	entries: CalendarEntry[];
	later: CalendarEntry[];
}

/**
 * POST /api/feed creates the user's Feed URL and revokes any earlier one. The URL is only returned here;
 * append `?type=movie|series|game` to filter it. GET /api/items/{id}/calendar.ics downloads one Item's events.
 */
export interface Feed {
	url: string;
}
