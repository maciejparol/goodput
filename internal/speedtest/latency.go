package speedtest

import (
	"math"
	"slices"
	"sync"
	"time"
)

type roundTrip struct {
	at time.Duration
	ms float64
}

type latency struct {
	mu         sync.Mutex
	roundTrips []roundTrip
}

func (l *latency) record(trip roundTrip) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.roundTrips = append(l.roundTrips, trip)
}

func (l *latency) restart() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.roundTrips = nil
}

func (l *latency) all() []roundTrip {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.roundTrips)
}

func times(roundTrips []roundTrip) []float64 {
	ms := make([]float64, len(roundTrips))
	for i, trip := range roundTrips {
		ms[i] = trip.ms
	}
	return ms
}

func median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := slices.Sorted(slices.Values(values))
	middle := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[middle]
	}
	return (sorted[middle-1] + sorted[middle]) / 2
}

func meanDifference(values []float64) float64 {
	if len(values) < 2 {
		return 0
	}
	var total float64
	for i, value := range values[1:] {
		total += math.Abs(value - values[i])
	}
	return total / float64(len(values)-1)
}

func pingCurve(roundTrips []roundTrip, from, interval time.Duration) []float64 {
	curve := []float64{}
	for len(roundTrips) > 0 {
		index := int((roundTrips[0].at - from) / interval)
		end := from + time.Duration(index+1)*interval
		count := slices.IndexFunc(roundTrips, func(trip roundTrip) bool { return trip.at >= end })
		if count < 0 {
			count = len(roundTrips)
		}
		ping := math.Round(median(times(roundTrips[:count]))*10) / 10
		for len(curve) <= index {
			curve = append(curve, ping)
		}
		roundTrips = roundTrips[count:]
	}
	return curve
}
