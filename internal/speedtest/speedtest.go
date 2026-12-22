package speedtest

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	mathrand "math/rand/v2"
	"net/http"
	"net/url"
	"time"

	"github.com/coder/websocket"

	"github.com/maciejparol/goodput/internal/history"
	"github.com/maciejparol/goodput/internal/measure"
)

const (
	streams = 4

	connectTimeout = 10 * time.Second
	pingInterval   = 50 * time.Millisecond
	sampleInterval = 100 * time.Millisecond
	traceInterval  = 250 * time.Millisecond

	readBufferSize = 64 << 10
	chunkSize      = 256 << 10
)

var (
	ErrBusy        = errors.New("too many tests are running, try again in a minute")
	ErrInterrupted = errors.New("the connection broke")
	errNoReply     = errors.New("the server does not answer pings")
)

type Phase string

const (
	Ping     Phase = "ping"
	Download Phase = "download"
	Upload   Phase = "upload"
)

type Durations struct {
	Latency    time.Duration
	Throughput time.Duration
	Warmup     time.Duration
	Settle     time.Duration
}

var Standard = Durations{
	Latency:    2500 * time.Millisecond,
	Throughput: 10 * time.Second,
	Warmup:     2 * time.Second,
	Settle:     500 * time.Millisecond,
}

type Options struct {
	Server    *url.URL
	Client    *http.Client
	Durations Durations
	OnPhase   func(Phase)
}

type test struct {
	Options

	epoch   time.Time
	latency latency
	fail    context.CancelCauseFunc
}

func Run(ctx context.Context, options Options) (history.Measurement, history.Trace, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	t := &test{Options: options, epoch: time.Now(), fail: cancel}
	m, trace, err := t.run(ctx)
	if err != nil {
		return history.Measurement{}, history.Trace{}, err
	}
	return m, trace, nil
}

func (t *test) run(ctx context.Context) (history.Measurement, history.Trace, error) {
	var m history.Measurement
	var trace history.Trace

	t.OnPhase(Ping)
	if err := t.startPinging(ctx); err != nil {
		return m, trace, err
	}
	if err := wait(ctx, t.Durations.Latency); err != nil {
		return m, trace, err
	}
	idle := times(t.latency.all())
	m.Ping, m.Jitter = median(idle), meanDifference(idle)

	t.OnPhase(Download)
	var err error
	if m.Download, m.DownloadPing, trace.Download, err = t.throughput(ctx, "download", t.download); err != nil {
		return m, trace, err
	}
	if err := wait(ctx, t.Durations.Settle); err != nil {
		return m, trace, err
	}
	t.OnPhase(Upload)
	m.Upload, m.UploadPing, trace.Upload, err = t.throughput(ctx, "upload", t.upload)
	return m, trace, err
}

func (t *test) now() time.Duration { return time.Since(t.epoch) }

func (t *test) startPinging(ctx context.Context) error {
	conn, err := t.connect(ctx, "ping")
	if err != nil {
		return err
	}
	replied := make(chan struct{})
	go func() {
		defer func() { _ = conn.CloseNow() }()
		t.failWith(ctx, t.ping(ctx, conn, replied))
	}()
	select {
	case <-replied:
		return nil
	case <-ctx.Done():
		return context.Cause(ctx)
	case <-time.After(connectTimeout):
		return errNoReply
	}
}

func (t *test) ping(ctx context.Context, conn *websocket.Conn, replied chan<- struct{}) error {
	for first := true; ; first = false {
		sentAt := time.Now()
		if err := conn.Write(ctx, websocket.MessageText, []byte("ping")); err != nil {
			return err
		}
		if _, _, err := conn.Read(ctx); err != nil {
			return err
		}
		t.latency.record(roundTrip{at: t.now(), ms: float64(time.Since(sentAt)) / float64(time.Millisecond)})
		if first {
			close(replied)
		}
		if err := wait(ctx, pingDelay()); err != nil {
			return err
		}
	}
}

