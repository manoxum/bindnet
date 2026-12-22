package monitor

import (
	"context"
	"database/sql"
	"time"
)

type Target struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	Kind            string     `json:"kind"`
	Target          string     `json:"target"`
	IntervalSeconds int        `json:"intervalSeconds"`
	Enabled         bool       `json:"enabled"`
	Status          string     `json:"status"`
	LastError       string     `json:"lastError"`
	LatencyMs       int        `json:"latencyMs"`
	CheckedAt       *time.Time `json:"checkedAt"`
	ChangedAt       *time.Time `json:"changedAt"`
}

type Event struct {
	TargetID string    `json:"targetId"`
	At       time.Time `json:"at"`
	Status   string    `json:"status"`
	Error    string    `json:"error"`
}

func listTargets(ctx context.Context, db *sql.DB) ([]Target, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, name, kind, target, interval_seconds, enabled, status, last_error, latency_ms, checked_at, changed_at
		FROM monitor_targets ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	targets := []Target{}
	for rows.Next() {
		var t Target
		if err := rows.Scan(&t.ID, &t.Name, &t.Kind, &t.Target, &t.IntervalSeconds, &t.Enabled, &t.Status,
			&t.LastError, &t.LatencyMs, &t.CheckedAt, &t.ChangedAt); err != nil {
			return nil, err
		}
		targets = append(targets, t)
	}
	return targets, rows.Err()
}

func recentEvents(ctx context.Context, db *sql.DB, limit int) ([]Event, error) {
	rows, err := db.QueryContext(ctx, `SELECT target_id, at, status, error FROM monitor_events ORDER BY at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	events := []Event{}
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.TargetID, &e.At, &e.Status, &e.Error); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

// recordResult grava a verificacao; quando o estado muda, grava tambem o
// evento. Devolve se mudou.
func recordResult(ctx context.Context, db *sql.DB, t Target, status, errText string, latency time.Duration) (bool, error) {
	changed := status != t.Status
	_, err := db.ExecContext(ctx, `
		UPDATE monitor_targets SET status = $2, last_error = $3, latency_ms = $4, checked_at = CURRENT_TIMESTAMP,
			changed_at = CASE WHEN $5 THEN CURRENT_TIMESTAMP ELSE changed_at END
		WHERE id = $1`, t.ID, status, errText, int(latency.Milliseconds()), changed)
	if err != nil || !changed {
		return false, err
	}
	_, err = db.ExecContext(ctx, `INSERT INTO monitor_events (target_id, status, error) VALUES ($1, $2, $3)`, t.ID, status, errText)
	return true, err
}
