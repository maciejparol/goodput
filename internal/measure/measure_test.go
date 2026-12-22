package measure

import (
	"bytes"
	"compress/flate"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func newServer(t *testing.T) string {
	t.Helper()
	h := NewHandler(1, slog.New(slog.DiscardHandler))
	mux := http.NewServeMux()
	mux.HandleFunc("/download", h.Download)
	mux.HandleFunc("/upload", h.Upload)
	mux.HandleFunc("/ping", h.Ping)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server.URL
}

func dial(t *testing.T, url string) *websocket.Conn {
	t.Helper()
	conn, _, err := websocket.Dial(t.Context(), url, nil)
	if err != nil {
		t.Fatalf("dial %s: %v", url, err)
	}
	conn.SetReadLimit(maxMessageSize)
	t.Cleanup(func() { _ = conn.CloseNow() })
	return conn
}

func echo(t *testing.T, conn *websocket.Conn, want string) {
	t.Helper()
	if err := conn.Write(t.Context(), websocket.MessageText, []byte(want)); err != nil {
		t.Fatalf("write: %v", err)
	}
	_, got, err := conn.Read(t.Context())
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(got) != want {
		t.Errorf("sent %q, got %q back", want, got)
	}
}

func readReport(t *testing.T, conn *websocket.Conn) Report {
	t.Helper()
	_, message, err := conn.Read(t.Context())
	if err != nil {
		t.Fatalf("read report: %v", err)
	}
	var report Report
	if err := json.Unmarshal(message, &report); err != nil {
		t.Fatalf("decode report %q: %v", message, err)
	}
	return report
}

func TestUploadReportsTheBytesThatArrived(t *testing.T) {
	conn := dial(t, newServer(t)+"/upload")

	const messages, size = 5, 300_000
	for range messages {
		if err := conn.Write(t.Context(), websocket.MessageBinary, make([]byte, size)); err != nil {
			t.Fatalf("write: %v", err)
		}
	}

	var previous Report
	for previous.Bytes < messages*size {
		report := readReport(t, conn)
		if report.Bytes < previous.Bytes || report.Micros <= previous.Micros {
			t.Fatalf("report went backwards: %+v after %+v", report, previous)
		}
		previous = report
	}
	if previous.Bytes != messages*size {
		t.Errorf("reported %d bytes, sent %d", previous.Bytes, messages*size)
	}
}

func TestUploadCountsAMessageBeforeItIsComplete(t *testing.T) {
	conn := dial(t, newServer(t)+"/upload")

	message, err := conn.Writer(t.Context(), websocket.MessageBinary)
	if err != nil {
		t.Fatalf("open message: %v", err)
	}
	const part = 100_000
	if _, err := message.Write(make([]byte, part)); err != nil {
		t.Fatalf("write part: %v", err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	for ctx.Err() == nil {
		if readReport(t, conn).Bytes > 0 {
			return
		}
	}
	t.Error("the unfinished message was never counted")
}

func TestDownloadGrowsItsMessages(t *testing.T) {
	conn := dial(t, newServer(t)+"/download")

	var largest int
	for range 200 {
		kind, message, err := conn.Read(t.Context())
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		if kind != websocket.MessageBinary {
			t.Fatalf("got a %v message", kind)
		}
		if len(message) < largest {
			t.Fatalf("message shrank from %d to %d bytes", largest, len(message))
		}
		largest = len(message)
	}
	if largest != maxMessageSize {
		t.Errorf("messages stopped growing at %d bytes", largest)
	}
}

func TestPayloadDoesNotCompress(t *testing.T) {
	payload := NewHandler(1, slog.New(slog.DiscardHandler)).payload
	var compressed bytes.Buffer
	w, err := flate.NewWriter(&compressed, flate.BestCompression)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if compressed.Len() < len(payload) {
		t.Errorf("%d bytes compressed to %d", len(payload), compressed.Len())
	}
}

func TestPingEchoes(t *testing.T) {
	conn := dial(t, newServer(t)+"/ping")
	echo(t, conn, "1")
	echo(t, conn, "2")
}

func TestStreamsAreLimited(t *testing.T) {
	url := newServer(t)
	echo(t, dial(t, url+"/ping"), "1")

	_, _, err := dial(t, url+"/ping").Read(t.Context())
	if got := websocket.CloseStatus(err); got != websocket.StatusTryAgainLater {
		t.Errorf("the second stream ended with %v: %v", got, err)
	}
}

func TestOtherOriginsAreRefused(t *testing.T) {
	_, response, err := websocket.Dial(t.Context(), newServer(t)+"/download", &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": {"https://evil.example"}},
	})
	if err == nil {
		t.Fatal("a page on another origin opened a stream")
	}
	if response.StatusCode != http.StatusForbidden {
		t.Errorf("refused with %d", response.StatusCode)
	}
}
