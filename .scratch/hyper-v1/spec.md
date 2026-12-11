# Spec: Hyper v1

Status: ready-for-agent

## Problem Statement

I follow movies, series and games across several sites and apps, and I lose track of when things actually come out. Release dates move, get announced vaguely ("Q3 2027", "TBA"), differ per country and platform, and episode dates from metadata sites are often a day off for where I live. Existing self-hosted tools either track watch progress I don't want, keep stale entries forever, or show episode dates in the wrong time zone. I want one fast, self-hosted place that only tracks release dates, shows them correctly for me, tells me when they change, and feeds them into the calendar app I already use.

## Solution

Hyper is a self-hosted, multi-user web app shipped as a single binary and Docker image. Users log in through OIDC (or a local admin login), search TMDB and IGDB, and Track Items into their Library and private Collections. Hyper keeps every Release of a tracked Item fresh in the background, records every Date change, and shows Releases in month, year and agenda calendar views, a Changes view, and a private Feed any calendar app can subscribe to. Dates are shown in each user's Region, Language and Time zone; episode dates are shifted to the user's Local day using an Air time table. Pages read only from the local database, so everything feels instant. Admins manage users and edit instance settings, including OIDC and provider keys, from the UI.

Terms follow `GLOSSARY.md`. Decisions follow ADR 0001 (settings), ADR 0002 (Removed Items) and ADR 0003 (columns plus JSON details).

## User Stories

### Login and accounts

1. As a user, I want to log in with my existing OIDC provider, so that I don't need another password.
2. As a user, I want my account created automatically on first login, so that I can start without an admin inviting me.
3. As an admin, I want to restrict login to members of one OIDC group, so that only my household or team can use the instance.
4. As an admin, I want an optional local admin login, so that I can set up the instance before OIDC exists.
5. As a user, I want my session to survive browser restarts until it expires, so that I don't log in every visit.
6. As a user, I want to log out and have my session invalidated on the server, so that a stolen cookie stops working.
7. As an admin, I want to see all users, change their role, disable them, or delete them, so that I control who uses the instance.
8. As an admin, I want deleting a user to delete their Library, Collections and Feed token, so that no personal data stays behind.
9. As a disabled user, I want to be refused login with a clear message, so that I know my access was revoked.

### Instance settings

10. As an admin, I want to edit OIDC issuer, client ID, client secret and allowed group in the UI, so that I can change identity providers without redeploying.
11. As an admin, I want saving new OIDC settings to require a successful discovery fetch and a test login first, so that a typo cannot lock everyone out.
12. As an admin, I want a `reset-oidc` command I can run in the container that clears stored OIDC settings and prints a one-time local admin login link, so that I can recover from a broken OIDC setup.
13. As an admin, I want to enter TMDB and IGDB keys in the UI, so that I can configure providers without touching env files.
14. As an admin, I want secrets to be write-only in the UI, so that nobody can read them back from the browser.
15. As an admin, I want any setting I set in env to show read-only with a "set by environment" note, so that I know why I cannot change it in the UI.
16. As an admin, I want to set the default Region, default Language, sync tier intervals, the Removed grace period and the image cache size cap, so that the instance fits my users.

### User preferences

17. As a user, I want to pick my Region, so that movie dates show my country's Releases.
18. As a user, I want to override the instance Language, so that Item names and summaries appear in my language.
19. As a user, I want my Time zone detected from my browser on login and editable in settings, so that "today" and episode days are correct where I live.

### Searching

20. As a user, I want instant suggestions as I type, so that I find Items without pressing enter.
21. As a user, I want to search everywhere, only my Library, or a single Collection, so that I can narrow results.
22. As a user, I want the search scope to default to the page I'm on, so that searching from a Collection searches that Collection.
23. As a user, I want local results instantly and provider results shortly after when searching everywhere, so that typing stays fast.
24. As a user, I want my Library Items ranked first, then exact matches, then prefix matches, then popular titles, so that the result I mean is on top.
25. As a user, I want to find an Item by any of its stored names or its original name, so that I can search with whatever name I remember.
26. As a user, I want to filter results by media type, so that I can look for only games, movies or series.
27. As a user, I want results shown in my Language, so that names are familiar.

