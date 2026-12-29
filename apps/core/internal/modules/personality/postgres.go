package personality

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresRepository stores versioned adaptive personality profiles.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository constructs a PostgreSQL personality repository.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func scanProfile(row pgx.Row) (*Profile, error) {
	var p Profile
	var raw []byte
	err := row.Scan(&p.ID, &p.Version, &raw, &p.Active, &p.CreatedBy, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scan personality profile: %w", err)
	}
	p.Adaptive = DefaultAdaptive()
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &p.Adaptive); err != nil {
			return nil, fmt.Errorf("decode adaptive profile: %w", err)
		}
	}
	return &p, nil
}

const profileColumns = `id::text, version, adaptive, is_active, created_by, created_at`

func (r *PostgresRepository) GetActive(ctx context.Context) (*Profile, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+profileColumns+` FROM personality_profiles WHERE is_active ORDER BY version DESC LIMIT 1`)
	return scanProfile(row)
}

func (r *PostgresRepository) ListVersions(ctx context.Context) ([]Profile, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+profileColumns+` FROM personality_profiles ORDER BY version DESC`)
	if err != nil {
		return nil, fmt.Errorf("list personality profiles: %w", err)
	}
	defer rows.Close()
	out := make([]Profile, 0)
	for rows.Next() {
		p, err := scanProfile(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) CreateVersion(ctx context.Context, adaptive AdaptiveProfile, createdBy string) (*Profile, error) {
	raw, err := json.Marshal(adaptive)
	if err != nil {
		return nil, ErrInvalid
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin personality version: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	var next int
	if err := tx.QueryRow(ctx, `SELECT COALESCE(MAX(version), 0) + 1 FROM personality_profiles`).Scan(&next); err != nil {
		return nil, fmt.Errorf("next personality version: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE personality_profiles SET is_active = FALSE`); err != nil {
		return nil, fmt.Errorf("deactivate personality profiles: %w", err)
	}
	row := tx.QueryRow(ctx, `
		INSERT INTO personality_profiles (version, adaptive, is_active, created_by)
		VALUES ($1, $2::jsonb, TRUE, $3)
		RETURNING `+profileColumns, next, string(raw), createdBy)
	p, err := scanProfile(row)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit personality version: %w", err)
	}
	return p, nil
}

func (r *PostgresRepository) Activate(ctx context.Context, version int) (*Profile, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin personality activate: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if _, err := tx.Exec(ctx, `UPDATE personality_profiles SET is_active = (version = $1)`, version); err != nil {
		return nil, fmt.Errorf("activate personality profile: %w", err)
	}
	row := tx.QueryRow(ctx, `SELECT `+profileColumns+` FROM personality_profiles WHERE version = $1`, version)
	p, err := scanProfile(row)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit personality activate: %w", err)
	}
	return p, nil
}
