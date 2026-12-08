# 13: Languages

**What to build:** A user sees Item text in their Language, and the instance only fetches Languages someone uses.

**Blocked by:** 07 Sync worker and Changes

**Status:** ready-for-agent

- [ ] Instance default Language with per-user override through the API
- [ ] Name, summary, tagline, genres and keywords stored per Language; dates, Releases, images, people and ratings stored once
- [ ] Only Languages in use are fetched and synced; unused Languages are dropped at the next sync
- [ ] Missing text falls back to the instance Language, then the original language, and is retried at the next sync
- [ ] Providers are queried in the user's Language for "everywhere" search
