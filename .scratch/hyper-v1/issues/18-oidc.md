# 18: OIDC login

**What to build:** Users log in with the configured OIDC provider; admins can change OIDC settings safely and recover from a broken setup.

**Blocked by:** 04 Instance settings API

**Status:** ready-for-agent

- [ ] OIDC login with PKCE, state and nonce
- [ ] Users are created on first login; login is refused when an allowed group is set and the user is not a member
- [ ] Disabled users are refused with a clear message
- [ ] Saving OIDC settings fetches discovery and requires a successful test login before the new settings replace the old ones
- [ ] `hyper admin reset-oidc` clears stored OIDC settings and prints a one-time local admin login link, even when local admin login is disabled
- [ ] Tested against a fake issuer on `httptest`
