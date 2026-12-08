package settings

import (
	"context"
	"fmt"
	"slices"

	"hyper/internal/db"
)

// ValidLanguage checks a user's Language with the rule of default_language and returns a fixed reason.
func ValidLanguage(v string) error {
	d, _ := find("default_language")
	return d.Validate(v)
}

// Language returns the Language u sees Item text in and the instance Language that missing text falls back to.
func (s Store) Language(ctx context.Context, u db.User) (lang, instance string, err error) {
	instance, err = s.Get(ctx, "default_language")
	if err != nil {
		return "", "", err
	}
	if u.Lang.Valid {
		return u.Lang.String, instance, nil
	}
	return instance, instance, nil
}

// Languages lists the Languages in use, the instance Language first; only these are fetched and kept.
func (s Store) Languages(ctx context.Context) ([]string, error) {
	instance, err := s.Get(ctx, "default_language")
	if err != nil {
		return nil, err
	}
	rows, err := db.New(s.DB).ListUserLanguages(ctx)
	if err != nil {
		return nil, fmt.Errorf("list user languages: %w", err)
	}
	langs := []string{instance}
	for _, r := range rows {
		if !slices.Contains(langs, r.String) {
			langs = append(langs, r.String)
		}
	}
	return langs, nil
}
