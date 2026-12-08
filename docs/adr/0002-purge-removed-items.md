# Items the provider no longer has are purged after a grace period

When TMDB or IGDB no longer has an Item (404 on 3 syncs over at least 3 days; timeouts and 5xx never count), the Item becomes Removed: it leaves the calendar and Feed, shows a banner, and appears in the Changes view of every user who tracks it. After a grace period (default 30 days, an instance setting) it is purged with its Releases, Date history, cached images and Collection memberships. Items nobody tracks are purged at once. We want the local data to return to a clean state that matches the providers, while giving users time to find a replacement.

## Considered Options

- **Keep and flag forever** (Sonarr/Radarr: health warning, the user must fix or delete): rejected because stale entries pile up and never return to a clean state.
- **Delete silently on the first 404**: rejected because one provider glitch would wipe Items from users' Libraries without warning.
