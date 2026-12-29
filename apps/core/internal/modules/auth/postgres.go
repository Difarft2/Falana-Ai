package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresRepository stores owner credentials and sessions in PostgreSQL.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository constructs a PostgreSQL auth repository.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) GetCredentials(ctx context.Context) (*Credentials, error) {
	var c Credentials
	err := r.pool.QueryRow(ctx, `
		SELECT id, salt, hash, max_failures, failures, lock_until, expires_at, created_at, updated_at
		FROM owner_credentials ORDER BY id LIMIT 1`).
		Scan(&c.ID, &c.Salt, &c.Hash, &c.MaxFailures, &c.Failures, &c.LockUntil, &c.ExpiresAt, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("load owner credentials: %w", err)
	}
	return &c, nil
}

func (r *PostgresRepository) SaveCredentials(ctx context.Context, salt, hash string, maxFailures int, expiresAt time.Time) error {
	var existing int
	err := r.pool.QueryRow(ctx, `SELECT count(*) FROM owner_credentials`).Scan(&existing)
	if err != nil {
		return fmt.Errorf("check owner credentials: %w", err)
	}
	if existing > 0 {
		return ErrAlreadyConfigured
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO owner_credentials (salt, hash, max_failures, expires_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, now(), now())`, salt, hash, maxFailures, expiresAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrAlreadyConfigured
		}
		return fmt.Errorf("save owner credentials: %w", err)
	}
	return nil
}

func (r *PostgresRepository) UpdateFailures(ctx context.Context, id int64, failures int, lockUntil *time.Time) error {
	// A non-zero failures argument means "record one failed attempt", not
	// "write this previously-read counter". PostgreSQL serializes row updates,
	// preventing concurrent login failures from overwriting one another.
	_, err := r.pool.Exec(ctx, `
		UPDATE owner_credentials
		SET failures = CASE WHEN $2 = 0 THEN 0 ELSE failures + 1 END,
		    lock_until = CASE
		        WHEN $2 = 0 THEN NULL
		        WHEN failures + 1 >= max_failures THEN $3
		        ELSE NULL
		    END,
		    updated_at = now()
		WHERE id = $1`,
		id, failures, lockUntil)
	if err != nil {
		return fmt.Errorf("update owner PIN failures: %w", err)
	}
	return nil
}

func (r *PostgresRepository) CreateSession(ctx context.Context, tokenHash string, expiresAt time.Time) (*Session, error) {
	var s Session
	err := r.pool.QueryRow(ctx, `
		INSERT INTO owner_sessions (token_hash, expires_at, created_at, last_used_at)
		VALUES ($1, $2, now(), now())
		RETURNING id::text, token_hash, created_at, expires_at, last_used_at, revoked_at`,
		tokenHash, expiresAt).
		Scan(&s.ID, &s.TokenHash, &s.CreatedAt, &s.ExpiresAt, &s.LastUsedAt, &s.RevokedAt)
	if err != nil {
		return nil, fmt.Errorf("create owner session: %w", err)
	}
	return &s, nil
}

func (r *PostgresRepository) FindSession(ctx context.Context, tokenHash string) (*Session, error) {
	var s Session
	err := r.pool.QueryRow(ctx, `
		SELECT id::text, token_hash, created_at, expires_at, last_used_at, revoked_at
		FROM owner_sessions WHERE token_hash = $1`, tokenHash).
		Scan(&s.ID, &s.TokenHash, &s.CreatedAt, &s.ExpiresAt, &s.LastUsedAt, &s.RevokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find owner session: %w", err)
	}
	return &s, nil
}

func (r *PostgresRepository) TouchSession(ctx context.Context, tokenHash string, usedAt time.Time) error {
	_, err := r.pool.Exec(ctx, `UPDATE owner_sessions SET last_used_at = $2 WHERE token_hash = $1`, tokenHash, usedAt)
	return err
}

func (r *PostgresRepository) RevokeSession(ctx context.Context, tokenHash string, revokedAt time.Time) error {
	_, err := r.pool.Exec(ctx, `UPDATE owner_sessions SET revoked_at = $2 WHERE token_hash = $1`, tokenHash, revokedAt)
	return err
}

func (r *PostgresRepository) DeleteExpiredSessions(ctx context.Context, now time.Time) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM owner_sessions WHERE expires_at < $1 OR revoked_at IS NOT NULL`, now)
	return err
}
