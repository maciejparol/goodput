package history

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

var curves = Trace{
	Download: Curves{Speed: []float64{100e6, 900e6}, Ping: []float64{2, 40.5}},
	Upload:   Curves{Speed: []float64{50e6}, Ping: []float64{3}},
}

func saveWithTrace(t *testing.T, s *Store) Result {
	t.Helper()
	result, err := s.Save(t.Context(), Client{DeviceID: laptop}, Measurement{}, &curves)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestTraceIsSeenByThoseWhoSeeTheResult(t *testing.T) {
	s := newStore(t)
	id := saveWithTrace(t, s).ID

	for _, viewer := range []Viewer{administrator, {DeviceID: laptop}} {
		if got, err := s.Trace(t.Context(), viewer, id); err != nil || !reflect.DeepEqual(got, curves) {
			t.Errorf("%+v sees %+v, %v", viewer, got, err)
		}
	}
	if _, err := s.Trace(t.Context(), phoneOwner, id); !errors.Is(err, ErrNotFound) {
		t.Errorf("another device: %v", err)
	}
}

func TestTraceGoesWithItsResult(t *testing.T) {
	s := newStore(t)
	id := saveWithTrace(t, s).ID
	if err := s.Delete(t.Context(), administrator, id); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := s.db.QueryRowContext(t.Context(), "SELECT count(*) FROM traces").Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 0 {
		t.Errorf("%d traces are left", left)
	}
}

func TestDeleteTracesKeepsResults(t *testing.T) {
	s := newStore(t)
	old, recent := saveWithTrace(t, s), saveWithTrace(t, s)
	limit := time.Now().AddDate(0, 0, -30)
	_, err := s.db.ExecContext(t.Context(), "UPDATE results SET created_at = ? WHERE id = ?",
		limit.Add(-time.Minute).UnixMilli(), old.ID)
	if err != nil {
		t.Fatal(err)
	}

	if deleted, err := s.DeleteTraces(t.Context(), limit); err != nil || deleted != 1 {
		t.Errorf("deleted %d, %v", deleted, err)
	}
	results := list(t, s, administrator, Page{Limit: 10})
	if len(results) != 2 || results[0].ID != recent.ID || !results[0].HasTrace || results[1].HasTrace {
		t.Errorf("left with %+v", results)
	}
}

func TestValidate(t *testing.T) {
	if err := curves.Validate(); err != nil {
		t.Error(err)
	}
	for name, speed := range map[string][]float64{
		"negative": {1, -1},
		"too long": make([]float64, maxTracePoints+1),
	} {
		if err := (Trace{Upload: Curves{Speed: speed}}).Validate(); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