### Item detail page

28. As a user, I want a detail page with a large backdrop header showing cover, name, original name, year, media type, Primary release date and a countdown or "Released", so that the key facts are visible at once.
29. As a user, I want a series header to count down to the next episode, or show its status when none is known, so that I know what's next for a show.
30. As a user, I want to Track, add to a Collection, and add to calendar from the header, so that the main actions are one click away.
31. As a user, I want to see every Release: per country and Release type for movies, per platform and region for games, per episode for series, so that I can see all dates, not only mine.
32. As a user, I want each Release shown with its Date precision, so that "March 2027" is never presented as an exact day.
33. As a user, I want the Date history of each Release with old and new values, so that I can see how often it slipped.
34. As a user, I want seasons and episodes with their air dates for series, so that I can see a season's schedule.
35. As a user, I want summary, tagline, genres, themes, keywords, runtime or episode length or time to beat, age ratings, and game modes, perspectives, multiplayer, languages and engine, so that I have the facts in one place.
36. As a user, I want cast, crew, creators, developers, publishers, studios and networks, so that I know who made it.
37. As a user, I want trailers, videos, screenshots and artwork, so that I can see what it looks like.
38. As a user, I want franchise, sequels, prequels, DLCs, expansions, remakes, remasters, ports and similar Items, linked to their own detail pages, so that I can explore related Items.
39. As a user, I want provider ratings, external links (IMDb, official site, Steam, stores, where to watch), and the data source with last refresh time, so that I can judge freshness and jump elsewhere.
40. As a user, I want empty fields and sections hidden and each fact shown once, so that the page stays clean.
41. As a user, I want the detail page of an Item I've never opened to load quickly on first visit, so that browsing doesn't stall.

### Library and Collections

42. As a user, I want to Track an Item, so that it appears in my Library and calendar.
43. As a user, I want tracking to happen instantly in the UI, so that the app feels fast.
44. As a user, I want to create, rename and delete private Collections, so that I can group Items my way.
45. As a user, I want adding an Item to a Collection to Track it automatically, so that I never have untracked Items in Collections.
46. As a user, I want untracking to ask for confirmation and then remove the Item from all my Collections, so that I don't lose Collection curation by accident.
47. As a user, I want my Library split into Upcoming and Released views, so that I can focus on what's coming.
48. As a user, I want Released Items to stay in my Library until I untrack them, so that nothing disappears on its own.
49. As a user, I want long lists to scroll smoothly, so that large Libraries stay usable.

### Calendar and Feed

50. As a user, I want month, year and agenda calendar views of my Library's Releases, so that I can plan ahead.
51. As a user, I want every episode of a tracked series as its own calendar entry, so that I see each air date.
52. As a user, I want movies shown with my Region's Releases, or the earliest anywhere if my Region has none, so that I see the date that matters to me.
53. As a user, I want month-precision Releases shown as a banner across their month, so that vague dates are visible without faking a day.
54. As a user, I want the agenda to end with a "Later" group for quarter, year and TBA Releases, so that I don't forget them.
55. As a user, I want to filter the calendar by media type, so that I can see only games, for example.
56. As a user, I want a private Feed URL I can subscribe to in any calendar app, so that Releases show up next to my appointments.
57. As a user, I want the Feed to contain only day-precision Releases as all-day events, so that my calendar isn't cluttered with guesses.
58. As a user, I want an optional media type filter on the Feed URL, so that I can subscribe to games and series separately.
59. As a user, I want to regenerate my Feed URL, so that I can revoke a leaked link.
60. As a user, I want a calendar entry to update in place when a date changes, so that my calendar app never shows duplicates.
61. As a user in Europe, I want a US prime-time episode shown on the day after its US air date, so that the date matches when I can actually watch it.
62. As a user, I want Netflix and other streaming drops shown on their correct local day, so that release-day plans are right.

