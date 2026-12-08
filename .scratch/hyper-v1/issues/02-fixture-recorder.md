# 02: Provider fixture recorder script

**What to build:** A developer script that, given TMDB and IGDB credentials and a list of movies, series and games, records real provider responses as test fixtures, including everything whose values the provider docs leave undocumented.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [ ] Records TMDB movie details and release dates, series details, seasons, episodes, `external_ids` and networks for a configurable list
- [ ] Records IGDB games and release dates plus the full `date_formats`, `release_date_statuses` and `release_date_regions` lists
- [ ] Credentials come from env and never land in fixture files
- [ ] Fixtures are stored in a stable layout that adapter tests can replay through an `httptest` server
- [ ] Respects IGDB's rate limit (at most 4 requests per second)
- [ ] Default list covers at least: a movie with many countries and re-releases, a US network series, a streaming series (Netflix, Prime Video), an anime series, a game on several platforms and regions, and a game with an imprecise date
