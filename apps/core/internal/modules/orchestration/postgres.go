package orchestration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresRepository stores AI tasks, attempts and provider policy.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository constructs a PostgreSQL orchestration repository.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

const aiTaskColumns = `id::text, conversation_id::text, kind, status, provider, model, input, output,
	error, attempts, max_attempts, timeout_ms, created_at, started_at, completed_at, updated_at`

func scanAITask(row pgx.Row) (*AITask, error) {
	var t AITask
	var inputRaw, outputRaw []byte
	err := row.Scan(&t.ID, &t.ConversationID, &t.Kind, &t.Status, &t.Provider, &t.Model,
		&inputRaw, &outputRaw, &t.Error, &t.Attempts, &t.MaxAttempts, &t.TimeoutMS,
		&t.CreatedAt, &t.StartedAt, &t.CompletedAt, &t.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scan AI task: %w", err)
	}
	t.Input = map[string]any{}
	t.Output = map[string]any{}
	if len(inputRaw) > 0 {
		_ = json.Unmarshal(inputRaw, &t.Input)
	}
	if len(outputRaw) > 0 {
		_ = json.Unmarshal(outputRaw, &t.Output)
	}
	return &t, nil
}

func (r *PostgresRepository) CreateTask(ctx context.Context, task *AITask) error {
	input, _ := json.Marshal(task.Input)
	output, _ := json.Marshal(task.Output)
	_, err := r.pool.Exec(ctx, `
		INSERT INTO ai_tasks (id, conversation_id, kind, status, provider, model, input, output,
			error, attempts, max_attempts, timeout_ms, created_at, started_at, completed_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7::jsonb, $8::jsonb, $9, $10, $11, $12, $13, $14, $15, $16)`,
		task.ID, task.ConversationID, task.Kind, task.Status, task.Provider, task.Model,
		string(input), string(output), task.Error, task.Attempts, task.MaxAttempts, task.TimeoutMS,
		task.CreatedAt, task.StartedAt, task.CompletedAt, task.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create AI task: %w", err)
	}
	return nil
}

