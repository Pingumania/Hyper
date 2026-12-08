// Mirrors the Go response structs in internal/httpapi.

/** GET /api/me */
export interface Me {
	username: string;
	role: 'user' | 'admin';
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
