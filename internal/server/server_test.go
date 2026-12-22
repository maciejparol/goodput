package server

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/maciejparol/goodput/internal/auth"
	"github.com/maciejparol/goodput/internal/clientip"
	"github.com/maciejparol/goodput/internal/database"
	"github.com/maciejparol/goodput/internal/history"
	"github.com/maciejparol/goodput/internal/measure"
	"github.com/maciejparol/goodput/internal/password"
)

const measured = `{"download":940000000,"upload":930000000,"ping":1.5,"jitter":0.2,"downloadPing":12,"uploadPing":8}`

func newApp(t *testing.T, options auth.Options, logs slog.Handler) (*Server, *sql.DB) {
	t.Helper()
	db, err := database.Open(t.Context(), filepath.Join(t.TempDir(), "goodput.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	log := slog.New(logs)
	clients := clientip.NewResolver(nil)
	return &Server{
		History: history.NewStore(db),
		Auth:    auth.New(db, options, clients),
		Clients: clients,
		Measure: measure.NewHandler(1, log),
		Page: fstest.MapFS{
			"index.html":         {Data: []byte("<title>Goodput</title>")},
			"assets/index-1a.js": {Data: []byte("start()")},
		},
		Version: "test",
		Log:     log,
	}, db
}

func newServer(t *testing.T, options auth.Options) string {
	t.Helper()
	app, _ := newApp(t, options, slog.DiscardHandler)
	server := httptest.NewServer(app.Handler())
	t.Cleanup(server.Close)
	return server.URL
}

type browser struct {
	t      *testing.T
	url    string
	client http.Client
	header http.Header
}

func newBrowser(t *testing.T, url string) *browser {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &browser{t: t, url: url, client: http.Client{Jar: jar}, header: http.Header{}}
}

func (b *browser) send(method, path, body string, wantStatus int) (string, http.Header) {
	b.t.Helper()
	r, err := http.NewRequestWithContext(b.t.Context(), method, b.url+path, strings.NewReader(body))
	if err != nil {
		b.t.Fatal(err)
	}
	r.Header = b.header.Clone()
	response, err := b.client.Do(r)
	if err != nil {
		b.t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	content, err := io.ReadAll(response.Body)
	if err != nil {
		b.t.Fatal(err)
	}
	if response.StatusCode != wantStatus {
		b.t.Fatalf("%s %s: %s: %s", method, path, response.Status, content)
	}
	return string(content), response.Header
}

func get[T any](b *browser, path string) T {
	b.t.Helper()
	body, _ := b.send(http.MethodGet, path, "", http.StatusOK)
	var value T
	if err := json.Unmarshal([]byte(body), &value); err != nil {
		b.t.Fatalf("decode %s: %v", body, err)
	}
	return value
}

func TestHistoryOfAResult(t *testing.T) {
	b := newBrowser(t, newServer(t, auth.Options{}))
	b.header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) Chrome/143.0 Safari/537.36")

	b.send(http.MethodPost, "/api/results", measured, http.StatusCreated)
	results := get[resultPage](b, "/api/results").Results
	if len(results) != 1 {
		t.Fatalf("got %d results", len(results))
	}
	got := results[0]
	if got.Download != 940e6 || got.Address != "127.0.0.1" || got.System != "Mac" || got.Browser != "Chrome 143" {
		t.Errorf("got %+v", got)
	}

	b.send(http.MethodDelete, "/api/results/1", "", http.StatusNoContent)
	b.send(http.MethodDelete, "/api/results/1", "", http.StatusNotFound)
	b.send(http.MethodDelete, "/api/results/first", "", http.StatusNotFound)
	if body, _ := b.send(http.MethodGet, "/api/results", "", http.StatusOK); body != `{"results":[],"total":0}` {
		t.Errorf("an empty history is %s", body)
	}
}

func TestTraceOfAResult(t *testing.T) {
	const trace = `{"download":{"speed":[1,2],"ping":[3]},"upload":{"speed":[4],"ping":[5]}}`
	url := newServer(t, auth.Options{})
	phone, laptop := newBrowser(t, url), newBrowser(t, url)
	withTrace := strings.TrimSuffix(measured, "}") + `,"trace":` + trace + "}"
	phone.send(http.MethodPost, "/api/results", withTrace, http.StatusCreated)
	phone.send(http.MethodPost, "/api/results", measured, http.StatusCreated)

	results := get[resultPage](phone, "/api/results").Results
	if len(results) != 2 || results[0].HasTrace || !results[1].HasTrace {
		t.Errorf("got %+v", results)
	}
	if body, _ := phone.send(http.MethodGet, "/api/results/1/trace", "", http.StatusOK); body != trace {
		t.Errorf("got %s", body)
	}
	phone.send(http.MethodGet, "/api/results/2/trace", "", http.StatusNotFound)
	phone.send(http.MethodGet, "/api/results/first/trace", "", http.StatusNotFound)
	laptop.send(http.MethodGet, "/api/results/1/trace", "", http.StatusNotFound)
}

func TestSigningInShowsEveryDevice(t *testing.T) {
	hash, err := password.New("secret")
	if err != nil {
		t.Fatal(err)
	}
	url := newServer(t, auth.Options{Username: "admin", PasswordHash: hash})
	phone, laptop := newBrowser(t, url), newBrowser(t, url)
	phone.send(http.MethodPost, "/api/results", measured, http.StatusCreated)

	if results := get[resultPage](laptop, "/api/results").Results; len(results) != 0 {
		t.Errorf("a stranger sees %+v", results)
	}
	laptop.send(http.MethodDelete, "/api/results/1", "", http.StatusNotFound)

	laptop.send(http.MethodPost, "/api/session", `{"username":"admin","password":"wrong"}`, http.StatusUnauthorized)
	laptop.send(http.MethodPost, "/api/session", `{"username":"admin","password":"secret"}`, http.StatusNoContent)
	if !get[session](laptop, "/api/session").SignedIn {
		t.Error("the session does not count")
	}
	if results := get[resultPage](laptop, "/api/results").Results; len(results) != 1 {
		t.Errorf("signed in, the laptop sees %+v", results)
	}

	laptop.send(http.MethodDelete, "/api/session", "", http.StatusNoContent)
	if get[session](laptop, "/api/session").SignedIn {
		t.Error("still signed in")
	}
}

func TestWithoutAPasswordResultsStayWithTheirDevice(t *testing.T) {
	url := newServer(t, auth.Options{})
	phone, laptop := newBrowser(t, url), newBrowser(t, url)
	phone.send(http.MethodPost, "/api/results", measured, http.StatusCreated)

	if got := get[session](laptop, "/api/session"); got.SignedIn || got.HasPassword {
		t.Errorf("got %+v", got)
	}
	if results := get[resultPage](laptop, "/api/results").Results; len(results) != 0 {
		t.Errorf("another device sees %+v", results)
	}
	if body, _ := laptop.send(http.MethodGet, "/api/results.csv", "", http.StatusOK); strings.Contains(body, "940.00") {
		t.Errorf("another device exports %s", body)
	}
	laptop.send(http.MethodDelete, "/api/results/1", "", http.StatusNotFound)
	laptop.send(http.MethodPost, "/api/session", `{"username":"admin","password":""}`, http.StatusUnauthorized)

	if results := get[resultPage](phone, "/api/results").Results; len(results) != 1 {
		t.Errorf("its own device sees %+v", results)
	}
}

func TestPublicResults(t *testing.T) {
	url := newServer(t, auth.Options{PublicResults: true})
	phone, laptop := newBrowser(t, url), newBrowser(t, url)
	phone.send(http.MethodPost, "/api/results", measured, http.StatusCreated)

	if results := get[resultPage](laptop, "/api/results").Results; len(results) != 1 {
		t.Errorf("another device sees %+v", results)
	}
	laptop.send(http.MethodDelete, "/api/results/1", "", http.StatusNoContent)
}

func TestDeviceIDsStaySecret(t *testing.T) {
	b := newBrowser(t, newServer(t, auth.Options{}))
	_, header := b.send(http.MethodPost, "/api/results", measured, http.StatusCreated)
	cookie, err := http.ParseSetCookie(header.Get("Set-Cookie"))
	if err != nil {
		t.Fatal(err)
	}
	if body, _ := b.send(http.MethodGet, "/api/results", "", http.StatusOK); strings.Contains(body, cookie.Value) {
		t.Errorf("%s is in %s", cookie.Value, body)
	}
}

func TestBadRequests(t *testing.T) {
	b := newBrowser(t, newServer(t, auth.Options{}))
	tests := map[string]struct{ method, path, body string }{
		"not JSON":       {http.MethodPost, "/api/results", "fast"},
		"negative speed": {http.MethodPost, "/api/results", `{"download":-1}`},
		"unknown field":  {http.MethodPost, "/api/results", `{"speed":1}`},
		"too much":       {http.MethodPost, "/api/results", `{"speed":"` + strings.Repeat("a", maxBodySize) + `"}`},
		"negative curve": {http.MethodPost, "/api/results", `{"trace":{"upload":{"ping":[-1]}}}`},
		"odd page":       {http.MethodGet, "/api/results?before=now", ""},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			b.t = t
			b.send(test.method, test.path, test.body, http.StatusBadRequest)
		})
	}
}

