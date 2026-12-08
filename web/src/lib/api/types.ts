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

/** Movie Releases carry country and releaseType; game Releases carry platform and IGDB region, one per platform for the user's Region. */
export interface Release {
	country?: string;
	releaseType?: 'theatrical' | 'digital' | 'physical';
	platform?: string;
	region?: string;
	/** Empty for TBA. */
	date: string;
	precision: DatePrecision;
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
