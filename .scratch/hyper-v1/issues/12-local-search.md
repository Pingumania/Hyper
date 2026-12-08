# 12: Local search

**What to build:** A user gets instant results from the local database, scoped to everywhere, their Library or one Collection, ranked the way they expect.

**Blocked by:** 11 Library and Collections API

**Status:** ready-for-agent

- [ ] FTS5 index over every stored name of an Item, including the original name
- [ ] Scopes: everywhere, Library, single Collection; local scopes search only the local database
- [ ] Ranking: Library Items, then exact match, then prefix match, then provider popularity
- [ ] "Everywhere" merges provider results after local results
- [ ] Media type filter
- [ ] Results returned in the user's Language
