# Instance settings live in SQLite, editable in the UI, with per-field env override

Admins must be able to change instance settings, OIDC included, from the admin UI. So every setting except the bootstrap ones (listen address, data directory, public base URL, local admin bootstrap) is stored in SQLite. Env still wins per field: an env-set field shows read-only in the UI, so Docker users can pin values (secrets in particular) and a stored value never silently overrides them. Secrets are write-only in the UI.

Editing OIDC in the UI can lock every admin out, so saving OIDC requires a successful discovery fetch and test login first, and `hyper admin reset-oidc` is a break-glass CLI that clears stored OIDC and prints a one-time local admin login link. That login can also set a new password without the old one.

The local admin bootstrap creates the first admin only: once an enabled admin exists, their username and password belong to the UI.

## Considered Options

- **Env-only config**: simplest and safe from lockout, but rejected because admins want to change settings without redeploying.
- **Immich-style all-or-nothing** (a config file makes the whole settings UI read-only): rejected because it stops users from pinning only secrets in env while editing the rest in the UI. Immich's admin CLI recovery inspired the break-glass command.
