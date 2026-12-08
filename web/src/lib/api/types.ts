// Mirrors the Go response structs in internal/httpapi.

/** GET /api/me */
export interface Me {
	username: string;
	role: 'user' | 'admin';
	/** Two-letter country code; PATCH /api/me {"region": "DE"} changes it. */
	region: string;
}

export type MediaType = 'movie' | 'series' | 'game';
export type DatePrecision = 'day' | 'month' | 'quarter' | 'year' | 'tba';

/** An Item in GET /api/search and GET /api/library. Dates are YYYY-MM-DD strings: never pass them to `new Date()`. */
export interface ItemSummary {
	id: number;
	mediaType: MediaType;
	name: string;
	cover: string;
	/** Empty when no date is known. */
	primaryReleaseDate: string;
	primaryReleasePrecision: DatePrecision;
	tracked: boolean;
}

export interface Release {
	country: string;
	releaseType: 'theatrical' | 'digital' | 'physical';
	date: string;
	precision: DatePrecision;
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
}

/** One Item's Date changes on one day; GET /api/changes returns the last 30 days, newest first. */
export interface ChangeGroup {
	itemId: number;
	mediaType: MediaType;
	name: string;
	cover: string;
	/** YYYY-MM-DD */
	day: string;
	changes: Change[];
}

/** GET /api/items/{id} */
export interface ItemDetail extends ItemSummary {
	summary: string;
	tagline: string;
	details: { genres?: string[]; runtime?: number };
	releases: Release[];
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
