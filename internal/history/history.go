package history

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"
)

var ErrNotFound = errors.New("not found")

const (
	selectResults = `
		SELECT id, name, device_id, created_at, address, user_agent,
		       download, upload, ping, jitter, download_ping, upload_ping,
		       EXISTS (SELECT 1 FROM traces WHERE result_id = results.id)
		FROM results
		WHERE id < :before`
	newestFirst = `
		ORDER BY id DESC
		LIMIT :limit`

	everyResult   = selectResults + newestFirst
	deviceResults = selectResults + " AND device_id = :device" + newestFirst
)

type Measurement struct {
	Download     float64 `json:"download"`
	Upload       float64 `json:"upload"`
	Ping         float64 `json:"ping"`
	Jitter       float64 `json:"jitter"`
	DownloadPing float64 `json:"downloadPing"`
	UploadPing   float64 `json:"uploadPing"`
}

type Client struct {
	Name      string `json:"name"`
	DeviceID  string `json:"-"`
	Address   string `json:"address"`
	UserAgent string `json:"userAgent"`
}

type Result struct {
	Measurement
	Client

	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	HasTrace  bool      `json:"hasTrace"`
}

type Viewer struct {
	DeviceID string
	SeesAll  bool
}

type Page struct {
	Before int64
	Limit  int
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Save(ctx context.Context, client Client, m Measurement, trace *Trace) (Result, error) {
	result := Result{
		Measurement: m,
		Client:      client,
		CreatedAt:   time.Now().UTC().Truncate(time.Millisecond),
		HasTrace:    trace != nil,
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Result{}, fmt.Errorf("save result: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	err = tx.QueryRowContext(ctx, `
		INSERT INTO results (
			name, device_id, created_at, address, user_agent,
			download, upload, ping, jitter, download_ping, upload_ping
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		RETURNING id`,
		client.Name, client.DeviceID, result.CreatedAt.UnixMilli(), client.Address, client.UserAgent,
		m.Download, m.Upload, m.Ping, m.Jitter, m.DownloadPing, m.UploadPing,
	).Scan(&result.ID)
	if err != nil {
		return Result{}, fmt.Errorf("save result: %w", err)
	}
	if trace != nil {
		if err := saveTrace(ctx, tx, result.ID, *trace); err != nil {
			return Result{}, fmt.Errorf("save trace: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return Result{}, fmt.Errorf("save result: %w", err)
	}
	return result, nil
}

func (s *Store) Results(ctx context.Context, viewer Viewer, page Page) ([]Result, error) {
	query := deviceResults
	if viewer.SeesAll {
		query = everyResult
	}
	rows, err := s.db.QueryContext(ctx, query,
		sql.Named("device", viewer.DeviceID),
		sql.Named("before", cmp.Or(page.Before, math.MaxInt64)),
		sql.Named("limit", page.Limit),
	)
	if err != nil {
		return nil, fmt.Errorf("list results: %w", err)
	}
	defer func() { _ = rows.Close() }()

	results := []Result{}
	for rows.Next() {
		var r Result
		var createdAt int64
		err := rows.Scan(
			&r.ID, &r.Name, &r.DeviceID, &createdAt, &r.Address, &r.UserAgent,
			&r.Download, &r.Upload, &r.Ping, &r.Jitter, &r.DownloadPing, &r.UploadPing,
			&r.HasTrace,
		)
		if err != nil {
			return nil, fmt.Errorf("list results: %w", err)
		}
		r.CreatedAt = time.UnixMilli(createdAt).UTC()
		results = append(results, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list results: %w", err)
	}
	return results, nil
}

func (s *Store) Count(ctx context.Context, viewer Viewer) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx,
		"SELECT count(*) FROM results WHERE ? OR device_id = ?",
		viewer.SeesAll, viewer.DeviceID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count results: %w", err)
	}
	return count, nil
}

func (s *Store) DeleteResults(ctx context.Context, before time.Time) (int64, error) {
	outcome, err := s.db.ExecContext(ctx, "DELETE FROM results WHERE created_at < ?", before.UnixMilli())
	if err != nil {
		return 0, fmt.Errorf("delete results: %w", err)
	}
	return outcome.RowsAffected()
}

func (s *Store) Delete(ctx context.Context, viewer Viewer, id int64) error {
	outcome, err := s.db.ExecContext(ctx,
		"DELETE FROM results WHERE id = ? AND (? OR device_id = ?)",
		id, viewer.SeesAll, viewer.DeviceID)
	if err != nil {
		return fmt.Errorf("delete result: %w", err)
	}
	deleted, err := outcome.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete result: %w", err)
	}
	if deleted == 0 {
		return ErrNotFound
	}
	return nil
}
