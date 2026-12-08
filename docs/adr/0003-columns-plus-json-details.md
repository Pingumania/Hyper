# Queried data in columns, display-only data in a JSON details document

The detail page shows dozens of provider fields (genres, cast, crew, themes, keywords, engines, perspectives, videos, links, age ratings) that Hyper never filters, sorts or computes with. We store only queried data in real columns (Items, names, media type, Releases, platforms, series status) and put everything display-only into one JSON document per Item (`items.details`), written by the provider adapter and served nearly as-is. Display text that differs by Language (genres, keywords) sits next to name, summary and tagline in `item_texts`, one row per Item and Language. Normalizing every field would add about 15 tables, sqlc queries and migrations, each needing changes whenever TMDB or IGDB add a field, with no query benefit.

## Consequences

- SQL cannot index inside the details JSON. A field that becomes filterable (genres, if a genre filter returns) must be promoted to columns with a migration.
- The details JSON shape is Hyper's own, not raw provider JSON, so the frontend never sees provider differences.
