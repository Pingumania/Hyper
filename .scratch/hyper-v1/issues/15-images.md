# 15: Image proxy and cache

**What to build:** All images reach the browser through Hyper, are cached on disk, and stay within a size cap.

**Blocked by:** 07 Sync worker and Changes

**Status:** ready-for-agent

- [ ] Image route fetches from the provider on first request and caches on disk
- [ ] Images of tracked Items are pinned
- [ ] Worker evicts unpinned images least-recently-used when the cache exceeds the cap from settings
- [ ] Responses carry immutable cache headers
- [ ] A BlurHash is computed and returned with image references