func (r *PostgresRepository) UpdateTask(ctx context.Context, task *AITask) error {
	input, _ := json.Marshal(task.Input)
	output, _ := json.Marshal(task.Output)
	tag, err := r.pool.Exec(ctx, `
		UPDATE ai_tasks SET status=$2, provider=$3, model=$4, input=$5::jsonb, output=$6::jsonb,
			error=$7, attempts=$8, started_at=$9, completed_at=$10, updated_at=$11
		WHERE id::text = $1`,
		task.ID, task.Status, task.Provider, task.Model, string(input), string(output),
		task.Error, task.Attempts, task.StartedAt, task.CompletedAt, task.UpdatedAt)
	if err != nil {
		return fmt.Errorf("update AI task: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) GetTask(ctx context.Context, id string) (*AITask, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+aiTaskColumns+` FROM ai_tasks WHERE id::text = $1`, id)
	return scanAITask(row)
}

func (r *PostgresRepository) ListTasks(ctx context.Context, conversationID, status string, limit int) ([]AITask, error) {
	query := `SELECT ` + aiTaskColumns + ` FROM ai_tasks WHERE 1=1`
	args := []any{}
	argN := 1
	if conversationID != "" {
		query += fmt.Sprintf(" AND conversation_id::text = $%d", argN)
		args = append(args, conversationID)
		argN++
	}
	if status != "" && status != "all" {
		query += fmt.Sprintf(" AND status = $%d", argN)
		args = append(args, status)
		argN++
	}
	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d", argN)
	args = append(args, limit)
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list AI tasks: %w", err)
	}
	defer rows.Close()
	out := make([]AITask, 0)
	for rows.Next() {
		t, err := scanAITask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) AddAttempt(ctx context.Context, attempt Attempt) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO ai_task_attempts (id, task_id, attempt, provider, model, status, error_code, error_message, latency_ms, created_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, $8, $9, $10)`,
		attempt.ID, attempt.TaskID, attempt.Attempt, attempt.Provider, attempt.Model,
		attempt.Status, attempt.ErrorCode, attempt.ErrorMessage, attempt.LatencyMS, attempt.CreatedAt)
	if err != nil {
		return fmt.Errorf("add AI task attempt: %w", err)
	}
	return nil
}

func (r *PostgresRepository) ListAttempts(ctx context.Context, taskID string) ([]Attempt, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, task_id::text, attempt, provider, model, status, error_code, error_message, latency_ms, created_at
		FROM ai_task_attempts WHERE task_id::text = $1 ORDER BY attempt ASC`, taskID)
	if err != nil {
		return nil, fmt.Errorf("list AI task attempts: %w", err)
	}
	defer rows.Close()
	out := make([]Attempt, 0)
	for rows.Next() {
		var a Attempt
		if err := rows.Scan(&a.ID, &a.TaskID, &a.Attempt, &a.Provider, &a.Model, &a.Status,
			&a.ErrorCode, &a.ErrorMessage, &a.LatencyMS, &a.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan AI task attempt: %w", err)
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

const providerColumns = `id::text, name, kind, base_url, api_key_env, models, enabled, priority, created_at, updated_at`

func scanProvider(row pgx.Row) (*ProviderConfig, error) {
	var p ProviderConfig
	var modelsRaw []byte
	err := row.Scan(&p.ID, &p.Name, &p.Kind, &p.BaseURL, &p.APIKeyEnv, &modelsRaw,
		&p.Enabled, &p.Priority, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scan provider config: %w", err)
	}
	p.Models = []string{}
	if len(modelsRaw) > 0 {
		_ = json.Unmarshal(modelsRaw, &p.Models)
	}
	return &p, nil
}

func (r *PostgresRepository) ListProviders(ctx context.Context) ([]ProviderConfig, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+providerColumns+` FROM provider_configs ORDER BY priority ASC, name ASC`)
	if err != nil {
		return nil, fmt.Errorf("list provider configs: %w", err)
	}
	defer rows.Close()
	out := make([]ProviderConfig, 0)
	for rows.Next() {
		p, err := scanProvider(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) UpsertProvider(ctx context.Context, provider *ProviderConfig) (*ProviderConfig, error) {
	modelsRaw, _ := json.Marshal(provider.Models)
	now := time.Now().UTC()
	if provider.ID == "" {
		row := r.pool.QueryRow(ctx, `
			INSERT INTO provider_configs (name, kind, base_url, api_key_env, models, enabled, priority, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5::jsonb, $6, $7, $8, $8)
			ON CONFLICT (name) DO UPDATE SET kind=EXCLUDED.kind, base_url=EXCLUDED.base_url,
				api_key_env=EXCLUDED.api_key_env, models=EXCLUDED.models, enabled=EXCLUDED.enabled,
				priority=EXCLUDED.priority, updated_at=EXCLUDED.updated_at
			RETURNING `+providerColumns,
			provider.Name, provider.Kind, provider.BaseURL, provider.APIKeyEnv, string(modelsRaw),
			provider.Enabled, provider.Priority, now)
		return scanProvider(row)
	}
	row := r.pool.QueryRow(ctx, `
		UPDATE provider_configs SET name=$2, kind=$3, base_url=$4, api_key_env=$5, models=$6::jsonb,
			enabled=$7, priority=$8, updated_at=$9
		WHERE id::text = $1
		RETURNING `+providerColumns,
		provider.ID, provider.Name, provider.Kind, provider.BaseURL, provider.APIKeyEnv,
		string(modelsRaw), provider.Enabled, provider.Priority, now)
	p, err := scanProvider(row)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			return nil, fmt.Errorf("update provider config: %w", err)
		}
		return nil, err
	}
	return p, nil
}

func (r *PostgresRepository) DeleteProvider(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM provider_configs WHERE id::text = $1`, id)
	if err != nil {
		return fmt.Errorf("delete provider config: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
