package history

import (
	"database/sql"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/maciejparol/goodput/internal/database"
)

const laptop, phone = "laptop-id", "phone-id"

var (
	administrator = Viewer{SeesAll: true}
	phoneOwner    = Viewer{DeviceID: phone}
)

func newStore(t *testing.T) *Store {
	t.Helper()
	db, err := database.Open(t.Context(), filepath.Join(t.TempDir(), "goodput.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewStore(db)
}

func save(t *testing.T, s *Store, device string, download float64) Result {
	t.Helper()
	result, err := s.Save(t.Context(), Client{DeviceID: device}, Measurement{Download: download}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func list(t *testing.T, s *Store, viewer Viewer, page Page) []Result {
	t.Helper()
	results, err := s.Results(t.Context(), viewer, page)
	if err != nil {
		t.Fatal(err)
	}
	return results
}

func TestSavedResultComesBackWhole(t *testing.T) {
	s := newStore(t)
	want, err := s.Save(t.Context(),
		Client{Name: "office", DeviceID: laptop, Address: "fd00::1", UserAgent: "Firefox/145.0"},
		Measurement{Download: 940e6, Upload: 930e6, Ping: 1.5, Jitter: 0.25, DownloadPing: 12, UploadPing: 8}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := list(t, s, administrator, Page{Limit: 10}); !slices.Equal(got, []Result{want}) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestViewersSeeTheirOwnResults(t *testing.T) {
	s := newStore(t)
	laptops := save(t, s, laptop, 1)
	phones := save(t, s, phone, 2)

	if got := list(t, s, administrator, Page{Limit: 10}); !slices.Equal(got, []Result{phones, laptops}) {
		t.Errorf("the administrator sees %+v", got)
	}
	if got := list(t, s, phoneOwner, Page{Limit: 10}); !slices.Equal(got, []Result{phones}) {
		t.Errorf("the phone sees %+v", got)
	}
	for viewer, want := range map[Viewer]int{administrator: 2, phoneOwner: 1} {
		if got, err := s.Count(t.Context(), viewer); err != nil || got != want {
			t.Errorf("%+v counts %d, %v", viewer, got, err)
		}
	}
}

func TestOwnResultsAreFoundByIndex(t *testing.T) {
	var id, parent, unused int
	var plan string
	err := newStore(t).db.QueryRowContext(t.Context(), "EXPLAIN QUERY PLAN "+deviceResults,
		sql.Named("device", phone), sql.Named("before", 1), sql.Named("limit", 1),
	).Scan(&id, &parent, &unused, &plan)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(plan, "INDEX results_by_device (device_id=? AND id<?)") {
		t.Errorf("the plan is %q", plan)
	}
}

func TestPagesGoFromNewestToOldest(t *testing.T) {
	s := newStore(t)
	for i := range 5 {
		save(t, s, laptop, float64(i))
	}
	first := list(t, s, administrator, Page{Limit: 3})
	second := list(t, s, administrator, Page{Limit: 3, Before: first[2].ID})

	var got []float64
	for _, result := range slices.Concat(first, second) {
		got = append(got, result.Download)
	}
	if want := []float64{4, 3, 2, 1, 0}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDelete(t *testing.T) {
	s := newStore(t)
	laptops := save(t, s, laptop, 1)
	phones := save(t, s, phone, 2)

	if err := s.Delete(t.Context(), phoneOwner, laptops.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("deleting another device's result: %v", err)
	}
	if err := s.Delete(t.Context(), phoneOwner, phones.ID); err != nil {
		t.Fatal(err)
	}
	if got := list(t, s, administrator, Page{Limit: 10}); !slices.Equal(got, []Result{laptops}) {
		t.Errorf("left with %+v", got)
	}
}
