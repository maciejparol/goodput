package speedtest

import (
	"slices"
	"testing"
	"time"
)

const (
	ms            = time.Millisecond
	megabitPerSec = 125_000
)

func TestResultLeavesTheWarmupOut(t *testing.T) {
	m := newMeter()
	m.record(0, sample{0, 0}, 0)
	m.record(0, sample{10, time.Second}, time.Second)
	m.record(0, sample{20, 2 * time.Second}, 2*time.Second)
	m.record(0, sample{20 + 3*megabitPerSec, 5 * time.Second}, 5*time.Second)
	if got := m.result(2*time.Second, 5*time.Second); got != 1e6 {
		t.Errorf("got %f", got)
	}
}

func TestResultAddsStreamsEachOnItsOwnClock(t *testing.T) {
	m := newMeter()
	m.record(0, sample{0, 0}, 0)
	m.record(1, sample{500, 900 * time.Second}, 0)
	m.record(0, sample{megabitPerSec, time.Second}, time.Second)
	m.record(1, sample{500 + 4*megabitPerSec, 902 * time.Second}, 2*time.Second)
	if got := m.result(0, 2*time.Second); got != 3e6 {
		t.Errorf("got %f", got)
	}
}

func TestResultCountsTheTimeOfAStall(t *testing.T) {
	m := newMeter()
	m.record(0, sample{0, 0}, 0)
	m.record(0, sample{4 * megabitPerSec, 4 * time.Second}, 4*time.Second)
	if got := m.result(0, 5500*ms); got != 1e6 {
		t.Errorf("before the stall counts: %f", got)
	}
	if got := m.result(0, 8*time.Second); got != 0.5e6 {
		t.Errorf("stalled: %f", got)
	}
}

func TestResultOfNothingIsZero(t *testing.T) {
	m := newMeter()
	m.record(0, sample{1000, 10 * ms}, 10*ms)
	if got := m.result(0, time.Second); got != 0 {
		t.Errorf("got %f", got)
	}
}

func TestCurve(t *testing.T) {
	m := newMeter()
	m.record(0, sample{500, 7000 * ms}, 1100*ms)
	m.record(0, sample{500 + 100*125, 7100 * ms}, 1200*ms)
	m.record(0, sample{500 + 400*125, 7200 * ms}, 1300*ms)
	if got := m.curve(1000*ms, 100*ms, 1350*ms); !slices.Equal(got, []float64{0, 1e6, 3e6}) {
		t.Errorf("got %v", got)
	}
}

func TestCurveOfAStallIsZero(t *testing.T) {
	m := newMeter()
	m.record(0, sample{0, 0}, 0)
	m.record(0, sample{megabitPerSec, time.Second}, time.Second)
	if got := m.curve(0, time.Second, 4*time.Second); !slices.Equal(got, []float64{1e6, 0, 0, 0}) {
		t.Errorf("got %v", got)
	}
}

func TestLatency(t *testing.T) {
	if got := median([]float64{2, 1, 90, 3, 2}); got != 2 {
		t.Errorf("median %f", got)
	}
	if got := median([]float64{4, 1, 3, 2}); got != 2.5 {
		t.Errorf("median of an even count %f", got)
	}
	if got := meanDifference([]float64{1, 4, 2}); got != 2.5 {
		t.Errorf("mean difference %f", got)
	}
}

func TestPingCurve(t *testing.T) {
	got := pingCurve([]roundTrip{{1010 * ms, 2}, {1050 * ms, 90}, {1090 * ms, 3}, {1150 * ms, 7.04}}, 1000*ms, 100*ms)
	if !slices.Equal(got, []float64{3, 7}) {
		t.Errorf("got %v", got)
	}
	got = pingCurve([]roundTrip{{50 * ms, 5}, {350 * ms, 300}}, 0, 100*ms)
	if !slices.Equal(got, []float64{5, 300, 300, 300}) {
		t.Errorf("while waiting: %v", got)
	}
}
