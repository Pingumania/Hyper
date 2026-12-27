# Hyper

Self-hosted tracker for movie, series and game release dates. Fast, dark, uncluttered. No watch or play progress.

## Features

- **Library:** track Items; see what is Upcoming and Released.
- **Collections:** private groups of tracked Items.
- **Calendar:** month, year and agenda views.
- **Feed:** your Releases in any calendar app.
- **Changes:** dates that moved and Items that were removed, last 30 days.
- **Search:** instant, in your Library, a Collection or everywhere.
- **Discover:** upcoming, popular and trending.
- **Item page:** every release date, plus everything the provider knows.
- **Users:** OIDC login, admin and user roles, own picture, username, password, Region, Language and Time zone.

## How it works

- Movies and series come from TMDB, games from IGDB.
- A background worker syncs to SQLite. Pages only read SQLite, so they are fast.
- Images are cached on the server. Browsers never contact the providers.
- One Go binary with a SvelteKit frontend inside, shipped as a Docker image.

## More

- [Terms](GLOSSARY.md)
- [Decisions](docs/adr/)
- [Design](docs/design.md)
