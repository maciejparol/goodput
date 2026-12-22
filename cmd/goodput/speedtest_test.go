package main

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/maciejparol/goodput/internal/auth"
	"github.com/maciejparol/goodput/internal/clientip"
	"github.com/maciejparol/goodput/internal/database"
	"github.com/maciejparol/goodput/internal/history"
	"github.com/maciejparol/goodput/internal/measure"
	"github.com/maciejparol/goodput/internal/server"
	"github.com/maciejparol/goodput/internal/speedtest"
)

const token = "0123456789abcdefghij"

func environment(token string) func(string) string {
	return func(name string) string { return map[string]string{"GOODPUT_TOKEN": token}[name] }
}

func TestParseTest(t *testing.T) {
	for _, args := range [][]string{
		{"--name", "office", "--json", "https://speed.example.com/goodput"},
		{"https://speed.example.com/goodput", "--json", "--name= office "},
	} {
		c, err := parseTest(args, environment(token))
		if err != nil {
			t.Fatal(err)
		}
		if c.name != "office" || !c.json || c.server.String() != "https://speed.example.com/goodput" {
			t.Errorf("%v: got %+v", args, c)
		}
	}
}

func TestParseTestRefuses(t *testing.T) {
	for name, args := range map[string][]string{
		"nothing":       {},
		"two addresses": {"http://a", "http://b"},
		"no scheme":     {"speed.example.com"},
		"odd flag":      {"--fast", "http://a"},
		"help":          {"--help"},
		"no token":      {"--name", "office", "http://a"},
	} {
		if _, err := parseTest(args, environment("")); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func startServer(t *testing.T) (string, *history.Store) {
	t.Helper()
	db, err := database.Open(t.Context(), filepath.Join(t.TempDir(), "goodput.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	log := slog.New(slog.DiscardHandler)
	clients := clientip.NewResolver(nil)
	app := server.Server{
		History: history.NewStore(db),
		Auth:    auth.New(db, auth.Options{Token: token}, clients),
		Clients: clients,
		Measure: measure.NewHandler(50, log),
		Page:    fstest.MapFS{},
		Version: "test",
		Log:     log,
	}
	s := httptest.NewServer(app.Handler())
	t.Cleanup(s.Close)
	return s.URL, app.History
}

func TestTestSavesItsResult(t *testing.T) {
	address, store := startServer(t)
	c, err := parseTest([]string{address, "--json", "--name", "office"}, environment(token))
	if err != nil {
		t.Fatal(err)
	}
	c.durations = speedtest.Durations{Latency: 100 * time.Millisecond, Throughput: 600 * time.Millisecond}
	var out strings.Builder
	if err := c.run(t.Context(), &out, io.Discard); err != nil {
		t.Fatal(err)
	}

	var printed history.Measurement
	if err := json.Unmarshal([]byte(out.String()), &printed); err != nil {
		t.Fatalf("%q: %v", out.String(), err)
	}
	results, err := store.Results(t.Context(), history.Viewer{SeesAll: true}, history.Page{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Measurement != printed || results[0].Name != "office" ||
		!results[0].HasTrace || !strings.HasPrefix(results[0].UserAgent, "Goodput (") {
		t.Errorf("printed %+v, saved %+v", printed, results)
	}
}

func TestTestFollowsARedirect(t *testing.T) {
	address, store := startServer(t)
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, address+r.URL.RequestURI(), http.StatusMovedPermanently)
	}))
	t.Cleanup(redirect.Close)
	c, err := parseTest([]string{redirect.URL, "--name", "office"}, environment(token))
	if err != nil {
		t.Fatal(err)
	}
	c.durations = speedtest.Durations{Latency: 100 * time.Millisecond, Throughput: 600 * time.Millisecond}
	if err := c.run(t.Context(), io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	results, err := store.Results(t.Context(), history.Viewer{SeesAll: true}, history.Page{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Name != "office" {
		t.Errorf("saved %+v", results)
	}
}

func TestTheTokenStaysWithItsHost(t *testing.T) {
	var asked atomic.Bool
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { asked.Store(true) }))
	t.Cleanup(other.Close)
	elsewhere := strings.Replace(other.URL, "127.0.0.1", "localhost", 1)
	redirect := httptest.NewServer(http.RedirectHandler(elsewhere, http.StatusFound))
	t.Cleanup(redirect.Close)
	c, err := parseTest([]string{redirect.URL}, environment(token))
	if err != nil {
		t.Fatal(err)
	}
	if err := c.run(t.Context(), io.Discard, io.Discard); err == nil || !strings.Contains(err.Error(), "another host") {
		t.Errorf("got %v", err)
	}
	if asked.Load() {
		t.Error("the other host was asked")
	}
}

func TestARedirectedSaveFails(t *testing.T) {
	redirect := httptest.NewServer(http.RedirectHandler("/elsewhere", http.StatusMovedPermanently))
	t.Cleanup(redirect.Close)
	c, err := parseTest([]string{redirect.URL}, environment(""))
	if err != nil {
		t.Fatal(err)
	}
	if err := c.save(t.Context(), history.Measurement{}, history.Trace{}); err == nil {
		t.Error("a result that was not saved is not reported")
	}
}

func TestTestChecksTheServerFirst(t *testing.T) {
	address, _ := startServer(t)
	signIn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "<title>Sign in</title>")
	}))
	t.Cleanup(signIn.Close)
	for want, args := range map[string][]string{
		"does not accept": {address, "--name", "office"},
		"is not Goodput":  {signIn.URL},
		"404":             {address + "/elsewhere"},
	} {
		c, err := parseTest(args, environment("another-token-0123456789"))
		if err != nil {
			t.Fatal(err)
		}
		if err := c.run(t.Context(), io.Discard, io.Discard); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("wanted %q, got %v", want, err)
		}
	}
}

func TestFormat(t *testing.T) {
	for want, got := range map[string]string{
		"1.00 Gbps": formatSpeed(999.6e6),
		"612 Mbps":  formatSpeed(612.4e6),
		"19.1 Mbps": formatSpeed(19.1e6),
		"4.70 Mbps": formatSpeed(4.7e6),
		"3.1 ms":    formatMs(3.1),
		"24 ms":     formatMs(24.4),
	} {
		if got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	}
}
