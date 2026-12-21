package history

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

const maxTracePoints = 100

type Curves struct {
	Speed []float64 `json:"speed"`
	Ping  []float64 `json:"ping"`
}

type Trace struct {
	Download Curves `json:"download"`
	Upload   Curves `json:"upload"`
}

func (t Trace) Validate() error {
	for _, curve := range [][]float64{t.Download.Speed, t.Download.Ping, t.Upload.Speed, t.Upload.Ping} {
		if len(curve) > maxTracePoints {
			return fmt.Errorf("a curve cannot have more than %d points", maxTracePoints)
		}
		for _, value := range curve {
			if value < 0 {
				return errors.New("a curve cannot be negative")
			}
		}
	}
	return nil
}

func saveTrace(ctx context.Context, tx *sql.Tx, id int64, trace Trace) error {
	curves, err := json.Marshal(trace)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO traces (result_id, curves) VALUES (?, ?)", id, string(curves))
	return err
}

func (s *Store) Trace(ctx context.Context, viewer Viewer, id int64) (Trace, error) {
	var curves string
	err := s.db.QueryRowContext(ctx, `
		SELECT curves
		FROM traces JOIN results ON results.id = traces.result_id
		WHERE results.id = ? AND (? OR device_id = ?)`,
		id, viewer.SeesAll, viewer.DeviceID,
	).Scan(&curves)
	if errors.Is(err, sql.ErrNoRows) {
		return Trace{}, ErrNotFound
	}
	if err != nil {
		return Trace{}, fmt.Errorf("read trace: %w", err)
	}
	var trace Trace
	if err := json.Unmarshal([]byte(curves), &trace); err != nil {
		return Trace{}, fmt.Errorf("read trace: %w", err)
	}
	return trace, nil
}

func (s *Store) DeleteTraces(ctx context.Context, before time.Time) (int64, error) {
	outcome, err := s.db.ExecContext(ctx, `
		DELETE FROM traces
		WHERE result_id IN (SELECT id FROM results WHERE created_at < ?)`,
		before.UnixMilli())
	if err != nil {
		return 0, fmt.Errorf("delete traces: %w", err)
	}
	return outcome.RowsAffected()
}
