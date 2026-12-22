package speedtest

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"
	"time"
)

const ms = time.Millisecond

type cases struct {
	Throughput []struct {
		Name    string
		Warmup  time.Duration
		Now     time.Duration
		Samples []struct {
			Stream int
			At     time.Duration
			Bytes  int64
			Now    time.Duration
		}
		Speed float64
		Curve *struct {
			From     time.Duration
			Interval time.Duration
			Speeds   []float64
		}
	}
	Latency []struct {
		Name       string
		From       time.Duration
		Interval   time.Duration
		RoundTrips []struct {
			At time.Duration
			Ms float64
		}
		Ping   float64
		Jitter float64
		Curve  []float64
	}
}

func readCases(t *testing.T) cases {
	t.Helper()
	content, err := os.ReadFile("testdata/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var c cases
	if err := json.Unmarshal(content, &c); err != nil {
		t.Fatal(err)
	}
	if len(c.Throughput) == 0 || len(c.Latency) == 0 {
		t.Fatal("no cases")
	}
	return c
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func TestThroughput(t *testing.T) {
	for _, c := range readCases(t).Throughput {
		t.Run(c.Name, func(t *testing.T) {
			m := newMeter()
			for _, s := range c.Samples {
				m.record(s.Stream, sample{bytes: s.Bytes, at: s.At * ms}, s.Now*ms)
			}
			if got := m.result(c.Warmup*ms, c.Now*ms); !near(got, c.Speed) {
				t.Errorf("speed %f, want %f", got, c.Speed)
			}
			if c.Curve == nil {
				return
			}
			if got := m.curve(c.Curve.From*ms, c.Curve.Interval*ms, c.Now*ms); !slices.Equal(got, c.Curve.Speeds) {
				t.Errorf("curve %v, want %v", got, c.Curve.Speeds)
			}
		})
	}
}

func TestLatency(t *testing.T) {
	for _, c := range readCases(t).Latency {
		t.Run(c.Name, func(t *testing.T) {
			var roundTrips []roundTrip
			for _, trip := range c.RoundTrips {
				roundTrips = append(roundTrips, roundTrip{at: trip.At * ms, ms: trip.Ms})
			}
			if got := median(times(roundTrips)); !near(got, c.Ping) {
				t.Errorf("ping %f, want %f", got, c.Ping)
			}
			if got := meanDifference(times(roundTrips)); !near(got, c.Jitter) {
				t.Errorf("jitter %f, want %f", got, c.Jitter)
			}
			if got := pingCurve(roundTrips, c.From*ms, c.Interval*ms); !slices.Equal(got, c.Curve) {
				t.Errorf("curve %v, want %v", got, c.Curve)
			}
		})
	}
}
