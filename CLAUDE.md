# Hyper

- Overview: `README.md`.
- Domain terms: `GLOSSARY.md`. Use its terms in code, API and UI.
- Decisions: `docs/adr/`. Read the matching ADR before changing settings, Removed Item handling, or the columns-vs-details storage split.
- Design: `docs/design.md`. Read it before changing the look of the UI.

## Code

- Dependencies: Go standard library first, then an established, maintained library. Write it yourself only when neither fits.
- Providers: each provider lives in `internal/provider/<name>` and implements the `Provider` interface. Adding a provider means one new package plus one registration line; nothing outside the package knows provider JSON.
- Comments: one line, only where the code cannot show the why. Each comment stands alone: everything a reader needs is in the code and the comment itself.
- Pages read SQLite only. Provider calls happen in the sync worker; the exceptions, first-time lookups, "everywhere" search and an admin's forced refresh, go through `catalog` with `singleflight` and a short timeout.
- Migrations: every schema change is a new goose file; applied migrations stay untouched. Run `sqlc generate` after query or schema changes and commit the generated code.
- Release dates are calendar dates: store and pass them as `YYYY-MM-DD` strings next to their Date precision, compare them as strings, and render them without time-zone conversion (Go and TS alike; `new Date("YYYY-MM-DD")` parses as UTC midnight and shifts the day). The one deliberate shift is the episode Local day, computed in a single function from the Air time table and the user's Time zone. Provider adapters build the date from the provider's own day fields (TMDB: the `YYYY-MM-DD` part of the string; IGDB: `y`/`m`/`d` plus `date_format`), never from timestamp math. Providers do not document date semantics, so each adapter's date parsing is pinned by tests on recorded real responses.
- Secret settings stay inside the `settings` package: out of logs, `/api` responses and error messages.
- A Go API response struct and its type in `web/src/lib/api/types.ts` change in the same commit.
- Tests: each new query or provider adapter gets a test against a real temp-file SQLite with migrations and the fake `Provider`.
- Errors: wrap with `fmt.Errorf("context: %w", err)`, log with `log/slog`, panic only in `main`.
- Domain docs: a new domain term goes into `GLOSSARY.md`; a decision that is hard to reverse, surprising, and a real trade-off goes into `docs/adr/`.

## Agent skills

### Issue tracker

Local markdown: specs and tickets live as files under `.scratch/<feature-slug>/`. See `docs/agents/issue-tracker.md`.

### Triage labels

Default vocabulary (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`), recorded as a `Status:` line in each ticket. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.
