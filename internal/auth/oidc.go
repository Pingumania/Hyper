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
	"sync"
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

	mu sync.Mutex
	// shortcut: test logins live in memory, so a restart drops them; move to SQLite if Hyper ever runs more than one process.
	tests map[string]pendingTest
}

// pendingTest holds OIDC settings that are saved only after a test login with them succeeds.
type pendingTest struct {
	changes map[string]*string
	config  oidcConfig
	expires time.Time
}

// ErrDiscovery means the issuer's discovery document could not be fetched.
var ErrDiscovery = errors.New("OIDC discovery failed; check the issuer URL")

// TestLogin checks OIDC setting changes and starts a test login with them. The changes are saved once that login succeeds.
func (o *OIDC) TestLogin(ctx context.Context, changes map[string]*string) (string, *http.Cookie, error) {
	for key := range changes {
		if !strings.HasPrefix(key, "oidc_") {
			return "", nil, fmt.Errorf("%s: %w", key, settings.ErrInvalid)
		}
	}
	if err := o.Settings.Check(changes); err != nil {
		return "", nil, err
	}
	c, err := o.config(ctx)
	if err != nil {
		return "", nil, err
	}
	for key, dst := range c.fields() {
		if v, ok := changes[key]; ok {
			*dst = ""
			if v != nil {
				*dst = *v
			}
		}
	}
	url, cookie, state, err := o.begin(ctx, c)
	if err != nil {
		slog.Warn("oidc test login", "err", err)
		return "", nil, ErrDiscovery
	}
	now := o.Sessions.Now()
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.tests == nil {
		o.tests = map[string]pendingTest{}
	}
	for s, p := range o.tests {
		if now.After(p.expires) {
			delete(o.tests, s)
		}
	}
	o.tests[state] = pendingTest{changes: changes, config: c, expires: now.Add(flowTTL)}
	return url, cookie, nil
}

func (o *OIDC) takeTest(state string) (pendingTest, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	p, ok := o.tests[state]
	delete(o.tests, state)
	return p, ok && !o.Sessions.Now().After(p.expires)
}

type oidcConfig struct {
	Issuer, ClientID, ClientSecret, AllowedGroup string
}

func (c *oidcConfig) fields() map[string]*string {
	return map[string]*string{
		"oidc_issuer": &c.Issuer, "oidc_client_id": &c.ClientID,
		"oidc_client_secret": &c.ClientSecret, "oidc_allowed_group": &c.AllowedGroup,
	}
}

func (o *OIDC) config(ctx context.Context) (oidcConfig, error) {
	var c oidcConfig
	for key, dst := range c.fields() {
		v, err := o.Settings.Get(ctx, key)
		if err != nil {
			return c, err
		}
		*dst = v
	}
	return c, nil
}

func (o *OIDC) oauth(ctx context.Context, c oidcConfig) (*oidc.Provider, *oauth2.Config, error) {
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
func (o *OIDC) begin(ctx context.Context, c oidcConfig) (url string, cookie *http.Cookie, state string, err error) {
	_, oc, err := o.oauth(ctx, c)
	if err != nil {
		return "", nil, "", err
	}
	state = rand.Text()
	nonce, verifier := rand.Text(), oauth2.GenerateVerifier()
	cookie = &http.Cookie{
		Name: oidcCookie, Value: state + "." + nonce + "." + verifier, Path: "/api/auth/oidc",
		MaxAge: int(flowTTL.Seconds()), HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	}
	return oc.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier)), cookie, state, nil
}

// Login redirects the browser to the issuer.
func (o *OIDC) Login(w http.ResponseWriter, r *http.Request) {
	c, err := o.config(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	if c.Issuer == "" {
		http.Error(w, "OIDC login is not configured", http.StatusNotFound)
		return
	}
	url, cookie, _, err := o.begin(r.Context(), c)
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
func (o *OIDC) finish(r *http.Request, c oidcConfig, nonce, verifier string) (identity, error) {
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
func (o *OIDC) Callback(w http.ResponseWriter, r *http.Request) {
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
	test, isTest := o.takeTest(parts[0])
	c := test.config
	if !isTest {
		if c, err = o.config(r.Context()); err != nil {
			serverError(w, err)
			return
		}
	}
	id, err := o.finish(r, c, parts[1], parts[2])
	if errors.Is(err, errNotInGroup) {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	if err != nil {
		slog.Warn("oidc login failed", "test", isTest, "err", err)
		http.Error(w, "login failed", http.StatusUnauthorized)
		return
	}
	if isTest {
		if err := o.Settings.Update(r.Context(), test.changes); err != nil {
			serverError(w, err)
			return
		}
		http.Redirect(w, r, "/admin?oidc=saved", http.StatusFound)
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
func (o *OIDC) user(ctx context.Context, id identity) (db.User, error) {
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
