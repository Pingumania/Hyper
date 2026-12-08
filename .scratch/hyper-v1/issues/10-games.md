# 10: Games via IGDB

**What to build:** A user can search, open and Track a game; each platform shows the Release for their Region.

**Blocked by:** 05 Movies: search, detail and Track

**Status:** ready-for-agent

- [ ] IGDB adapter behind the `Provider` interface, with Twitch OAuth and a rate limiter (at most 4 requests per second)
- [ ] Game Releases keyed by (Item, platform, IGDB region)
- [ ] Dates built from IGDB `y`/`m`/`d`; Date precision mapped from `date_format` values taken from the fixtures
- [ ] Static country-to-IGDB-region table; per platform the Release for the user's mapped region, else worldwide, else earliest
- [ ] Primary release date for games: earliest Release on any platform
- [ ] Decide from the recorded `status` values whether early-access or cancelled Releases count, and record the decision
- [ ] Adapter tests replay recorded fixtures
