// Mirrors the Go response structs in internal/httpapi.

/** GET /api/me */
export interface Me {
	username: string;
	role: 'user' | 'admin';
}