### Changes

63. As a user, I want a Changes view of Date changes in my Library from the last 30 days, newest first, so that I notice delays.
64. As a user, I want changes grouped by Item and day and expandable, so that 20 shifted episode dates show as one line.
65. As a user, I want only changes I would see in Changes (my Region's movie Releases or the fallback, all game platforms, all episodes), so that foreign-country noise stays out.
66. As a user, I want a dropped Release shown as a change to "no date", so that a cancelled port doesn't vanish silently.
67. As a user, I want Removed Items in my Library listed in Changes, so that I can find a replacement before they are purged.

### Discover

68. As a user, I want upcoming, popular and trending lists per media type, so that I can find new things to Track.
69. As a user, I want Discover to load instantly, so that browsing feels fast.

### Removed Items

70. As a user, I want an Item the provider deleted to show a "Removed at provider" banner, so that I know why it stopped updating.
71. As a user, I want a Removed Item's Releases to leave my calendar and Feed at once, so that I don't plan around dead data.
72. As an admin, I want Removed Items purged after a grace period, so that the database returns to a clean state matching the providers.
73. As a user, I want a single provider hiccup to never remove an Item, so that my Library is safe from glitches.

### Freshness and admin tools

74. As a user, I want tracked Items with near Releases refreshed daily and others less often, so that dates are current without hammering providers.
75. As a user, I want an Item I open that is older than a day to refresh in the background, so that what I see is reasonably current.
76. As an admin, I want to force a refresh of an Item, so that I can pull a known correction now.
77. As an admin, I want untracked Items purged after 90 days without a view, so that the database doesn't grow forever.
78. As an admin, I want IGDB's rate limit respected automatically, so that the instance never gets blocked.

### Performance and operations

79. As a user, I want every page to read only from the local database, so that slow providers never slow the UI.
80. As a user, I want images and assets cached aggressively in my browser, so that revisits are instant.
81. As a user, I want images served by Hyper, so that my browser never contacts providers directly.
82. As an admin, I want the current covers of tracked Items kept and other images evicted when the cache passes its size cap, so that disk use stays bounded.
83. As an admin, I want one binary or Docker image with a single data volume, so that deployment is trivial.
84. As an admin, I want migrations to run automatically at startup with a backup taken first, keeping the last 3, so that upgrades are safe and reversible.
85. As an admin, I want the instance to survive restarts with all cached data intact, so that nothing is refetched after an update.

## Implementation Decisions

### Stack and shape

- Go with `net/http`, SQLite in WAL mode with FTS5 (`modernc.org/sqlite`), `sqlc` for queries, `goose` for embedded migrations.
- SvelteKit static SPA (Svelte 5, TypeScript), TanStack Query and Virtual, Tailwind, embedded into the binary. Service worker for asset caching.
- Single binary and Docker image; all state under one data volume.
- Dependencies: Go standard library first, then an established library; own code otherwise.

### Modules

- **provider/tmdb** and **provider/igdb**: adapters implementing one `Provider` interface (`Search`, `Fetch`, `List`) that returns Hyper's normalized Item, Release and details types. Only adapters know provider JSON. Adding a provider is one package plus one registration line.
- **catalog**: Items, Releases, Date changes, details, shallow and full depth, first-time lookups (with `singleflight` and a short timeout), Primary release date and Local day computation, Removed handling.
- **library**: Library, Collections, tracking rules.
- **syncer**: in-process worker. Polls Items whose next-sync time has passed, per-provider rate limiter, small goroutine pool. Exposes "run due work once" for tests. Also refreshes Discover, purges Removed and untracked Items, cleans expired sessions, evicts images.
- **feed** and **ical**: the per-user ICS Feed. `ical` is moved from the existing `ryot-calendar-sync` project when that tool is retired.
- **auth**: OIDC (PKCE, state, nonce), optional local admin login (argon2id), own sessions (random cookie token, SHA-256 hash stored, HttpOnly, Secure, SameSite=Lax), roles, allowed group, break-glass CLI.
- **settings**: SQLite-backed settings with per-field env override and write-only secrets (ADR 0001). Secrets never leave this module in logs, API responses or errors.
- **httpapi**: internal JSON API under `/api`, used only by the SPA, session cookie only, ETag/304 on reads. Mutating calls require `Content-Type: application/json`. Feed and image routes live outside `/api`.
- Front-end API types are hand-written in one TS types file and change in the same commit as the Go response structs.

### Data model

- Item identity: provider plus provider ID. Media types: movie, series, game; anime is a TMDB movie or series.
- Shallow Items (from search, Discover, related links) hold name, cover, year, media type and Primary release date. A full fetch happens on first open or on Track.
- Queried data lives in columns; Language-neutral display-only details live in one JSON document per Item (`items.details`), and translated text, genres and keywords included, lives per Item and Language in `item_texts` (ADR 0003).
- Text (name, summary, tagline, genres, keywords) is stored per Language, only for Languages in use; unused Languages are dropped at the next sync. Missing text falls back to the instance Language, then the original language, and is retried at the next sync.
- Release keys: movie (Item, country, Release type); game (Item, platform, IGDB region); episode (Item, season, episode). Feed event UIDs derive from these keys.
- Movie Release types: theatrical (TMDB limited plus theatrical), digital, physical. Only the earliest date per (country, type) counts.
- Games: per platform, the Release for the IGDB region mapped from the user's Region (static country-to-region table in the IGDB adapter), else worldwide, else earliest.
- Release dates are `YYYY-MM-DD` strings with a Date precision (day, month, quarter, year, TBA), compared as strings. Adapters build dates from provider day fields (TMDB date part; IGDB `y`/`m`/`d` plus `date_format`).
- Date changes are recorded when a Release's date or precision changes after it was first seen, including a dropped Release (change to no date). They are kept as long as the Item exists.
- Primary release date: earliest Release in the user's Region, else earliest anywhere; for games, earliest on any platform. Computed in queries, never stored.
- Schema (from the grilling session, tables and key columns):

```
items            id, provider, provider_id, media_type, depth (shallow|full),
                 state (active|removed), removed_at, original_name, original_lang,
                 series_status, next_sync_at, synced_at, last_viewed_at,
                 miss_count, first_miss_at          UNIQUE(provider, provider_id)
item_texts       item_id, lang, name, summary, tagline, genres, keywords
                                                             PK(item_id, lang)
item_search      FTS5(item_id, name)  -- one row per stored name, incl. original
platforms        id, provider_platform_id, name
releases         id, item_id, country, release_type, platform_id, region, season,
                 episode, date, precision
date_changes     id, release_id, old_date, old_precision,
                 new_date NULL, new_precision NULL, changed_at
users            id, oidc_sub, username, password_hash, role, disabled, region,
                 lang, time_zone, feed_token_hash
sessions         token_hash, user_id, expires_at
library_items    user_id, item_id, added_at
collections      id, user_id, name
collection_items collection_id, item_id
discover_entries list (upcoming|popular|trending), media_type, position, item_id,
                 expires_at
images           path, item_id, bytes, last_used_at
settings         key, value
```

### Time and Local day

- Each user has a stored Time zone, detected from the browser on login and editable. It decides "today" (Released, countdown, Upcoming) and Local day in the UI and Feed alike. Server jobs without a user use the instance time zone (`TZ`, default UTC).
- Episode Local day: the stored Release date stays TMDB's day. Local day is computed on read, in a single function, from the Air time converted to the user's Time zone. Movies and games use the provider day. Date changes compare provider days only.
- Air time table (Go data in the TMDB adapter, modeled on [TheTVDB's air time rules](https://support.thetvdb.com/kb/faq.php?id=29)): networks (TMDB network ID to time zone and release time; seeded with Netflix, Disney+, HBO Max, Paramount+, AMC+, ALLBLK, BET+, Peacock at 03:00 America/New_York; Hulu and Apple TV+ at 00:00 America/New_York; Prime Video at 00:00 UTC) and countries (origin country to the capital's or most populous city's time zone and an assumed broadcast time, e.g. US America/New_York 21:00, GB Europe/London 21:00, JP Asia/Tokyo 23:00). Lookup: first network, then first origin country, else unshifted. Each entry ships only after being checked against recorded real TMDB dates.

### Sync and freshness

- Tiers (instance settings): daily for Items with a Release within 90 days or returning series; weekly for later or imprecise dates; monthly for Released movies and games and ended series.
- Series sync re-fetches only unfinished seasons plus the series summary; finished seasons refresh on the monthly tier.
- Untracked Items get no background sync, refresh on open when older than 24 hours, and are purged after 90 days without a view.
- Discover lists refresh every 6 hours and store shallow Items.
- Providers are called only by the worker, except first-time lookups and "everywhere" search.

### Removed Items (ADR 0002)

- An Item is Removed after a 404 on 3 syncs spread over at least 3 days; timeouts and 5xx never count.
- A Removed Item leaves calendar and Feed immediately, shows a banner, and appears in Changes. It is purged with its Releases, Date history, images and Collection memberships after the grace period (default 30 days). Items nobody tracks are purged immediately.

### Feed

- One Feed per user, authenticated by a secret token in the URL (hash stored, regenerable), optional media type filter. Contains only day-precision Releases of the user's Library as all-day events on the user's Local day, with stable UIDs.

### Images

- All images are served through Hyper's image route, cached on disk on first request; the current cover of a tracked Item is pinned, every other image is evicted least-recently-used above the size cap (default 2 GB). Images and hashed assets get immutable cache headers; BlurHash placeholders for loading.

### Operations

- Settings split per ADR 0001: env-only for listen address, data directory, public base URL and local admin bootstrap; everything else in SQLite and editable in the UI.
- Migrations run at startup after a `VACUUM INTO` backup; the last 3 backups are kept.

## Testing Decisions

- A good test drives Hyper from the outside and asserts observable behaviour (HTTP responses, Feed contents, database-visible state through the API), never internal function calls or struct layouts.
- Primary seam: the whole app as one `http.Handler`, exercised with `httptest` against a real temp-file SQLite with all migrations applied. API, Feed, image route, login and settings are tested here.
- `Provider` seam: a fake Provider returning normalized types; nothing above the adapters sees provider HTTP.
- Clock seam: an injected `now` function, so "today", Released, sync tiers, the 3-day Removed rule, grace periods and the 30-day Changes window are deterministic.
- Worker seam: "run due work once", called directly by tests for sync, Removed detection, purges, Discover refresh and image eviction.
- Adapter tests: each adapter points at an `httptest` server replaying recorded real provider responses. These pin date and precision parsing, release type and region mapping, and the Air time table.
- Fixtures are recorded first, with real TMDB and IGDB keys, before adapters are written. Undocumented values (IGDB `date_format`, `status`, `release_region`; TMDB series `status`; TMDB `external_ids` and networks) are mapped from them.
- OIDC is tested with a fake issuer on `httptest` (discovery, token, JWKS).
- Every new query or adapter gets a test. No prior art exists in this repo; the sibling `ryot-calendar-sync` project's `ical` package is the only reusable code.

## Out of Scope

- Watch or play progress.
- Notifications of any kind; the Feed and the Changes view cover alerting.
- A public or versioned API and API tokens.
- Importing data from Ryot or other trackers.

## Further Notes

- Whether IGDB early-access or cancelled release statuses count as Releases is decided once real `status` values are recorded.
- Air time table entries that cannot be verified against real TMDB data stay out until verified.
- Provider date semantics are undocumented; adapter behaviour is defined by the recorded fixtures.
- If needed later: generate the TS types with `tygo` if they drift; tune SQLite `mmap_size` and `cache_size`; add an in-memory LRU only if profiling shows a need.
- Attribution required by provider terms (TMDB, IGDB) appears on the about page.
