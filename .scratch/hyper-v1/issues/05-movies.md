# 05: Movies: search, detail and Track

**What to build:** A user can search everywhere for a movie, open it, see its Releases and Primary release date for their Region, and Track it into their Library. This introduces the `Provider` interface, the TMDB movie adapter and the catalog.

**Blocked by:** 03 Record provider fixtures, 04 Instance settings API

**Status:** ready-for-agent

- [ ] `Provider` interface (`Search`, `Fetch`, `List`) returning Hyper's normalized types; only the adapter knows TMDB JSON; adding a provider needs one package plus one registration line
- [ ] Search results are stored as shallow Items; opening or tracking an Item does a full fetch (with `singleflight` and a short timeout)
- [ ] Movie Releases keyed by (Item, country, Release type); theatrical includes limited; only the earliest date per (country, type) counts; premiere and TV entries are ignored
- [ ] Release dates stored as `YYYY-MM-DD` with Date precision, built from the provider's day field without time-zone conversion
- [ ] Primary release date: earliest Release in the user's Region, else earliest anywhere; computed in queries
- [ ] Users have a Region (default from settings) they can change through the API
- [ ] Track and untrack through the API; the Item appears in the user's Library
- [ ] Adapter tests replay recorded fixtures; app tests use a fake Provider
