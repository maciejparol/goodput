package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/maciejparol/goodput/frontend"
	"github.com/maciejparol/goodput/internal/auth"
	"github.com/maciejparol/goodput/internal/clientip"
	"github.com/maciejparol/goodput/internal/config"
	"github.com/maciejparol/goodput/internal/database"
	"github.com/maciejparol/goodput/internal/history"
	"github.com/maciejparol/goodput/internal/measure"
	"github.com/maciejparol/goodput/internal/server"
)

var version = "dev"

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "goodput:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	switch {
	case len(args) == 0:
		return withSettings(serve)
	case args[0] == "test":
		return runTest(args[1:], out)
	case asksForHelp(args):
		_, err := io.WriteString(out, help)
		return err
	case args[0] == "version" || args[0] == "--version":
		_, err := fmt.Fprintln(out, version)
		return err
	case args[0] == "healthcheck":
		return withSettings(healthcheck)
	case args[0] == "hash-password":
		return hashPassword(os.Stdin, out, os.Stderr)
	default:
		return fmt.Errorf("unknown command %q, see goodput --help", args[0])
	}
}

func runTest(args []string, out io.Writer) error {
	command, err := parseTest(args, os.Getenv)
	if errors.Is(err, flag.ErrHelp) {
		_, err := io.WriteString(out, testHelp)
		return err
	}
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return command.run(ctx, out, os.Stderr)
}

func withSettings(command func(context.Context, config.Config) error) error {
	settings, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return command(ctx, settings)
}

func serve(ctx context.Context, settings config.Config) error {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: settings.LogLevel}))

	db, err := database.Open(ctx, settings.Database)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	store := history.NewStore(db)
	go cleanUpRegularly(ctx, store, settings, log)

	clients := clientip.NewResolver(settings.TrustedProxies)
	app := server.Server{
		History: store,
		Auth: auth.New(db, auth.Options{
			Username:      settings.Username,
			PasswordHash:  settings.PasswordHash,
			Header:        settings.AuthHeader,
			PublicResults: settings.PublicResults,
			Token:         settings.Token,
		}, clients),
		Clients: clients,
		Measure: measure.NewHandler(settings.MaxStreams, log),
		Page:    frontend.Files(),
		Version: version,
		Log:     log,
	}

	listener, err := new(net.ListenConfig).Listen(ctx, "tcp", settings.Address)
	if err != nil {
		return err
	}
	log.InfoContext(ctx, "listening", "address", listener.Addr().String(), "version", version)
	return serveHTTP(ctx, listener, app.Handler(), log)
}

func serveHTTP(ctx context.Context, listener net.Listener, handler http.Handler, log *slog.Logger) error {
	httpServer := &http.Server{
		Handler:     handler,
		ReadTimeout: 10 * time.Second,
		IdleTimeout: 2 * time.Minute,
		ErrorLog:    slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}

	failed := make(chan error, 1)
	go func() { failed <- httpServer.Serve(listener) }()

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	log.InfoContext(ctx, "stopping")
	shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdown); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("stop: %w", err)
	}
	return nil
}

func healthcheck(ctx context.Context, settings config.Config) error {
	host, port, err := net.SplitHostPort(settings.Address)
	if err != nil {
		return fmt.Errorf("GOODPUT_ADDRESS: %w", err)
	}
	if address, err := netip.ParseAddr(host); host == "" || err == nil && address.IsUnspecified() {
		host = "localhost"
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	url := "http://" + net.JoinHostPort(host, port) + "/healthz"
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	client := http.Client{Transport: &http.Transport{}}
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("answered %s", response.Status)
	}
	return nil
}
