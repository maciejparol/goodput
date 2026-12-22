package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"runtime"
	"strings"
	"time"

	"github.com/maciejparol/goodput/internal/auth"
	"github.com/maciejparol/goodput/internal/history"
	"github.com/maciejparol/goodput/internal/speedtest"
)

const (
	requestTimeout = 10 * time.Second
	maxReplySize   = 64 << 10
	maxRedirects   = 10
)

type testCommand struct {
	server *url.URL
	name   string
	json   bool
	token  string

	durations speedtest.Durations
	client    *http.Client
}

func parseTest(args []string, getenv func(string) string) (testCommand, error) {
	c := testCommand{token: getenv("GOODPUT_TOKEN"), durations: speedtest.Standard}
	flags := flag.NewFlagSet("test", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&c.name, "name", "", "")
	flags.BoolVar(&c.json, "json", false, "")

	var addresses []string
	for len(args) > 0 {
		if err := flags.Parse(args); err != nil {
			return c, fmt.Errorf("%w, see goodput test --help", err)
		}
		args = flags.Args()
		if len(args) > 0 {
			addresses, args = append(addresses, args[0]), args[1:]
		}
	}
	if len(addresses) != 1 {
		return c, errors.New("give one address to test, see goodput test --help")
	}

	var err error
	c.server, err = url.Parse(addresses[0])
	if err != nil || c.server.Host == "" || c.server.Scheme != "http" && c.server.Scheme != "https" {
		return c, fmt.Errorf("%q is not an address such as https://speed.example.com", addresses[0])
	}
	c.name = strings.TrimSpace(c.name)
	if c.name != "" && c.token == "" {
		return c, errors.New("--name needs GOODPUT_TOKEN, the same as on the server")
	}
	c.client = &http.Client{Transport: userAgent{http.DefaultTransport}, CheckRedirect: checkRedirect}
	return c, nil
}

func (c testCommand) run(ctx context.Context, out, progress io.Writer) error {
	var err error
	if c.server, err = c.findServer(ctx); err != nil {
		return err
	}
	m, trace, err := speedtest.Run(ctx, speedtest.Options{
		Server:    c.server,
		Client:    c.client,
		Durations: c.durations,
		OnPhase:   func(phase speedtest.Phase) { _, _ = fmt.Fprintf(progress, "Measuring %s...\n", phase) },
	})
	if err != nil {
		return err
	}
	if err := c.print(out, m); err != nil {
		return err
	}
	if err := c.save(ctx, m, trace); err != nil {
		return fmt.Errorf("the result was not saved: %w", err)
	}
	return nil
}

func (c testCommand) findServer(ctx context.Context) (*url.URL, error) {
	var session struct {
		Version       *string `json:"version"`
		TokenAccepted bool    `json:"tokenAccepted"`
	}
	body, answeredBy, err := c.request(ctx, http.MethodGet, "session", nil)
	if err != nil {
		return nil, err
	}
	if json.Unmarshal(body, &session) != nil || session.Version == nil {
		return nil, fmt.Errorf("%s is not Goodput, or asks to sign in first", c.server.Redacted())
	}
	if c.name != "" && !session.TokenAccepted {
		return nil, errors.New("the server does not accept this GOODPUT_TOKEN, so it would not take the name")
	}
	return answeredBy.JoinPath("..", ".."), nil
}

func checkRedirect(next *http.Request, via []*http.Request) error {
	first := via[0]
	switch {
	case first.Method != http.MethodGet:
		return http.ErrUseLastResponse
	case next.URL.Hostname() != first.URL.Hostname():
		return errors.New("redirected to another host, give an address that answers without it")
	case first.URL.Scheme == "https" && next.URL.Scheme != "https":
		return errors.New("redirected from HTTPS to HTTP")
	case len(via) >= maxRedirects:
		return errors.New("too many redirects")
	}
	return nil
}

func (c testCommand) save(ctx context.Context, m history.Measurement, trace history.Trace) error {
	body, err := json.Marshal(struct {
		history.Measurement

		Trace history.Trace `json:"trace"`
		Name  string        `json:"name,omitempty"`
	}{m, trace, c.name})
	if err != nil {
		return err
	}
	_, _, err = c.request(ctx, http.MethodPost, "results", body)
	return err
}

func (c testCommand) request(ctx context.Context, method, path string, body []byte) ([]byte, *url.URL, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	address := c.server.JoinPath("api", path) //nolint:gosec // path is a constant
	r, err := http.NewRequestWithContext(ctx, method, address.String(), bytes.NewReader(body))
	if err != nil {
		return nil, nil, err
	}
	if c.token != "" {
		r.Header.Set(auth.TokenHeader, c.token)
	}
	response, err := c.client.Do(r)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = response.Body.Close() }()
	reply, err := io.ReadAll(io.LimitReader(response.Body, maxReplySize))
	if err != nil {
		return nil, nil, err
	}
	if response.StatusCode >= http.StatusMultipleChoices {
		return nil, nil, fmt.Errorf("%s answered %s", r.URL.Redacted(), response.Status)
	}
	return reply, response.Request.URL, nil
}

func (c testCommand) print(out io.Writer, m history.Measurement) error {
	if c.json {
		return json.NewEncoder(out).Encode(m)
	}
	_, err := fmt.Fprintf(out, "Ping      %s\nDownload  %s, ping %s\nUpload    %s, ping %s\n",
		formatMs(m.Ping),
		formatSpeed(m.Download), formatMs(m.DownloadPing),
		formatSpeed(m.Upload), formatMs(m.UploadPing))
	return err
}

func formatMs(ms float64) string {
	if ms < 10 {
		return fmt.Sprintf("%.1f ms", ms)
	}
	return fmt.Sprintf("%.0f ms", ms)
}

func formatSpeed(bitsPerSecond float64) string {
	value, unit := bitsPerSecond/1e6, "Mbps"
	if value >= 999.5 {
		value, unit = value/1e3, "Gbps"
	}
	switch {
	case value < 9.995:
		return fmt.Sprintf("%.2f %s", value, unit)
	case value < 99.95:
		return fmt.Sprintf("%.1f %s", value, unit)
	default:
		return fmt.Sprintf("%.0f %s", value, unit)
	}
}

type userAgent struct{ http.RoundTripper }

func (u userAgent) RoundTrip(r *http.Request) (*http.Response, error) {
	system := map[string]string{"darwin": "Macintosh", "windows": "Windows"}[runtime.GOOS]
	if system == "" {
		system = "Linux"
	}
	r = r.Clone(r.Context())
	r.Header.Set("User-Agent", fmt.Sprintf("Goodput (%s; %s) %s", system, runtime.GOARCH, version))
	return u.RoundTripper.RoundTrip(r)
}
