# Queried data in columns, display-only data in JSON details

The detail page shows dozens of provider fields (cast, crew, themes, keywords, engines, perspectives, videos, links, age ratings) that Hyper never filters, sorts or computes with. We store only queried data in real columns (Items, names, media type, Releases, platforms, genres, series status) and put everything display-only into JSON written by the provider adapter and served nearly as-is. Normalizing every field would add about 15 tables, sqlc queries and migrations, each needing changes whenever TMDB or IGDB add a field, with no query benefit.

Display-only data is split by whether it depends on Language:

- Language-neutral details (runtime, people, companies, ratings, media, links) live once per Item in `items.details`.
- Translated text (name, summary, tagline, keywords) lives per Item and Language in `item_texts`; keywords are a JSON array there. Genres can be filtered by, so they have rows of their own per Item and Language in `item_genres`.
- Episode names live once per episode in `releases.name`, in the instance Language and untranslated, so a long series adds no rows per Language.

## Consequences

- SQL cannot index inside the details JSON. A field that becomes filterable, as genres did, must be promoted to columns with a migration.
- The details JSON shape is Hyper's own, not raw provider JSON, so the frontend never sees provider differences.
- Each Language in use adds only its text, so cast, ratings and media are stored once however many Languages users pick.
