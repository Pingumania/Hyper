# 01: Backend skeleton

**What to build:** A running Hyper binary and Docker image: SQLite opens with WAL, embedded migrations run at startup after a backup, a local admin can log in and out with a server-side session, and the internal API answers authenticated requests. A placeholder page is served where the SPA will live.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [ ] Binary starts with only env bootstrap settings (listen address, data directory, public base URL, local admin bootstrap) and a single data volume
- [ ] Pending migrations run at startup after a `VACUUM INTO` backup; only the last 3 backups are kept
- [ ] Local admin login (argon2id) creates a session: random cookie token, SHA-256 hash stored, HttpOnly, Secure, SameSite=Lax; logout deletes it server-side
- [ ] Requests without a valid session get 401 from the API
- [ ] Mutating API calls without `Content-Type: application/json` are rejected
- [ ] API reads support ETag/304
- [ ] An injected clock is used for all time decisions
- [ ] The whole app is one `http.Handler`; tests drive it with `httptest` against a real temp-file SQLite with migrations
- [ ] Docker image builds and runs with the data volume