func TestNamesNeedTheToken(t *testing.T) {
	const token = "0123456789abcdefghij"
	named := strings.TrimSuffix(measured, "}") + `,"name":"office"}`
	b := newBrowser(t, newServer(t, auth.Options{Token: token}))

	for _, wrong := range []string{"", "0123456789abcdefghiX"} {
		b.header.Set(auth.TokenHeader, wrong)
		if get[session](b, "/api/session").TokenAccepted {
			t.Errorf("accepted %q", wrong)
		}
		b.send(http.MethodPost, "/api/results", named, http.StatusForbidden)
	}
	b.header.Set(auth.TokenHeader, token)
	if got := get[session](b, "/api/session"); !got.TokenAccepted || got.SignedIn {
		t.Errorf("got %+v", got)
	}
	b.send(http.MethodPost, "/api/results", named, http.StatusCreated)
	b.send(http.MethodPost, "/api/results",
		strings.Replace(named, "office", strings.Repeat("ż", maxNameLength+1), 1), http.StatusBadRequest)
	if results := get[resultPage](b, "/api/results").Results; len(results) != 1 || results[0].Name != "office" {
		t.Errorf("got %+v", results)
	}

	b = newBrowser(t, newServer(t, auth.Options{}))
	b.send(http.MethodPost, "/api/results", named, http.StatusForbidden)
}

