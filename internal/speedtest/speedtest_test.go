package speedtest

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"testing"
	"time"

	"github.com/maciejparol/goodput/internal/measure"
)

func options(t *testing.T, maxStreams int) (Options, *[]Phase) {
	t.Helper()
	handler := measure.NewHandler(maxStreams, slog.New(slog.DiscardHandler))
	mux := http.NewServeMux()
	mux.HandleFunc("/speed/api/measure/ping", handler.Ping)
	mux.HandleFunc("/speed/api/measure/download", handler.Download)
	mux.HandleFunc("/speed/api/measure/upload", handler.Upload)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	address, err := url.Parse(server.URL + "/speed/")
	if err != nil {
		t.Fatal(err)
	}
	phases := &[]Phase{}
	return Options{
		Server:    address,
		Client:    server.Client(),
		Durations: Durations{Latency: 200 * ms, Throughput: time.Second, Warmup: 300 * ms, Settle: 10 * ms},
		OnPhase:   func(phase Phase) { *phases = append(*phases, phase) },
	}, phases
}

func TestRun(t *testing.T) {
	o, phases := options(t, 50)
	m, trace, err := Run(t.Context(), o)
	if err != nil {
		t.Fatal(err)
	}
	if min(m.Download, m.Upload, m.Ping, m.DownloadPing, m.UploadPing) <= 0 {
		t.Errorf("got %+v", m)
	}
	if len(trace.Download.Speed) == 0 || len(trace.Upload.Ping) == 0 || trace.Validate() != nil {
		t.Errorf("got %+v", trace)
	}
	if !slices.Equal(*phases, []Phase{Ping, Download, Upload}) {
		t.Errorf("went through %v", *phases)
	}
}

func TestRunOnABusyServer(t *testing.T) {
	for _, free := range []int{0, 2} {
		o, _ := options(t, free)
		if _, _, err := Run(t.Context(), o); !errors.Is(err, ErrBusy) {
			t.Errorf("with %d free streams: %v", free, err)
		}
	}
}

func TestRunWithoutDataFails(t *testing.T) {
	handler := measure.NewHandler(50, slog.New(slog.DiscardHandler))
	mux := http.NewServeMux()
	mux.HandleFunc("/api/measure/ping", handler.Ping)
	mux.HandleFunc("/api/measure/download", handler.Ping)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	o, _ := options(t, 50)
	address, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	o.Server = address
	if m, _, err := Run(t.Context(), o); !errors.Is(err, ErrInterrupted) {
		t.Errorf("got %+v, %v", m, err)
	}
}

func TestPingDelayVaries(t *testing.T) {
	delays := map[time.Duration]bool{}
	for range 100 {
		delay := pingDelay()
		if delay < 25*ms || delay >= 75*ms {
			t.Fatalf("waits %s", delay)
		}
		delays[delay] = true
	}
	if len(delays) == 1 {
		t.Error("always waits the same")
	}
}

func TestRunStops(t *testing.T) {
	o, _ := options(t, 50)
	ctx, cancel := context.WithTimeout(t.Context(), 400*ms)
	defer cancel()
	if _, _, err := Run(ctx, o); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got %v", err)
	}
}
