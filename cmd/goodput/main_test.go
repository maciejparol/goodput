package main

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/maciejparol/goodput/internal/config"
)

func TestUnknownCommandDoesNotStartTheServer(t *testing.T) {
	t.Setenv("GOODPUT_ADDRESS", "nowhere")
	if err := run([]string{"hash-pasword"}, io.Discard); err == nil || !strings.Contains(err.Error(), "hash-pasword") {
		t.Errorf("got %v", err)
	}
}

func TestStoppingLetsARequestFinish(t *testing.T) {
	arrived, release := make(chan struct{}), make(chan struct{})
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(arrived)
		<-release
		if r.Context().Err() != nil {
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(t.Context())
	stopped := make(chan error, 1)
	go func() { stopped <- serveHTTP(ctx, listener, handler, slog.New(slog.DiscardHandler)) }()

	status := make(chan int, 1)
	go func() {
		response, err := http.Get("http://" + listener.Addr().String())
		if err != nil {
			status <- 0
			return
		}
		_ = response.Body.Close()
		status <- response.StatusCode
	}()
	<-arrived
	stop()
	for {
		conn, err := net.Dial("tcp", listener.Addr().String())
		if err != nil {
			break
		}
		_ = conn.Close()
	}
	close(release)

	if got := <-status; got != http.StatusOK {
		t.Errorf("the request got %d", got)
	}
	if err := <-stopped; err != nil {
		t.Errorf("stopped with %v", err)
	}
}

func TestHealthcheck(t *testing.T) {
	healthy := true
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if !healthy {
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer server.Close()
	address := server.Listener.Addr().String()
	_, port, err := net.SplitHostPort(address)
	if err != nil {
		t.Fatal(err)
	}

	for _, address := range []string{address, ":" + port, "0.0.0.0:" + port} {
		if err := healthcheck(t.Context(), config.Config{Address: address}); err != nil {
			t.Errorf("%s: %v", address, err)
		}
	}
	if err := healthcheck(t.Context(), config.Config{Address: "[::1]:" + port}); err == nil {
		t.Error("the host of the address is ignored")
	}

	healthy = false
	if err := healthcheck(t.Context(), config.Config{Address: address}); err == nil {
		t.Error("an unhealthy server passed")
	}
}
