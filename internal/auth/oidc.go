package auth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"hyper/internal/db"
	"hyper/internal/settings"
)

const (
	oidcCookie   = "hyper_oidc"
	callbackPath = "/api/auth/oidc/callback"
	flowTTL      = 10 * time.Minute
)

// OIDC runs the authorization code flow with PKCE, state and nonce against the configured issuer.
type OIDC struct {
	Sessions  Sessions
	Settings  settings.Store
	PublicURL string
}

type oidcConfig struct {
	Issuer, ClientID, ClientSecret, AllowedGroup string
}

func (o OIDC) config(ctx context.Context) (oidcConfig, error) {
	var c oidcConfig
	for key, dst := range map[string]*string{
		"oidc_issuer": &c.Issuer, "oidc_client_id": &c.ClientID,
		"oidc_client_secret": &c.ClientSecret, "oidc_allowed_group": &c.AllowedGroup,
	} {
		v, err := o.Settings.Get(ctx, key)
		if err != nil {
			return c, err
		}
		*dst = v
	}
	return c, nil
}

func (o OIDC) oauth(ctx context.Context, c oidcConfig) (*oidc.Provider, *oauth2.Config, error) {
	p, err := oidc.NewProvider(ctx, c.Issuer)
	if err != nil {
		return nil, nil, fmt.Errorf("oidc discovery: %w", err)
	}
	scopes := []string{oidc.ScopeOpenID, "profile", "email"}
	if c.AllowedGroup != "" {
		scopes = append(scopes, "groups")
	}
	return p, &oauth2.Config{
		ClientID: c.ClientID, ClientSecret: c.ClientSecret, Endpoint: p.Endpoint(),
		RedirectURL: o.PublicURL + callbackPath, Scopes: scopes,
	}, nil
}

// begin returns the issuer's authorization URL and the cookie that binds the flow to this browser.
func (o OIDC) begin(ctx context.Context, c oidcConfig) (string, *http.Cookie, error) {
	_, oc, err := o.oauth(ctx, c)
	if err != nil {
		return "", nil, err
	}
	state, nonce, verifier := rand.Text(), rand.Text(), oauth2.GenerateVerifier()
	cookie := &http.Cookie{
		Name: oidcCookie, Value: state + "." + nonce + "." + verifier, Path: "/api/auth/oidc",
		MaxAge: int(flowTTL.Seconds()), HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	}
	return oc.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier)), cookie, nil
}

// Login redirects the browser to the issuer.
func (o OIDC) Login(w http.ResponseWriter, r *http.Request) {
	c, err := o.config(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	if c.Issuer == "" {
		http.Error(w, "OIDC login is not configured", http.StatusNotFound)
		return
	}
	url, cookie, err := o.begin(r.Context(), c)
	if err != nil {
		slog.Error("oidc login", "err", err)
		http.Error(w, "the identity provider is unreachable", http.StatusBadGateway)
		return
	}
	http.SetCookie(w, cookie)
	http.Redirect(w, r, url, http.StatusFound)
}

type identity struct {
	Subject  string   `json:"sub"`
	Username string   `json:"preferred_username"`
	Email    string   `json:"email"`
	Groups   []string `json:"groups"`
}

var errNotInGroup = errors.New("your account is not in the group allowed to use Hyper")

// finish checks the callback against the flow cookie and returns the verified identity.
func (o OIDC) finish(r *http.Request, c oidcConfig, nonce, verifier string) (identity, error) {
	var id identity
	if e := r.URL.Query().Get("error"); e != "" {
		return id, fmt.Errorf("issuer returned error %q", e)
	}
	ctx := r.Context()
	p, oc, err := o.oauth(ctx, c)
	if err != nil {
		return id, err
	}
	tok, err := oc.Exchange(ctx, r.URL.Query().Get("code"), oauth2.VerifierOption(verifier))
	if err != nil {
		return id, fmt.Errorf("oidc token exchange: %w", err)
	}
	raw, ok := tok.Extra("id_token").(string)
	if !ok {
		return id, errors.New("oidc token response has no id_token")
	}
	idt, err := p.Verifier(&oidc.Config{ClientID: c.ClientID, Now: o.Sessions.Now}).Verify(ctx, raw)
	if err != nil {
		return id, fmt.Errorf("oidc verify id_token: %w", err)
	}
	if idt.Nonce != nonce {
		return id, errors.New("oidc nonce mismatch")
	}
	if err := idt.Claims(&id); err != nil {
		return id, fmt.Errorf("oidc claims: %w", err)
	}
	if c.AllowedGroup != "" && !slices.Contains(id.Groups, c.AllowedGroup) {
		return id, errNotInGroup
	}
	return id, nil
}

// Callback completes the login the issuer redirected back.
func (o OIDC) Callback(w http.ResponseWriter, r *http.Request) {
	ck, err := r.Cookie(oidcCookie)
	http.SetCookie(w, &http.Cookie{Name: oidcCookie, Path: "/api/auth/oidc", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
	parts := []string{}
	if err == nil {
		parts = strings.Split(ck.Value, ".")
	}
	if len(parts) != 3 || r.URL.Query().Get("state") != parts[0] {
		http.Error(w, "login expired or was started in another browser; try again", http.StatusBadRequest)
		return
	}
	c, err := o.config(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	id, err := o.finish(r, c, parts[1], parts[2])
	if errors.Is(err, errNotInGroup) {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	if err != nil {
		slog.Warn("oidc login failed", "err", err)
		http.Error(w, "login failed", http.StatusUnauthorized)
		return
	}
	u, err := o.user(r.Context(), id)
	if err != nil {
		serverError(w, err)
		return
	}
	if u.Disabled != 0 {
		http.Error(w, ErrDisabled.Error(), http.StatusForbidden)
		return
	}
	session, err := o.Sessions.Start(r.Context(), u.ID)
	if err != nil {
		serverError(w, err)
		return
	}
	http.SetCookie(w, session)
	http.Redirect(w, r, "/", http.StatusFound)
}

// user returns the user for id, creating it on first login.
func (o OIDC) user(ctx context.Context, id identity) (db.User, error) {
	sub := sql.NullString{String: id.Subject, Valid: true}
	u, err := o.Sessions.Q.GetUserByOIDCSub(ctx, sub)
	if !errors.Is(err, sql.ErrNoRows) {
		return u, err
	}
	for _, name := range []string{id.Username, id.Email, id.Subject} {
		if name == "" {
			continue
		}
		u, err = o.Sessions.Q.CreateOIDCUser(ctx, db.CreateOIDCUserParams{OidcSub: sub, Username: name})
		// A taken username falls through to the next candidate; the subject is unique per issuer.
		if err == nil || !strings.Contains(err.Error(), "users.username") {
			break
		}
	}
	if err != nil {
		return u, fmt.Errorf("create oidc user: %w", err)
	}
	return u, nil
}

func serverError(w http.ResponseWriter, err error) {
	slog.Error("auth", "err", err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}
