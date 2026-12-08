# 17: Removed Items

**What to build:** An Item the provider no longer has is detected safely, flagged to its trackers, and purged after a grace period (ADR 0002).

**Blocked by:** 07 Sync worker and Changes

**Status:** ready-for-agent

- [ ] An Item becomes Removed after a 404 on 3 syncs spread over at least 3 days; timeouts and 5xx never count
- [ ] A Removed Item's Releases leave calendar data and the Feed immediately
- [ ] Removed Items are flagged in the detail API and listed in Changes for every user who tracks them
- [ ] After the grace period the Item, its Releases, Date history, images and Collection memberships are purged
- [ ] Removed Items nobody tracks are purged immediately
