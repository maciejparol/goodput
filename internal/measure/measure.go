package measure

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

const (
	maxDuration = time.Minute

	reportInterval = 100 * time.Millisecond
	readBufferSize = 64 << 10

	minMessageSize = 16 << 10
	maxMessageSize = 1 << 20

	maxPingSize = 64
)

type Report struct {
	Bytes  int64 `json:"bytes"`
	Micros int64 `json:"micros"`
}

type Handler struct {
	payload []byte
	epoch   time.Time
	slots   chan struct{}
	log     *slog.Logger
}

func NewHandler(maxStreams int, log *slog.Logger) *Handler {
	payload := make([]byte, maxMessageSize)
	_, _ = rand.Read(payload)

	return &Handler{
		payload: payload,
		epoch:   time.Now(),
		slots:   make(chan struct{}, maxStreams),
		log:     log,
	}
}

func (h *Handler) Download(w http.ResponseWriter, r *http.Request) {
	h.serve(w, r, h.download)
}

func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	h.serve(w, r, h.upload)
}

func (h *Handler) Ping(w http.ResponseWriter, r *http.Request) {
	h.serve(w, r, h.ping)
}

func (h *Handler) serve(
	w http.ResponseWriter,
	r *http.Request,
	stream func(context.Context, *websocket.Conn) error,
) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		CompressionMode: websocket.CompressionDisabled,
	})
	if err != nil {
		h.log.WarnContext(r.Context(), "stream refused", "path", r.URL.Path, "error", err)
		return
	}
	defer func() { _ = conn.CloseNow() }()

	select {
	case h.slots <- struct{}{}:
		defer func() { <-h.slots }()
	default:
		h.log.WarnContext(r.Context(), "stream refused", "path", r.URL.Path, "error", "the limit of streams is reached")
		_ = conn.Close(websocket.StatusTryAgainLater, "too many tests are running")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), maxDuration)
	defer cancel()

	err = stream(ctx, conn)
	h.log.DebugContext(r.Context(), "stream ended", "path", r.URL.Path, "reason", err)
}

func (h *Handler) download(ctx context.Context, conn *websocket.Conn) error {
	var sent int64
	size := minMessageSize
	for {
		if err := conn.Write(ctx, websocket.MessageBinary, h.payload[:size]); err != nil {
			return fmt.Errorf("send: %w", err)
		}
		sent += int64(size)
		size = nextMessageSize(size, sent)
	}
}

func nextMessageSize(size int, sent int64) int {
	const messagesPerSize = 16
	if size < maxMessageSize && sent >= int64(size)*messagesPerSize {
		return size * 2
	}
	return size
}

func (h *Handler) upload(ctx context.Context, conn *websocket.Conn) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var received atomic.Int64
	go func() {
		defer cancel()
		h.report(ctx, conn, &received)
	}()

	conn.SetReadLimit(maxMessageSize)
	buffer := make([]byte, readBufferSize)
	for {
		_, message, err := conn.Reader(ctx)
		if err != nil {
			return fmt.Errorf("receive: %w", err)
		}
		if err := discard(message, buffer, &received); err != nil {
			return fmt.Errorf("receive: %w", err)
		}
	}
}

func (h *Handler) report(ctx context.Context, conn *websocket.Conn, received *atomic.Int64) {
	ticker := time.NewTicker(reportInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}

		message, err := json.Marshal(Report{
			Bytes:  received.Load(),
			Micros: time.Since(h.epoch).Microseconds(),
		})
		if err != nil {
			return
		}
		if err := conn.Write(ctx, websocket.MessageText, message); err != nil {
			return
		}
	}
}

func discard(r io.Reader, buffer []byte, count *atomic.Int64) error {
	for {
		n, err := r.Read(buffer)
		count.Add(int64(n))
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func (h *Handler) ping(ctx context.Context, conn *websocket.Conn) error {
	conn.SetReadLimit(maxPingSize)
	for {
		kind, message, err := conn.Read(ctx)
		if err != nil {
			return fmt.Errorf("receive: %w", err)
		}
		if err := conn.Write(ctx, kind, message); err != nil {
			return fmt.Errorf("send: %w", err)
		}
	}
}
