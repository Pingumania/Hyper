# 07: Sync worker and Changes

**What to build:** Tracked Items stay fresh in the background, every Date change is recorded, and a user can see recent Date changes for their Library.

**Blocked by:** 05 Movies: search, detail and Track

**Status:** ready-for-agent

- [ ] In-process worker that polls Items whose next sync time has passed; exposes "run due work once" for tests
- [ ] Sync tiers from settings: daily (Release within 90 days or returning series), weekly (later or imprecise), monthly (Released movies and games, ended series)
- [ ] A Date change is recorded when a Release's date or Date precision changes after first being seen; first appearance is not a change
- [ ] A Release the provider drops is deleted and recorded as a Date change to no date
- [ ] Date history kept as long as the Item exists and returned per Release
- [ ] Changes API: last 30 days, newest first, grouped by Item and day, only changes the user would see (Region movie Releases or fallback, all game platforms, all episodes)
- [ ] Admins can force a refresh of an Item
- [ ] Expired sessions are deleted by the worker
