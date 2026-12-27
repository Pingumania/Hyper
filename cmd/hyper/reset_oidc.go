package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"hyper/internal/auth"
	"hyper/internal/db"
	"hyper/internal/settings"
)

// resetOIDC clears the stored OIDC settings and prints a one-time login link for the first enabled admin.
func resetOIDC(ctx context.Context, sqlDB *sql.DB, getenv func(string) string, publicURL string, now func() time.Time, out io.Writer) error {
	changes := map[string]*string{}
	for _, d := range settings.Defs {
		if !strings.HasPrefix(d.Key, "oidc_") {
			continue
		}
		if getenv(d.Env) != "" {
			fmt.Fprintf(out, "%s is set by %s; unset it there to clear it.\n", d.Key, d.Env)
			continue
		}
		changes[d.Key] = nil
	}
	if err := (settings.Store{DB: sqlDB, Getenv: getenv}).Update(ctx, changes); err != nil {
		return fmt.Errorf("reset oidc: %w", err)
	}
	fmt.Fprintln(out, "Stored OIDC settings cleared.")

	q := db.New(sqlDB)
	admin, err := q.GetFirstAdmin(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("reset oidc: no enabled admin user; set HYPER_ADMIN_USERNAME and HYPER_ADMIN_PASSWORD and restart")
	}
	if err != nil {
		return fmt.Errorf("reset oidc: %w", err)
	}
	token, err := auth.CreateLoginLink(ctx, q, admin.ID, now())
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Log in as %s within %s, once, with:\n%s/api/auth/link?%s\nThat login can set a new password under Profile without the old one.\n",
		admin.Username, auth.LinkTTL, publicURL, url.Values{"token": {token}}.Encode())
	return nil
}
