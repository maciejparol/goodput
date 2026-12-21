package main

import (
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/maciejparol/goodput/internal/config"
	"github.com/maciejparol/goodput/internal/database"
	"github.com/maciejparol/goodput/internal/history"
)

func TestCleanUp(t *testing.T) {
	tests := map[string]struct {
		settings        config.Config
		results, traces int
	}{
		"everything is kept": {config.Config{}, 3, 3},
		"charts go first":    {config.Config{ChartDays: 30, ResultDays: 365}, 2, 1},
		"only charts":        {config.Config{ChartDays: 30}, 3, 1},
		"charts of results":  {config.Config{ResultDays: 30}, 1, 1},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			db, err := database.Open(t.Context(), filepath.Join(t.TempDir(), "goodput.db"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = db.Close() })
			store := history.NewStore(db)
			for _, days := range []int{0, 31, 366} {
				result, err := store.Save(t.Context(), history.Client{}, history.Measurement{}, &history.Trace{})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := db.ExecContext(t.Context(), "UPDATE results SET created_at = ? WHERE id = ?",
					time.Now().AddDate(0, 0, -days).UnixMilli(), result.ID); err != nil {
					t.Fatal(err)
				}
			}

			cleanUp(t.Context(), store, test.settings, slog.New(slog.DiscardHandler))

			var results, traces int
			if err := db.QueryRowContext(t.Context(),
				"SELECT (SELECT count(*) FROM results), (SELECT count(*) FROM traces)",
			).Scan(&results, &traces); err != nil {
				t.Fatal(err)
			}
			if results != test.results || traces != test.traces {
				t.Errorf("left with %d results and %d traces", results, traces)
			}
		})
	}
}