func TestAFloodOfResultsIsStopped(t *testing.T) {
	b := newBrowser(t, newServer(t, auth.Options{}))
	for range 30 {
		b.send(http.MethodPost, "/api/results", measured, http.StatusCreated)
	}
	b.send(http.MethodPost, "/api/results", measured, http.StatusTooManyRequests)
	if total := get[resultPage](b, "/api/results").Total; total != 30 {
		t.Errorf("saved %d", total)
	}
}

func TestPagesOfResults(t *testing.T) {
	b := newBrowser(t, newServer(t, auth.Options{}))
	for range listPageSize + 1 {
		b.send(http.MethodPost, "/api/results", measured, http.StatusCreated)
	}
	first := get[resultPage](b, "/api/results")
	second := get[resultPage](b, "/api/results?before=2")
	if len(first.Results) != listPageSize || first.Total != listPageSize+1 {
		t.Errorf("first %d of %d", len(first.Results), first.Total)
	}
	if len(second.Results) != 1 || second.Total != listPageSize+1 {
		t.Errorf("then %d of %d", len(second.Results), second.Total)
	}
}

func TestExport(t *testing.T) {
	const token = "0123456789abcdefghij"
	b := newBrowser(t, newServer(t, auth.Options{Token: token}))
	b.header.Set(auth.TokenHeader, token)
	const count = exportPageSize + 1
	for range count {
		b.send(http.MethodPost, "/api/results", measured, http.StatusCreated)
	}

	body, _ := b.send(http.MethodGet, "/api/results.csv", "", http.StatusOK)
	lines := strings.Split(strings.TrimSpace(body), "\n")
	if len(lines) != count+1 {
		t.Fatalf("got %d lines for %d results", len(lines), count)
	}
	if last := lines[count]; !strings.HasSuffix(last, ",127.0.0.1,940.00,930.00,1.50,0.20,12.00,8.00,") {
		t.Errorf("the oldest result is %q", last)
	}
}

type breakingWriter struct {
	http.ResponseWriter

	db *sql.DB
}

func (w breakingWriter) Write(p []byte) (int, error) {
	_ = w.db.Close()
	return w.ResponseWriter.Write(p)
}

func TestAnExportThatFailsHalfwayIsCutOff(t *testing.T) {
	app, db := newApp(t, auth.Options{PublicResults: true}, slog.DiscardHandler)
	for range exportPageSize {
		if _, err := app.History.Save(t.Context(), history.Client{}, history.Measurement{}, nil); err != nil {
			t.Fatal(err)
		}
	}
	handler := app.Handler()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.ServeHTTP(breakingWriter{w, db}, r)
	}))
	t.Cleanup(server.Close)

	response, err := http.Get(server.URL + "/api/results.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if body, err := io.ReadAll(response.Body); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("got %v and a file that ends with %q", err, body[max(0, len(body)-20):])
	}
}

func TestAClientThatLeavesIsNotAnError(t *testing.T) {
	var logged bytes.Buffer
	app, _ := newApp(t, auth.Options{}, slog.NewTextHandler(&logged, nil))
	ctx, leave := context.WithCancel(t.Context())
	leave()
	r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/results", nil)
	app.Handler().ServeHTTP(httptest.NewRecorder(), r)
	if logged.Len() > 0 {
		t.Errorf("logged %s", logged.String())
	}
}

func TestOtherSitesCannotChangeAnything(t *testing.T) {
	b := newBrowser(t, newServer(t, auth.Options{}))
	b.header.Set("Origin", "https://evil.example")
	b.send(http.MethodPost, "/api/results", measured, http.StatusForbidden)
}

func TestPage(t *testing.T) {
	b := newBrowser(t, newServer(t, auth.Options{}))

	body, header := b.send(http.MethodGet, "/", "", http.StatusOK)
	if !strings.Contains(body, "Goodput") || header.Get("Cache-Control") != "no-cache" {
		t.Errorf("got %q, cached %q", body, header.Get("Cache-Control"))
	}
	_, header = b.send(http.MethodGet, "/assets/index-1a.js", "", http.StatusOK)
	if !strings.Contains(header.Get("Cache-Control"), "immutable") {
		t.Errorf("assets are cached %q", header.Get("Cache-Control"))
	}
	b.send(http.MethodGet, "/api/unknown", "", http.StatusNotFound)
	b.send(http.MethodGet, "/healthz", "", http.StatusOK)
}
