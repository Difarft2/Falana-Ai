package memory

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresRepository stores permanent memories in PostgreSQL.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository constructs a PostgreSQL memory repository.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

const memoryColumns = `id::text, content, category, source_type, source_conversation_id::text, source_message_id::text,
	provenance, confidence, importance, sensitivity, permission_scope, status, revision,
	access_count, last_accessed_at, expires_at, created_at, updated_at`

func scanMemory(row pgx.Row) (*Memory, error) {
	var m Memory
	var raw []byte
	err := row.Scan(
		&m.ID, &m.Content, &m.Category, &m.SourceType, &m.SourceConversationID, &m.SourceMessageID,
		&raw, &m.Confidence, &m.Importance, &m.Sensitivity, &m.PermissionScope, &m.Status,
		&m.Revision, &m.AccessCount, &m.LastAccessedAt, &m.ExpiresAt, &m.CreatedAt, &m.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scan memory: %w", err)
	}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &m.Provenance)
	}
	if m.Provenance == nil {
		m.Provenance = map[string]any{}
	}
	return &m, nil
}

func (r *PostgresRepository) Create(ctx context.Context, m *Memory, rev Revision) error {
	provenance, err := json.Marshal(m.Provenance)
	if err != nil {
		return fmt.Errorf("encode memory provenance: %w", err)
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin memory create: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	_, err = tx.Exec(ctx, `
		INSERT INTO memories (id, content, category, source_type, source_conversation_id, source_message_id,
			provenance, confidence, importance, sensitivity, permission_scope, status, revision, expires_at, created_at, updated_at)
		VALUES ($1::uuid, $2, $3, $4, $5::uuid, $6::uuid, $7::jsonb, $8, $9, $10, $11, $12, $13, $14, $15, $16)`,
		m.ID, m.Content, m.Category, m.SourceType, m.SourceConversationID, m.SourceMessageID,
		string(provenance), m.Confidence, m.Importance, m.Sensitivity, m.PermissionScope, m.Status,
		m.Revision, m.ExpiresAt, m.CreatedAt, m.UpdatedAt)
	if err != nil {
		return mapMemoryWriteError("insert memory", err)
	}
	if err := insertRevision(ctx, tx, rev); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit memory create: %w", err)
	}
	return nil
}

func insertRevision(ctx context.Context, tx pgx.Tx, rev Revision) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO memory_revisions (id, memory_id, revision, content, category, confidence, importance,
			sensitivity, permission_scope, status, reason, actor, created_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
		rev.ID, rev.MemoryID, rev.Revision, rev.Content, rev.Category, rev.Confidence, rev.Importance,
		rev.Sensitivity, rev.PermissionScope, rev.Status, rev.Reason, rev.Actor, rev.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert memory revision: %w", err)
	}
	return nil
}

func (r *PostgresRepository) Get(ctx context.Context, id string) (*Memory, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+memoryColumns+` FROM memories WHERE id::text = $1`, id)
	return scanMemory(row)
}

