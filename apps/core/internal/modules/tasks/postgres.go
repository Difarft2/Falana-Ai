package tasks

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresRepository stores background tasks and lifecycle events.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository constructs a PostgreSQL task repository.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

const taskColumns = `id::text, type, status, payload, result, attempts, max_attempts, run_at,
	started_at, finished_at, error, cancel_requested, created_by, parent_task_id::text, created_at, updated_at`

func scanTask(row pgx.Row) (*Task, error) {
	var t Task
	var payloadRaw, resultRaw []byte
	err := row.Scan(&t.ID, &t.Type, &t.Status, &payloadRaw, &resultRaw, &t.Attempts, &t.MaxAttempts,
		&t.RunAt, &t.StartedAt, &t.FinishedAt, &t.Error, &t.CancelRequested, &t.CreatedBy,
		&t.ParentTaskID, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scan task: %w", err)
	}
	t.Payload = map[string]any{}
	t.Result = map[string]any{}
	if len(payloadRaw) > 0 {
		_ = json.Unmarshal(payloadRaw, &t.Payload)
	}
	if len(resultRaw) > 0 {
		_ = json.Unmarshal(resultRaw, &t.Result)
	}
	return &t, nil
}

func (r *PostgresRepository) Create(ctx context.Context, task *Task) error {
	payload, err := json.Marshal(task.Payload)
	if err != nil {
		return fmt.Errorf("encode task payload: %w", err)
	}
	result, err := json.Marshal(task.Result)
	if err != nil {
		return fmt.Errorf("encode task result: %w", err)
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO background_tasks (id, type, status, payload, result, attempts, max_attempts,
			run_at, started_at, finished_at, error, cancel_requested, created_by, parent_task_id, created_at, updated_at)
		VALUES ($1::uuid, $2, $3, $4::jsonb, $5::jsonb, $6, $7, $8, $9, $10, $11, $12, $13, $14::uuid, $15, $16)`,
		task.ID, task.Type, task.Status, string(payload), string(result), task.Attempts, task.MaxAttempts,
		task.RunAt, task.StartedAt, task.FinishedAt, task.Error, task.CancelRequested,
		task.CreatedBy, task.ParentTaskID, task.CreatedAt, task.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create task: %w", err)
	}
	return nil
}

func (r *PostgresRepository) Get(ctx context.Context, id string) (*Task, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+taskColumns+` FROM background_tasks WHERE id::text = $1`, id)
	return scanTask(row)
}

func (r *PostgresRepository) List(ctx context.Context, filter Filter) ([]Task, error) {
	query := `SELECT ` + taskColumns + ` FROM background_tasks WHERE 1=1`
	args := []any{}
	argN := 1
	if filter.Status != "" && filter.Status != "all" {
		query += fmt.Sprintf(" AND status = $%d", argN)
		args = append(args, filter.Status)
		argN++
	}
	if filter.Type != "" {
		query += fmt.Sprintf(" AND type = $%d", argN)
		args = append(args, filter.Type)
		argN++
	}
	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d", argN)
	args = append(args, filter.Limit)
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	defer rows.Close()
	out := make([]Task, 0)
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) ClaimDue(ctx context.Context, now time.Time, limit int) ([]Task, error) {
	rows, err := r.pool.Query(ctx, `
		UPDATE background_tasks SET status = 'running', attempts = attempts + 1,
			started_at = $1, updated_at = $1
		WHERE id IN (
			SELECT id FROM background_tasks
			WHERE status IN ('queued', 'scheduled') AND run_at <= $1
			ORDER BY run_at ASC FOR UPDATE SKIP LOCKED LIMIT $2
		)
		RETURNING `+taskColumns, now, limit)
	if err != nil {
		return nil, fmt.Errorf("claim due tasks: %w", err)
	}
	defer rows.Close()
	out := make([]Task, 0)
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) Update(ctx context.Context, task *Task) error {
	result, err := json.Marshal(task.Result)
	if err != nil {
		return fmt.Errorf("encode task result: %w", err)
	}
	tag, err := r.pool.Exec(ctx, `
		UPDATE background_tasks SET status=$2, result=$3::jsonb, attempts=$4, run_at=$5,
			started_at=$6, finished_at=$7, error=$8, cancel_requested=$9, updated_at=$10
		WHERE id::text = $1`,
		task.ID, task.Status, string(result), task.Attempts, task.RunAt,
		task.StartedAt, task.FinishedAt, task.Error, task.CancelRequested, task.UpdatedAt)
	if err != nil {
		return fmt.Errorf("update task: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) AddEvent(ctx context.Context, event Event) error {
	detail, err := json.Marshal(event.Detail)
	if err != nil {
		return fmt.Errorf("encode task event: %w", err)
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO background_task_events (id, task_id, event_type, detail, created_at)
		VALUES ($1::uuid, $2::uuid, $3, $4::jsonb, $5)`,
		event.ID, event.TaskID, event.EventType, string(detail), event.CreatedAt)
	if err != nil {
		return fmt.Errorf("add task event: %w", err)
	}
	return nil
}

func (r *PostgresRepository) ListEvents(ctx context.Context, taskID string) ([]Event, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, task_id::text, event_type, detail, created_at
		FROM background_task_events WHERE task_id::text = $1 ORDER BY created_at ASC`, taskID)
	if err != nil {
		return nil, fmt.Errorf("list task events: %w", err)
	}
	defer rows.Close()
	out := make([]Event, 0)
	for rows.Next() {
		var e Event
		var raw []byte
		if err := rows.Scan(&e.ID, &e.TaskID, &e.EventType, &raw, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan task event: %w", err)
		}
		e.Detail = map[string]any{}
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, &e.Detail)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) RequeueStale(ctx context.Context, cutoff, now time.Time) (int, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE background_tasks
		SET status = CASE WHEN attempts < max_attempts THEN 'scheduled' ELSE 'failed' END,
		    run_at = CASE WHEN attempts < max_attempts THEN $2 ELSE run_at END,
		    finished_at = CASE WHEN attempts < max_attempts THEN finished_at ELSE $2 END,
		    error = CASE WHEN attempts < max_attempts THEN error ELSE 'stale running task expired' END,
		    updated_at = $2
		WHERE status = 'running' AND started_at IS NOT NULL AND started_at < $1`, cutoff, now)
	if err != nil {
		return 0, fmt.Errorf("recover stale tasks: %w", err)
	}
	return int(tag.RowsAffected()), nil
}
