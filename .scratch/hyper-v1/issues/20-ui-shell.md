# 20: UI shell

**What to build:** The SvelteKit SPA is embedded in the binary: users log in, navigate the app, and set their preferences.

**Blocked by:** 01 to 19 (all backend tickets)

**Status:** ready-for-agent

- [ ] SvelteKit static SPA (Svelte 5, TypeScript, Tailwind) embedded in the binary
- [ ] Login page for local admin and OIDC
- [ ] Layout with navigation and dark theme
- [ ] TanStack Query for data; API types hand-written in one types file matching the Go response structs
- [ ] Service worker caches hashed assets
- [ ] User preferences: Region, Language, Time zone (detected from the browser on login, editable)
- [ ] About page with TMDB and IGDB attribution
