# 08: Series and episodes

**What to build:** A user can search, open and Track a series; every episode is a Release, and the series shows its next episode or its status.

**Blocked by:** 07 Sync worker and Changes

**Status:** ready-for-agent

- [ ] TMDB series adapter: series, seasons, episodes; episode Releases keyed by (Item, season, episode)
- [ ] Series detail returns status, next episode and seasons with episode air dates
- [ ] A series is never Released; it reports its next episode or its status
- [ ] Later syncs re-fetch only unfinished seasons plus the series summary; finished seasons refresh on the monthly tier
- [ ] Episodes appear in calendar data and the Feed
- [ ] Adapter tests replay recorded fixtures
