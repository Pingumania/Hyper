# 04: Instance settings API

**What to build:** Admins can read and change instance settings through the API. Settings live in SQLite; any setting set in env overrides the stored value and is reported as locked; secrets are write-only (ADR 0001).

**Blocked by:** 01 Backend skeleton

**Status:** ready-for-agent

- [ ] Settings cover OIDC issuer, client ID, client secret, allowed group, default Region, default Language, sync tier intervals, Removed grace period (default 30 days), image cache cap (default 2 GB), TMDB and IGDB keys
- [ ] A setting present in env is returned as locked with its source and cannot be changed through the API
- [ ] Secret settings are never returned by the API, logged, or included in error messages; the API only reports whether they are set
- [ ] Only admins can read or change settings
- [ ] Changes take effect without restart