func pingDelay() time.Duration {
	return pingInterval/2 + mathrand.N(pingInterval) //nolint:gosec // not a secret
}

type streamFunc func(ctx context.Context, conn *websocket.Conn, record func(sample)) error

func (t *test) throughput(
	ctx context.Context, endpoint string, run streamFunc,
) (speed, ping float64, curves history.Curves, err error) {
	streamCtx, stop := context.WithCancel(ctx)
	defer stop()

	meter := newMeter()
	t.latency.restart()
	start := t.now()
	for id := range streams {
		go func() {
			conn, err := t.connect(streamCtx, endpoint)
			if err != nil {
				t.failWith(streamCtx, err)
				return
			}
			defer func() { _ = conn.CloseNow() }()
			t.failWith(streamCtx, run(streamCtx, conn, func(s sample) { meter.record(id, s, t.now()) }))
		}()
	}
	if err := wait(ctx, t.Durations.Throughput); err != nil {
		return 0, 0, history.Curves{}, err
	}

	now := t.now()
	roundTrips := t.latency.all()
	speed = meter.result(t.Durations.Warmup, now)
	if len(roundTrips) == 0 || speed == 0 {
		return 0, 0, history.Curves{}, ErrInterrupted
	}
	points := int(t.Durations.Throughput / traceInterval)
	speeds, pings := meter.curve(start, traceInterval, now), pingCurve(roundTrips, start, traceInterval)
	return speed, median(times(roundTrips)), history.Curves{
		Speed: speeds[:min(len(speeds), points)],
		Ping:  pings[:min(len(pings), points)],
	}, nil
}

func (t *test) download(ctx context.Context, conn *websocket.Conn, record func(sample)) error {
	buffer := make([]byte, readBufferSize)
	var bytes int64
	reportedAt := -sampleInterval
	for {
		_, message, err := conn.Reader(ctx)
		if err != nil {
			return err
		}
		for {
			n, err := message.Read(buffer)
			bytes += int64(n)
			if at := t.now(); at-reportedAt >= sampleInterval {
				reportedAt = at
				record(sample{bytes: bytes, at: at})
			}
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				return err
			}
		}
	}
}

func (t *test) upload(ctx context.Context, conn *websocket.Conn, record func(sample)) error {
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		chunk := make([]byte, chunkSize)
		_, _ = rand.Read(chunk)
		for {
			if err := conn.Write(ctx, websocket.MessageBinary, chunk); err != nil {
				return
			}
		}
	}()
	for {
		_, message, err := conn.Read(ctx)
		if err != nil {
			_ = conn.CloseNow()
			<-stopped
			return err
		}
		var report measure.Report
		if err := json.Unmarshal(message, &report); err != nil {
			return fmt.Errorf("read a report: %w", err)
		}
		record(sample{bytes: report.Bytes, at: time.Duration(report.Micros) * time.Microsecond})
	}
}

func (t *test) connect(ctx context.Context, endpoint string) (*websocket.Conn, error) {
	dialCtx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	address := t.Server.JoinPath("api", "measure", endpoint) //nolint:gosec // endpoint is a constant
	conn, response, err := websocket.Dial(dialCtx, address.String(), &websocket.DialOptions{HTTPClient: t.Client})
	if response != nil && response.Body != nil {
		_ = response.Body.Close()
	}
	if err != nil {
		return nil, fmt.Errorf("open a WebSocket: %w", err)
	}
	conn.SetReadLimit(-1)
	return conn, nil
}

func (t *test) failWith(ctx context.Context, err error) {
	if err == nil || ctx.Err() != nil {
		return
	}
	if websocket.CloseStatus(err) == websocket.StatusTryAgainLater {
		err = ErrBusy
	} else {
		err = fmt.Errorf("%w: %w", ErrInterrupted, err)
	}
	t.fail(err)
}

func wait(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return context.Cause(ctx)
	case <-timer.C:
		return nil
	}
}
