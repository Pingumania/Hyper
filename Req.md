# Hyper - self-hosted release-date tracker (working name)

## Goal
Track release dates of movies, series and games. No watch/play progress.
Anime is a TMDB movie or series.
Terms: see GLOSSARY.md.
Must be fast and feel fast.

## Stack
- Go (stdlib net/http), SQLite (WAL, FTS5, modernc.org/sqlite), sqlc, goose
- SvelteKit (adapter-static SPA, Svelte 5, TS), TanStack Query + Virtual, Tailwind
- Single binary (frontend embedded), Docker image, /data volume

## Auth
- Generic OIDC login (coreos/go-oidc, x/oauth2, PKCE, state, nonce)
- Optional local admin login (argon2id)
- Sessions: own implementation, random token in cookie, SHA-256 hash in SQLite
  sessions table, HttpOnly/Secure/SameSite=Lax, expired rows cleaned by worker
- Roles admin/user, auto-create user on first login, optional allowed group
- Admin: manage users (list, change role, disable, delete), force refresh of an Item,
  edit instance settings. Deleting a user deletes their Library, Collections, Feed token
- Saving OIDC settings: fetch discovery document, then require a successful test
  login before the new settings replace the old ones
- Break-glass: `hyper admin reset-oidc` clears stored OIDC settings and prints a
  one-time local admin login link (works even if local admin login is disabled)

## Settings (ADR 0001)
- Env-only: listen address, data directory, public base URL, local admin bootstrap
- Everything else in SQLite, editable in admin UI: OIDC (issuer, client ID/secret),
  allowed group, default Region, default Language, sync intervals, Removed grace
  period, TMDB/IGDB keys
- Env overrides per field; overridden fields read-only in UI ("set by environment")
- Secrets (OIDC client secret, provider keys) write-only in UI, never shown again

## Data
- Providers: TMDB (movies/series), IGDB (games, Twitch OAuth, ≤4 req/s)
- Provider data shared by all users; Library, Collections, Feed per user
- Shallow Items (from search, Discover, related): name, cover, year, media type,
  Primary release date only. Full fetch on first open or track
- Tracked Items: stored permanently, images pinned in image cache
- Untracked Items: no background sync; refreshed on open if older than 24 h;
  purged after 90 days without a view
- Discover lists: upcoming, popular, trending per media type; refreshed by worker
  every 6 h; entries are shallow Items
- Releases: movie per country + release type, game per platform, series per episode;
  key: movie (Item, country, type), game (Item, platform, IGDB region), episode
  (Item, season, episode); Feed UIDs derive from this key; each with Date precision
  (day/month/quarter/year/TBA); all dates, no times
- Movie release types: theatrical (TMDB limited + theatrical), digital, physical;
  only the earliest date per (country, type) counts
- Games: per platform, the Release for the IGDB region mapped from the user's Region
  (static country-to-region table in the IGDB adapter), else worldwide, else earliest
- Release dropped by provider: deleted and recorded as a Date change to no date
- Date history table: record every Date change (date or precision) after a Release
  is first seen; first appearance is not a change; kept as long as the Item exists
- Primary release date: earliest Release in user's Region, else earliest anywhere;
  games: earliest on any platform
- Background sync tiers (instance settings): daily = Release within 90 days or
  returning series; weekly = later or imprecise dates; monthly = Released movies and
  games, ended series
- Series sync: re-fetch only unfinished seasons plus series summary; finished
  seasons on the monthly tier
- Removed Items (ADR 0002): Item counts as gone after 404 on 3 syncs over >=3 days
  (timeouts/5xx never count). Removed Item leaves calendar and Feed at once, shows a
  banner and appears in Changes; purged with Releases, history, images, Collection
  memberships after grace period (default 30 days). Untracked Items purged at once
- Language: instance default, per-user override. Only text (name, summary, tagline,
  genres, keywords) stored per language, only for languages in use; unused
  languages dropped at next sync. Missing text: instance language, then original
  language, and retried at next sync
