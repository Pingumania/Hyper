/** Whether the service worker serves url from its cache: only this build's hashed assets, so API, Feed and image responses always reach the server. */
export function isCachedAsset(url: URL, origin: string, assets: Set<string>): boolean {
	return url.origin === origin && url.pathname.startsWith('/_app/immutable/') && assets.has(url.pathname);
}
