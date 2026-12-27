// Package auth handles local login, sessions and the authenticated user of a request.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"

	"hyper/internal/db"
	"hyper/internal/httperr"
)

const (
	CookieName = "hyper_session"
	SessionTTL = 30 * 24 * time.Hour

	minPassword = 8
)

var (
	ErrInvalidLogin  = errors.New("invalid username or password")
	ErrWrongPassword = errors.New("the current password is wrong")
	ErrShortPassword = fmt.Errorf("the new password needs at least %d characters", minPassword)
	ErrDisabled      = errors.New("this account is disabled; ask an admin to enable it")
)

// argon2id parameters from RFC 9106's second recommended option.
const (
	argonTime    = 3
	argonMemory  = 64 * 1024
	argonThreads = 4
	argonKeyLen  = 32
)

// HashPassword returns an argon2id hash in PHC string format.
func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	b64 := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonTime, argonThreads, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

func checkPassword(hash, password string) bool {
	parts := strings.Split(hash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var version int
	var memory, timeCost uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &timeCost, &threads); err != nil {
		return false
	}
	b64 := base64.RawStdEncoding
	salt, err := b64.DecodeString(parts[4])
	if err != nil {
		return false
	}
	want, err := b64.DecodeString(parts[5])
	if err != nil {
		return false
	}
	got := argon2.IDKey([]byte(password), salt, timeCost, memory, threads, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

// EnsureLocalUser creates or updates a user who logs in with a local password.
func EnsureLocalUser(ctx context.Context, q *db.Queries, username, password, role string) error {
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	if err := q.UpsertLocalUser(ctx, db.UpsertLocalUserParams{
		Username:     username,
		PasswordHash: sql.NullString{String: hash, Valid: true},
		Role:         role,
	}); err != nil {
		return fmt.Errorf("ensure local user %q: %w", username, err)
	}
	return nil
}

// Sessions creates, resolves and deletes server-side sessions.
type Sessions struct {
	Q   *db.Queries
	Now func() time.Time
}

func hashToken(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

// Login checks a local password and returns a session cookie for the user.
func (s Sessions) Login(ctx context.Context, username, password string) (*http.Cookie, error) {
	u, err := s.Q.GetUserByUsername(ctx, username)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrInvalidLogin
	}
	if err != nil {
		return nil, fmt.Errorf("login: %w", err)
	}
	if !u.PasswordHash.Valid || !checkPassword(u.PasswordHash.String, password) {
		return nil, ErrInvalidLogin
	}
	if u.Disabled != 0 {
		return nil, ErrDisabled
	}
	return s.Start(ctx, u.ID)
}

// Start creates a session for userID and returns its cookie.
func (s Sessions) Start(ctx context.Context, userID int64) (*http.Cookie, error) {
	return s.start(ctx, userID, 0)
}

func (s Sessions) start(ctx context.Context, userID, recovery int64) (*http.Cookie, error) {
	token := rand.Text()
	expires := s.Now().Add(SessionTTL)
	if err := s.Q.CreateSession(ctx, db.CreateSessionParams{TokenHash: hashToken(token), UserID: userID, ExpiresAt: expires.Unix(), Recovery: recovery}); err != nil {
		return nil, fmt.Errorf("start session: %w", err)
	}
	return &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}, nil
}

// LinkTTL is how long a one-time login link stays valid.
const LinkTTL = 15 * time.Minute

// CreateLoginLink returns the token of a one-time login link for userID.
func CreateLoginLink(ctx context.Context, q *db.Queries, userID int64, now time.Time) (string, error) {
	token := rand.Text()
	if err := q.CreateLoginLink(ctx, db.CreateLoginLinkParams{TokenHash: hashToken(token), UserID: userID, ExpiresAt: now.Add(LinkTTL).Unix()}); err != nil {
		return "", fmt.Errorf("create login link: %w", err)
	}
	return token, nil
}

// UseLoginLink spends the link token in the query and logs its user in.
func (s Sessions) UseLoginLink(w http.ResponseWriter, r *http.Request) {
	userID, err := s.Q.ConsumeLoginLink(r.Context(), db.ConsumeLoginLinkParams{TokenHash: hashToken(r.URL.Query().Get("token")), ExpiresAt: s.Now().Unix()})
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "this login link is invalid, already used or expired", http.StatusUnauthorized)
		return
	}
	if err != nil {
		httperr.Internal(w, r, fmt.Errorf("use login link: %w", err))
		return
	}
	c, err := s.start(r.Context(), userID, 1)
	if err != nil {
		httperr.Internal(w, r, err)
		return
	}
	http.SetCookie(w, c)
	http.Redirect(w, r, "/", http.StatusFound)
}

// Logout deletes the request's session and returns a cookie that clears it in the browser.
func (s Sessions) Logout(r *http.Request) (*http.Cookie, error) {
	if c, err := r.Cookie(CookieName); err == nil {
		if err := s.Q.DeleteSession(r.Context(), hashToken(c.Value)); err != nil {
			return nil, fmt.Errorf("logout: %w", err)
		}
	}
	return &http.Cookie{Name: CookieName, Path: "/", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode}, nil
}

type userKey struct{}

// User returns the user that Require resolved for the request.
func User(ctx context.Context) db.User {
	return current(ctx).User
}

func current(ctx context.Context) db.GetSessionUserRow {
	row, _ := ctx.Value(userKey{}).(db.GetSessionUserRow)
	return row
}

// NeedsPassword reports whether the logged-in user must give their current password to set a new one.
func NeedsPassword(ctx context.Context) bool {
	row := current(ctx)
	return row.User.PasswordHash.Valid && row.Recovery == 0
}

// SetPassword gives the logged-in user a new password and ends their other sessions.
func (s Sessions) SetPassword(r *http.Request, currentPassword, newPassword string) error {
	ctx, u := r.Context(), User(r.Context())
	if NeedsPassword(ctx) && !checkPassword(u.PasswordHash.String, currentPassword) {
		return ErrWrongPassword
	}
	if utf8.RuneCountInString(newPassword) < minPassword {
		return ErrShortPassword
	}
	hash, err := HashPassword(newPassword)
	if err != nil {
		return err
	}
	c, err := r.Cookie(CookieName)
	if err != nil {
		return fmt.Errorf("set password: %w", err)
	}
	if err := s.Q.DeleteOtherSessions(ctx, db.DeleteOtherSessionsParams{UserID: u.ID, TokenHash: hashToken(c.Value)}); err != nil {
		return fmt.Errorf("end other sessions: %w", err)
	}
	if err := s.Q.SetUserPassword(ctx, db.SetUserPasswordParams{PasswordHash: sql.NullString{String: hash, Valid: true}, ID: u.ID}); err != nil {
		return fmt.Errorf("set password of user %d: %w", u.ID, err)
	}
	if err := s.Q.EndRecovery(ctx, hashToken(c.Value)); err != nil {
		return fmt.Errorf("end recovery: %w", err)
	}
	return nil
}

// Require serves next only for requests with a valid session and answers 401 otherwise.
func (s Sessions) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(CookieName)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		u, err := s.Q.GetSessionUser(r.Context(), db.GetSessionUserParams{TokenHash: hashToken(c.Value), ExpiresAt: s.Now().Unix()})
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if err != nil {
			httperr.Internal(w, r, fmt.Errorf("resolve session: %w", err))
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, u)))
	})
}
