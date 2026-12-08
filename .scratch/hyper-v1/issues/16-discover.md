# 16: Discover lists

**What to build:** A user can browse upcoming, popular and trending Items per media type, served instantly from the local database.

**Blocked by:** 08 Series and episodes, 10 Games via IGDB

**Status:** ready-for-agent

- [ ] Upcoming, popular and trending lists per media type, refreshed by the worker every 6 hours
- [ ] List entries are shallow Items
- [ ] Untracked Items get no background sync, refresh on open when older than 24 hours, and are purged after 90 days without a view
