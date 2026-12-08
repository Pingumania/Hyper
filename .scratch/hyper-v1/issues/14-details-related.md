# 14: Item details and related Items

**What to build:** The detail API returns everything the detail page shows, per media type, with related and similar Items as linkable shallow Items.

**Blocked by:** 08 Series and episodes, 10 Games via IGDB

**Status:** ready-for-agent

- [ ] Display-only data stored as one details document per Item and Language (ADR 0003), in Hyper's own shape
- [ ] Covers summary, tagline, genres, themes, keywords, runtime / episode length / time to beat, age ratings, game modes, perspectives, multiplayer, languages, engine, cast, crew, creators, developers, publishers, studios, networks, videos, screenshots, artwork, ratings, external links, source and last refresh time
- [ ] Related Items (franchise, sequels, prequels, DLCs, expansions, remakes, remasters, ports, similar) are stored as shallow Items and returned with their IDs
- [ ] Empty fields are omitted from the response
