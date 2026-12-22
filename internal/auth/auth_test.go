package auth

import (
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"path/filepath"
	"testing"

	"github.com/maciejparol/goodput/internal/clientip"
	"github.com/maciejparol/goodput/internal/database"
	"github.com/maciejparol/goodput/internal/password"
)

const proxy, stranger = "10.0.0.1:5000", "192.168.1.2:5000"

const (
	hashOfSecret  = "pbkdf2-sha256:1:MDEyMzQ1Njc4OWFiY2RlZg:YbpH4MTVriL1J0gKQnQQxyQwQcvFOwk4v2eQkU0Lbag"
	hashOfChanged = "pbkdf2-sha256:1:MDEyMzQ1Njc4OWFiY2RlZg:jCHXKUPqxJBr0WtElS9H4K60nVGxdcv8s02CCMsMPoI"
)

func withPassword(t *testing.T, hash string) Options {
	t.Helper()
	parsed, err := password.Parse(hash)
	if err != nil {
		t.Fatal(err)
	}
	return Options{Username: "admin", PasswordHash: parsed}
}

func openDatabase(t *testing.T) *sql.DB {
	t.Helper()
	db, err := database.Open(t.Context(), filepath.Join(t.TempDir(), "goodput.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func newAuth(db *sql.DB, options Options) *Auth {
	return New(db, options, clientip.NewResolver([]netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}))
}

func request(peer string, cookies ...*http.Cookie) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = peer
	for _, cookie := range cookies {
		r.AddCookie(cookie)
	}
	return r
}

func signIn(t *testing.T, a *Auth) *http.Cookie {
	t.Helper()
	w := httptest.NewRecorder()
	if err := a.SignIn(w, request(stranger), "admin", "secret"); err != nil {
		t.Fatal(err)
	}
	return w.Result().Cookies()[0]
}

func expectSignedIn(t *testing.T, a *Auth, r *http.Request, want bool) {
	t.Helper()
	got, err := a.SignedIn(r)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("signed in: %t, want %t", got, want)
	}
}

func TestNobodyIsSignedInWithoutOptions(t *testing.T) {
	a := newAuth(openDatabase(t), Options{})
	r := request(stranger, &http.Cookie{Name: cookieName, Value: "guess"})
	r.Header.Set("Remote-User", "maciej")
	expectSignedIn(t, a, r, false)
}

func TestPublicResultsSignEveryoneIn(t *testing.T) {
	expectSignedIn(t, newAuth(openDatabase(t), Options{PublicResults: true}), request(stranger), true)
}

func TestSession(t *testing.T) {
	a := newAuth(openDatabase(t), withPassword(t, hashOfSecret))
	expectSignedIn(t, a, request(stranger), false)

	cookie := signIn(t, a)
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("the cookie is too open: %v", cookie)
	}
	expectSignedIn(t, a, request(stranger, cookie), true)

	if err := a.SignOut(httptest.NewRecorder(), request(stranger, cookie)); err != nil {
		t.Fatal(err)
	}
	expectSignedIn(t, a, request(stranger, cookie), false)
}

func TestChangingThePasswordEndsSessions(t *testing.T) {
	db := openDatabase(t)
	cookie := signIn(t, newAuth(db, withPassword(t, hashOfSecret)))
	expectSignedIn(t, newAuth(db, withPassword(t, hashOfChanged)), request(stranger, cookie), false)
}

func TestWrongCredentials(t *testing.T) {
	a := newAuth(openDatabase(t), withPassword(t, hashOfSecret))
	for _, try := range [][2]string{{"admin", "wrong"}, {"root", "secret"}, {"admin", hashOfSecret}, {"", ""}} {
		err := a.SignIn(httptest.NewRecorder(), request(stranger), try[0], try[1])
		if !errors.Is(err, ErrWrongCredentials) {
			t.Errorf("%v: %v", try, err)
		}
	}
}

func TestNobodySignsInWithAnEmptyPassword(t *testing.T) {
	a := newAuth(openDatabase(t), Options{Username: "admin", Header: "Remote-User"})
	if err := a.SignIn(httptest.NewRecorder(), request(stranger), "admin", ""); !errors.Is(err, ErrWrongCredentials) {
		t.Errorf("got %v", err)
	}
}

func TestGuessingIsStopped(t *testing.T) {
	a := newAuth(openDatabase(t), withPassword(t, hashOfSecret))
	for range maxAttempts {
		_ = a.SignIn(httptest.NewRecorder(), request(stranger), "admin", "wrong")
	}
	if err := a.SignIn(httptest.NewRecorder(), request(stranger), "admin", "secret"); !errors.Is(err, ErrTooManyAttempts) {
		t.Errorf("got %v", err)
	}
	if err := a.SignIn(httptest.NewRecorder(), request("192.168.1.3:5000"), "admin", "secret"); err != nil {
		t.Errorf("another address got %v", err)
	}
}

func TestSavingIsLimitedWithoutTheToken(t *testing.T) {
	for name, options := range map[string]Options{"guest": {}, "public": {PublicResults: true}} {
		options.Token = "0123456789abcdefghij"
		a := newAuth(openDatabase(t), options)
		for range maxSaves {
			if !a.MaySave(request(stranger)) {
				t.Fatalf("%s: refused too early", name)
			}
		}
		if a.MaySave(request(stranger)) {
			t.Errorf("%s: not limited", name)
		}
		if !a.MaySave(request("192.168.1.3:5000")) {
			t.Errorf("%s: another address is refused", name)
		}
		r := request(stranger)
		r.Header.Set(TokenHeader, options.Token)
		if !a.MaySave(r) {
			t.Errorf("%s: the token is refused", name)
		}
	}
}

func TestHeaderCountsOnlyFromAProxy(t *testing.T) {
	a := newAuth(openDatabase(t), Options{Header: "Remote-User"})
	for peer, want := range map[string]bool{proxy: true, stranger: false} {
		r := request(peer)
		r.Header.Set("Remote-User", "maciej")
		expectSignedIn(t, a, r, want)
	}
	expectSignedIn(t, a, request(proxy), false)
}