- Per-user: Region and Language
- Per-user Time zone: detected from the browser on login, stored, editable. Decides
  "today" (Released, countdown, Upcoming) and Local day, in UI and Feed alike.
  Server jobs without a user use the instance time zone (`TZ` env, default UTC)
- Episode Local day: stored Release date stays TMDB's day; Local day is computed on
  read from the Air time converted to the user's Time zone. Movies and games are not
  shifted. Date changes compare TMDB days only
- Air time table (Go data in the TMDB adapter package), modeled on TheTVDB's air time
  rules (https://support.thetvdb.com/kb/faq.php?id=29):
  - networks: TMDB network ID -> (time zone, release time); seed: Netflix, Disney+,
    HBO Max, Paramount+, AMC+, ALLBLK, BET+, Peacock 03:00 America/New_York; Hulu,
    Apple TV+ 00:00 America/New_York; Prime Video 00:00 UTC
  - countries: origin country -> (time zone of capital or most populous city,
    assumed broadcast time), e.g. US America/New_York 21:00, GB Europe/London 21:00,
    JP Asia/Tokyo 23:00
  - lookup: first network, then first origin country, else no shift
  - each entry is checked against recorded real TMDB dates before it ships;
    unverifiable entries stay out
- Pages read from SQLite only; providers called by background worker,
  except first-time lookups and search (short timeout, result saved immediately)

## Caching
- SQLite is the cache (survives restarts); tune mmap_size/cache_size
- Optional in-memory LRU only if profiling shows a need
- singleflight to dedupe concurrent provider calls
- Images: browser never contacts providers; all images via `/img/...`, cached on
  disk on first request; tracked Items' images pinned; others LRU-evicted above a
  size cap (instance setting, default 2 GB)
- Images and hashed assets: Cache-Control immutable; API: ETag/304
- Browser: TanStack Query + service worker

## UX
- Optimistic updates, prefetch on hover, virtualized lists, BlurHash placeholders
- Dark theme, show each piece of info once, no clutter

## Features
- Track movies, series and games (whole Items only), and follow their release dates
- Organize tracked Items into private Collections; adding to a Collection tracks the
  Item; untracking (after confirm) removes it from all Collections
- Library views: Upcoming and Released; Items stay tracked until untracked
- Changes view: Date changes and Removed Items in your Library from the last 30 days,
  newest first, grouped by Item and day (expandable). Only changes you would see:
  Region movie Releases (or fallback), all game platforms, all episodes

### Calendar
- Subscribe to your Releases from any calendar app: one Feed per user (iCal/ICS),
  secret token URL (hash stored, regenerable), optional `?type=` media type filter
- Feed holds day-precision Releases only, as all-day events
- Every episode of a tracked series is its own entry; movies show Region Releases
  (fallback: earliest anywhere)
- Month and year views
- Agenda view: a simple chronological list of upcoming Releases, ending with a
  "Later" group for quarter/year/TBA
- Month view: month-precision Releases as a banner across the month
- Filter by media type (movies, series, games)

### Search
- Instant suggestions as you type: local FTS5 prefix matches at once; in
  "everywhere" scope provider results follow after a 300 ms debounce
- Ranking: Library Items, then exact match, then prefix match, then provider popularity
- Search scopes: everywhere, Library only, or a single Collection
- Scope defaults to the current page (Library, Collection, Discover)
- Filter results by media type only
- Local scopes search only the local database; "everywhere" adds provider results
- Local search matches names in any stored language and the original name;
  results shown in the user's Language; providers queried in the user's Language

### Discover
- Provider lists only
- Browse global lists of upcoming Releases
- Browse popular and trending Items

### Item detail page
Show as much provider data as available, grouped into sections.
Hide empty fields and sections. Show each piece of info once.

- Detail page: (large backdrop header with countdown and actions,
  main content column, facts sidebar with links); sections adapt per media type

Header (always visible)
- Cover, backdrop, name, original name, year, media type
- Countdown or "Released", Primary release date; series: countdown to next episode,
  else status (returning, ended)
- Actions: track, add to Collection, add to calendar
- Removed Items: "Removed at provider" banner

Release
- All release dates: per platform (games), per country and release type
  (theatrical incl. limited, digital, physical) for movies, per episode for series
- Date precision (exact day, month, quarter, year, TBA)
- Date history (every change, with old and new date)
- Series: status (returning, ended), next episode, seasons and episodes with air dates

About
- Summary, storyline/tagline, genres, themes, keywords
- Runtime (movies), episode length (series), time to beat (games)
- Age ratings
- Games: game modes, player perspectives, multiplayer, languages, engine

People and companies
- Cast and crew (movies, series), creators
- Developers, publishers (games), studios and networks

Media
- Trailers and videos, screenshots, artwork

Related
- Franchise or series, sequels and prequels
- DLCs, expansions, remakes, remasters, ports (games)
- Similar Items

Links and ratings
- Provider ratings (TMDB, IGDB aggregated)
- External links: IMDb, official site, Steam, store pages, where to watch
- Source and last refresh time
## Architecture
- Layout: `cmd/hyper`; `internal/` with `provider/tmdb`, `provider/igdb`, `catalog`
  (Items, Releases, Date changes), `library` (Library, Collections), `syncer`,
  `feed`, `ical`, `auth`, `settings`, `httpapi`; `web/` (SvelteKit, `embed.FS`)
- `internal/ical`: move `ryot-calendar-sync/internal/ical` here when that tool is
  dropped (Hyper's Feed replaces it)
- Provider seam: one `Provider` interface (`Search`, `Fetch`, `List`) returning
  Hyper's normalized types; only adapters know provider JSON
- Storage (ADR 0003): columns for queried data; display-only data in one JSON
  details document per Item and language
- Worker: in-process; polls `items.next_sync_at`; per-provider rate limiter (IGDB
  <=4 req/s); small goroutine pool; `singleflight` shared with first-time lookups
- API: internal JSON API under `/api`, unversioned, SPA only, session cookie only;
  mutating calls require `Content-Type: application/json`; Feed and images outside
  `/api`
- TS types: hand-written in `web/src/lib/api/types.ts` (switch to `tygo` if they drift)
- Migrations: goose, embedded, run at startup; `VACUUM INTO /data/backup-<version>.db`
  before pending migrations; keep the last 3 backups
- Provider fixtures: record real TMDB/IGDB responses before writing adapters;
  undocumented values (IGDB `date_format`, `status`, `release_region`; TMDB series
  `status`) are mapped from these
- Tests: real SQLite in a temp file with migrations, fake `Provider`, `httptest`

### Schema
```
items            id, provider, provider_id, media_type, depth (shallow|full),
                 state (active|removed), removed_at, original_name, original_lang,
                 series_status, next_sync_at, synced_at, last_viewed_at,
                 miss_count, first_miss_at          UNIQUE(provider, provider_id)
item_texts       item_id, lang, name, summary, tagline       PK(item_id, lang)
item_details     item_id, lang, json                          PK(item_id, lang)
item_search      FTS5(item_id, name)  -- one row per stored name, incl. original
platforms        id, provider_platform_id, name
releases         id, item_id, country, release_type, platform_id, season, episode,
                 date, precision      UNIQUE(item_id, country, release_type,
                                             platform_id, season, episode)
date_changes     id, release_id, old_date, old_precision,
                 new_date NULL, new_precision NULL, changed_at
users            id, oidc_sub, username, password_hash, role, disabled, region,
                 lang, feed_token_hash
sessions         token_hash, user_id, expires_at
library_items    user_id, item_id, added_at
collections      id, user_id, name
collection_items collection_id, item_id
discover_entries list (upcoming|popular|trending), media_type, position, item_id,
                 expires_at
images           path, item_id, bytes, pinned, last_used_at
settings         key, value
```
Primary release date is computed in queries from `releases` and the user's Region,
not stored. Genres live in `item_details`.