func (r *PostgresRepository) List(ctx context.Context, filter ListFilter) ([]Memory, error) {
	query := `SELECT ` + memoryColumns + ` FROM memories WHERE 1=1`
	args := []any{}
	argN := 1
	if filter.Status != "" && filter.Status != "all" {
		query += fmt.Sprintf(" AND status = $%d", argN)
		args = append(args, filter.Status)
		argN++
	}
	if filter.Category != "" {
		query += fmt.Sprintf(" AND category = $%d", argN)
		args = append(args, filter.Category)
		argN++
	}
	query += fmt.Sprintf(" ORDER BY updated_at DESC LIMIT $%d", argN)
	args = append(args, filter.Limit)
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list memories: %w", err)
	}
	defer rows.Close()
	out := make([]Memory, 0)
	for rows.Next() {
		m, err := scanMemory(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *m)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) Update(ctx context.Context, m *Memory, rev Revision) error {
	provenance, err := json.Marshal(m.Provenance)
	if err != nil {
		return fmt.Errorf("encode memory provenance: %w", err)
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin memory update: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	tag, err := tx.Exec(ctx, `
		UPDATE memories SET content=$2, category=$3, provenance=$4::jsonb, confidence=$5, importance=$6,
			sensitivity=$7, permission_scope=$8, status=$9, revision=$10, expires_at=$11, updated_at=$12
		WHERE id::text = $1`,
		m.ID, m.Content, m.Category, string(provenance), m.Confidence, m.Importance,
		m.Sensitivity, m.PermissionScope, m.Status, m.Revision, m.ExpiresAt, m.UpdatedAt)
	if err != nil {
		return mapMemoryWriteError("update memory", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	if err := insertRevision(ctx, tx, rev); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit memory update: %w", err)
	}
	return nil
}

func (r *PostgresRepository) ListRevisions(ctx context.Context, memoryID string) ([]Revision, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, memory_id::text, revision, content, category, confidence, importance,
		       sensitivity, permission_scope, status, reason, actor, created_at
		FROM memory_revisions WHERE memory_id::text = $1 ORDER BY revision ASC`, memoryID)
	if err != nil {
		return nil, fmt.Errorf("list memory revisions: %w", err)
	}
	defer rows.Close()
	out := make([]Revision, 0)
	for rows.Next() {
		var rev Revision
		if err := rows.Scan(&rev.ID, &rev.MemoryID, &rev.Revision, &rev.Content, &rev.Category, &rev.Confidence,
			&rev.Importance, &rev.Sensitivity, &rev.PermissionScope, &rev.Status, &rev.Reason, &rev.Actor, &rev.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan memory revision: %w", err)
		}
		out = append(out, rev)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) AddRelation(ctx context.Context, rel *Relation) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO memory_relations (id, from_memory_id, to_memory_id, relation_type, created_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5)`,
		rel.ID, rel.FromMemoryID, rel.ToMemoryID, rel.RelationType, rel.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrConflict
		}
		return fmt.Errorf("add memory relation: %w", err)
	}
	return nil
}

func (r *PostgresRepository) ListRelations(ctx context.Context, memoryID string) ([]Relation, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, from_memory_id::text, to_memory_id::text, relation_type, created_at
		FROM memory_relations WHERE from_memory_id::text = $1 OR to_memory_id::text = $1
		ORDER BY created_at ASC`, memoryID)
	if err != nil {
		return nil, fmt.Errorf("list memory relations: %w", err)
	}
	defer rows.Close()
	out := make([]Relation, 0)
	for rows.Next() {
		var rel Relation
		if err := rows.Scan(&rel.ID, &rel.FromMemoryID, &rel.ToMemoryID, &rel.RelationType, &rel.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan memory relation: %w", err)
		}
		out = append(out, rel)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) FindDuplicate(ctx context.Context, content string) (*Memory, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT `+memoryColumns+` FROM memories
		WHERE status IN ('active', 'pending') AND lower(trim(content)) = lower(trim($1)) LIMIT 1`, content)
	m, err := scanMemory(row)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	return m, err
}

func (r *PostgresRepository) ListActive(ctx context.Context, includeRestricted bool, categories []string, limit int) ([]Memory, error) {
	query := `SELECT ` + memoryColumns + ` FROM memories WHERE status = 'active'`
	args := []any{}
	argN := 1
	if !includeRestricted {
		query += ` AND permission_scope <> 'restricted'`
	}
	if len(categories) > 0 {
		placeholders := make([]string, len(categories))
		for i, c := range categories {
			placeholders[i] = fmt.Sprintf("$%d", argN)
			args = append(args, c)
			argN++
		}
		query += ` AND category IN (` + strings.Join(placeholders, ",") + `)`
	}
	query += fmt.Sprintf(" ORDER BY updated_at DESC LIMIT $%d", argN)
	args = append(args, limit)
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list active memories: %w", err)
	}
	defer rows.Close()
	out := make([]Memory, 0)
	for rows.Next() {
		m, err := scanMemory(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *m)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) TouchAccess(ctx context.Context, ids []string, now time.Time) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE memories SET access_count = access_count + 1, last_accessed_at = $2
		WHERE id::text = ANY($1)`, ids, now)
	if err != nil {
		return fmt.Errorf("touch memory access: %w", err)
	}
	return nil
}

func (r *PostgresRepository) ArchiveExpired(ctx context.Context, now time.Time) (int, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE memories SET status = 'archived', updated_at = $1
		WHERE status = 'active' AND expires_at IS NOT NULL AND expires_at <= $1`, now)
	if err != nil {
		return 0, fmt.Errorf("archive expired memories: %w", err)
	}
	return int(tag.RowsAffected()), nil
}

func mapMemoryWriteError(operation string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" &&
		(pgErr.ConstraintName == "idx_memories_active_pending_content_unique" || pgErr.ConstraintName == "memories_pkey") {
		return ErrDuplicate
	}
	return fmt.Errorf("%s: %w", operation, err)
}
