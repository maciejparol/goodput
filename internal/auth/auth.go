package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"time"

	"github.com/maciejparol/goodput/internal/clientip"
	"github.com/maciejparol/goodput/internal/password"
)

const (
	SessionLifetime = 30 * 24 * time.Hour

	TokenHeader = "Goodput-Token"

	cookieName = "goodput_session"
)

var (
	ErrWrongCredentials = errors.New("wrong username or password")
	ErrTooManyAttempts  = errors.New("too many attempts")
)

type Options struct {
	Username      string
	PasswordHash  password.Hash
	Header        string
	PublicResults bool
	Token         string
}

type Auth struct {
	db       *sql.DB
	options  Options
	clients  *clientip.Resolver
	attempts *attempts
	saves    *attempts
}

func New(db *sql.DB, options Options, clients *clientip.Resolver) *Auth {
	return &Auth{
		db:       db,
		options:  options,
		clients:  clients,
		attempts: newAttempts(maxAttempts),
		saves:    newAttempts(maxSaves),
	}
}

func (a *Auth) HasPassword() bool {
	return !a.options.PasswordHash.IsZero()
}

func (a *Auth) HasToken(r *http.Request) bool {
	return a.options.Token != "" && equal(r.Header.Get(TokenHeader), a.options.Token)
}

func (a *Auth) MaySave(r *http.Request) bool {
	return a.HasToken(r) || a.saves.allow(a.clients.Address(r))
}

func (a *Auth) SignedIn(r *http.Request) (bool, error) {
	if a.options.PublicResults {
		return true, nil
	}
	if a.options.Header != "" && a.clients.FromProxy(r) && r.Header.Get(a.options.Header) != "" {
		return true, nil
	}
	return a.hasSession(r)
}

func (a *Auth) hasSession(r *http.Request) (bool, error) {
	cookie, err := r.Cookie(cookieName)
	if err != nil || !a.HasPassword() {
		return false, nil //nolint:nilerr // no cookie
	}
	var found bool
	err = a.db.QueryRowContext(r.Context(),
		"SELECT EXISTS (SELECT 1 FROM sessions WHERE token_hash = ? AND expires_at > ?)",
		a.hash(cookie.Value), time.Now().UnixMilli(),
	).Scan(&found)
	if err != nil {
		return false, fmt.Errorf("find session: %w", err)
	}
	return found, nil
}

func (a *Auth) SignIn(w http.ResponseWriter, r *http.Request, username, plain string) error {
	address := a.clients.Address(r)
	if !a.attempts.allow(address) {
		return ErrTooManyAttempts
	}
	matches := a.options.PasswordHash.Matches(plain)
	if !equal(username, a.options.Username) || !matches {
		return ErrWrongCredentials
	}
	a.attempts.forget(address)

	token := rand.Text()
	if err := a.saveSession(r.Context(), token); err != nil {
		return err
	}
	a.setCookie(w, r, token, int(SessionLifetime.Seconds()))
	return nil
}

func (a *Auth) saveSession(ctx context.Context, token string) error {
	now := time.Now()
	if _, err := a.db.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at <= ?", now.UnixMilli()); err != nil {
		return fmt.Errorf("remove old sessions: %w", err)
	}
	_, err := a.db.ExecContext(ctx,
		"INSERT INTO sessions (token_hash, expires_at) VALUES (?, ?)",
		a.hash(token), now.Add(SessionLifetime).UnixMilli())
	if err != nil {
		return fmt.Errorf("save session: %w", err)
	}
	return nil
}

func (a *Auth) SignOut(w http.ResponseWriter, r *http.Request) error {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return nil //nolint:nilerr // no cookie
	}
	if _, err := a.db.ExecContext(r.Context(),
		"DELETE FROM sessions WHERE token_hash = ?", a.hash(cookie.Value)); err != nil {
		return fmt.Errorf("end session: %w", err)
	}
	a.setCookie(w, r, "", -1)
	return nil
}

func (a *Auth) setCookie(w http.ResponseWriter, r *http.Request, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure only on HTTPS
		Name:     cookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   clientip.IsHTTPS(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func (a *Auth) hash(token string) []byte {
	mac := hmac.New(sha256.New, []byte(a.options.PasswordHash.String()))
	mac.Write([]byte(token))
	return mac.Sum(nil)
}

func equal(a, b string) bool {
	hashA, hashB := sha256.Sum256([]byte(a)), sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(hashA[:], hashB[:]) == 1
}

func network(address netip.Addr) netip.Prefix {
	bits := 32
	if address.Is6() {
		bits = 64
	}
	prefix, err := address.Prefix(bits)
	if err != nil {
		return netip.Prefix{}
	}
	return prefix
}
