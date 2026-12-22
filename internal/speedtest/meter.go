package speedtest

import (
	"math"
	"sync"
	"time"
)

const stalledAfter = 2 * time.Second

type sample struct {
	bytes int64
	at    time.Duration
}

type stream struct {
	samples   []sample
	startedAt time.Duration
	heardAt   time.Duration
}

type meter struct {
	mu      sync.Mutex
	streams map[int]*stream
}

func newMeter() *meter {
	return &meter{streams: map[int]*stream{}}
}

func (m *meter) record(id int, s sample, now time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	known := m.streams[id]
	if known == nil {
		known = &stream{startedAt: now}
		m.streams[id] = known
	}
	known.samples = append(known.samples, s)
	known.heardAt = now
}

func (m *meter) result(warmup, now time.Duration) float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	var total float64
	for _, s := range m.streams {
		total += s.speed(warmup, now)
	}
	return total
}

func (m *meter) curve(from, interval, now time.Duration) []float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	end := now
	for _, s := range m.streams {
		end = min(end, s.knownUntil(now))
	}
	speeds := []float64{}
	previous := m.bytesBy(from)
	for at := from + interval; at <= end; at += interval {
		bytes := m.bytesBy(at)
		speeds = append(speeds, math.Round((bytes-previous)*8/interval.Seconds()))
		previous = bytes
	}
	return speeds
}

func (m *meter) bytesBy(at time.Duration) float64 {
	var total float64
	for _, s := range m.streams {
		total += s.bytesBy(at)
	}
	return total
}

func (s *stream) first() sample { return s.samples[0] }
func (s *stream) last() sample  { return s.samples[len(s.samples)-1] }

func (s *stream) speed(warmup, now time.Duration) float64 {
	from, to := s.last(), s.last()
	for _, sample := range s.samples {
		if sample.at >= s.first().at+warmup {
			from = sample
			break
		}
	}
	if to.at <= from.at {
		return 0
	}
	elapsed := to.at - from.at
	if quiet := now - s.heardAt; quiet > stalledAfter {
		elapsed += quiet
	}
	return float64(to.bytes-from.bytes) * 8 / elapsed.Seconds()
}

func (s *stream) knownUntil(now time.Duration) time.Duration {
	if now-s.heardAt > stalledAfter {
		return now
	}
	return s.startedAt + s.last().at - s.first().at
}

func (s *stream) bytesBy(at time.Duration) float64 {
	at += s.first().at - s.startedAt
	previous := s.first()
	for _, next := range s.samples {
		if next.at > at {
			if next.at == previous.at || at < previous.at {
				return float64(previous.bytes)
			}
			share := float64(at-previous.at) / float64(next.at-previous.at)
			return float64(previous.bytes) + float64(next.bytes-previous.bytes)*share
		}
		previous = next
	}
	return float64(previous.bytes)
}
