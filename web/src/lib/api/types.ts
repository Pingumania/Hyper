// Mirrors the Go response structs in internal/httpapi.

/** GET /api/me; PATCH /api/me {"username": "ada"} renames the user. */
export interface Me {
	username: string;
	role: 'user' | 'admin';
	/** Two-letter country code; PATCH /api/me {"region": "DE"} changes it. */
	region: string;
	/** Language code like en or pt-BR, the instance default unless overridden; PATCH /api/me {"language": "de"} changes it. */
	language: string;
	/** IANA time zone like Europe/Berlin, empty until set (then the instance time zone applies); PATCH /api/me {"timeZone": "Europe/Berlin"} changes it. */
	timeZone: string;
	/** True once the user created a Feed URL with POST /api/feed. */
	hasFeed: boolean;
	/** False for a user who only logs in through OIDC. */
	hasPassword: boolean;
	/** Whether PUT /api/me/password {"current"?, "new"} must carry the current password. */
	needsPassword: boolean;
	/** URL of the user's picture, empty without one; PUT /api/me/picture {"jpeg": base64} replaces it, DELETE removes it. */
	picture: string;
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

/** GET /api/filters?scope=library|discover (optional type=movie|series|game): names a list can be narrowed to, most used first. */
export interface Filters {
	platforms: string[];
	genres: string[];
}

/**
 * An Item in GET /api/search?q= (array; optional scope=everywhere|library|collection with collection={id}, type=movie|series|game, repeatable platform= and genre= names, and local=1 to skip providers) and in Page<ItemSummary> from GET /api/library and GET /api/collections/{id}/items,
 * which take ?list=upcoming|released, type, platform and genre. GET /api/filters?scope=library|discover answers the names as Filters. Dates are YYYY-MM-DD strings: never pass them to `new Date()`. */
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
	/** Set on Library pages for an Item its provider no longer has. */
	removed?: boolean;
}

/** Movie Releases carry country and releaseType; game Releases carry platform and IGDB region, every region listed; episodes carry season (0 = specials) and episode. */
export interface Release {
	country?: string;
	releaseType?: 'theatrical' | 'digital' | 'physical';
	platform?: string;
	region?: string;
	season?: number;
	episode?: number;
	/** Episodes only: the provider's name in the instance Language, never translated. */
	name?: string;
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

/** GET /api/items/{id}. Empty fields are absent. */
export interface ItemDetail extends ItemSummary {
	/** Set only when it differs from `name`. */
	originalName?: string;
	summary?: string;
	tagline?: string;
	/** In the user's Language, else the instance Language. */
	genres?: string[];
	keywords?: string[];
	details?: Details;
	releases: Release[];
	related?: RelatedItem[];
	/** Provider the data comes from, e.g. `tmdb`. */
	source: string;
	/** Unix seconds of the last provider fetch. */
	refreshedAt?: number;
	/** Unix seconds when the Item became Removed; absent while the provider has it. */
	removedAt?: number;
	/** Series only; absent when unknown. */
	seriesStatus?: 'returning' | 'ended';
	/** Series only: the first episode airing today or later. */
	nextEpisode?: Release;
	/** Ids of the user's Collections that hold the Item. */
	collections: number[];
}

export type Relation = 'franchise' | 'sequel' | 'prequel' | 'dlc' | 'expansion' | 'remake' | 'remaster' | 'port' | 'similar';

/** A related Item; its `id` opens its own detail page. */
export interface RelatedItem extends ItemSummary {
	relation: Relation;
}

/** An image served by Hyper's image route; `blurhash` is empty until the image is first loaded. */
export interface ImageRef {
	url: string;
	blurhash: string;
}

/** Display-only facts of an Item (httpapi.Details); empty fields are absent. Images are served by Hyper; video `url` is the video's own link. */
export interface Details {
	/** Minutes: movie length or series episode length. */
	runtime?: number;
	/** Seconds. */
	timeToBeat?: { hastily?: number; normally?: number; completely?: number };
	themes?: string[];
	/** `system` is a country code for movies and series, a rating board such as PEGI for games. */
	ageRatings?: { system: string; rating: string }[];
	gameModes?: string[];
	perspectives?: string[];
	multiplayer?: {
		platform?: string;
		onlineMax?: number;
		offlineMax?: number;
		onlineCoopMax?: number;
		offlineCoopMax?: number;
		onlineCoop?: boolean;
		offlineCoop?: boolean;
		lanCoop?: boolean;
		splitscreen?: boolean;
		dropIn?: boolean;
	}[];
	languages?: string[];
	engines?: string[];
	/** `role` is the character for cast, the job for crew. */
	cast?: { name: string; role?: string; image?: ImageRef }[];
	crew?: { name: string; role?: string }[];
	creators?: string[];
	developers?: string[];
	publishers?: string[];
	studios?: string[];
	networks?: string[];
	videos?: { name: string; type?: string; url: string; thumbnail?: ImageRef }[];
	screenshots?: ImageRef[];
	artwork?: ImageRef[];
	/** `score` is 0 to 100. */
	ratings?: { source: string; score: number; count?: number }[];
	links?: { name: string; url: string }[];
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

/** GET /api/maintenance, also returned by POST /api/maintenance/{action} (httpapi.Maintenance). Times are unix seconds; 0 means never. */
export interface Maintenance {
	tracked: number;
	syncedAt: number;
	/** Tracked Items still waiting for their sync. */
	libraryDue: number;
	discoverDue: boolean;
	imageBytes: number;
	/** Items nobody tracks, no Discover list holds and no such Item relates to. */
	leftovers: number;
	leftoversDue: boolean;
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
	/** Set for games: the Release picked per platform for the user's Region. */
	platform?: string;
	region?: string;
	/** Set for episodes. */
	season?: number;
	episode?: number;
	/** Local day as YYYY-MM-DD, empty for TBA. */
	date: string;
	precision: DatePrecision;
	/** Image route URL (/images/...) of the Item's cover, empty when it has none. */
	cover: string;
	/** BlurHash of the cover, empty until the cover is first loaded. */
	coverBlurhash: string;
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
