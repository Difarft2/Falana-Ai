package conversation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresRepository stores conversations and messages in PostgreSQL.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository constructs a PostgreSQL conversation repository.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Create(ctx context.Context, title string) (*Conversation, error) {
	c := &Conversation{}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO conversations (title, status, created_at, updated_at)
		VALUES ($1, 'active', now(), now())
		RETURNING id::text, title, status, created_at, updated_at`, title).
		Scan(&c.ID, &c.Title, &c.Status, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create conversation: %w", err)
	}
	return c, nil
}

func (r *PostgresRepository) Get(ctx context.Context, id string) (*Conversation, error) {
	c := &Conversation{}
	err := r.pool.QueryRow(ctx, `
		SELECT c.id::text, c.title, c.status, c.created_at, c.updated_at,
		       (SELECT count(*) FROM messages m WHERE m.conversation_id = c.id)
		FROM conversations c WHERE c.id::text = $1 AND c.status <> 'deleted'`, id).
		Scan(&c.ID, &c.Title, &c.Status, &c.CreatedAt, &c.UpdatedAt, &c.MessageCount)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get conversation: %w", err)
	}
	return c, nil
}

func (r *PostgresRepository) List(ctx context.Context, includeArchived bool, limit int) ([]Conversation, error) {
	query := `
		SELECT c.id::text, c.title, c.status, c.created_at, c.updated_at,
		       (SELECT count(*) FROM messages m WHERE m.conversation_id = c.id)
		FROM conversations c
		WHERE c.status <> 'deleted'`
	if !includeArchived {
		query += ` AND c.status = 'active'`
	}
	query += ` ORDER BY c.updated_at DESC LIMIT $1`
	rows, err := r.pool.Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("list conversations: %w", err)
	}
	defer rows.Close()
	out := make([]Conversation, 0)
	for rows.Next() {
		var c Conversation
		if err := rows.Scan(&c.ID, &c.Title, &c.Status, &c.CreatedAt, &c.UpdatedAt, &c.MessageCount); err != nil {
			return nil, fmt.Errorf("scan conversation: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) UpdateTitle(ctx context.Context, id, title string) (*Conversation, error) {
	c := &Conversation{}
	err := r.pool.QueryRow(ctx, `
		UPDATE conversations SET title = $2, updated_at = now()
		WHERE id::text = $1 AND status <> 'deleted'
		RETURNING id::text, title, status, created_at, updated_at`, id, title).
		Scan(&c.ID, &c.Title, &c.Status, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("rename conversation: %w", err)
	}
	return c, nil
}

func (r *PostgresRepository) Archive(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `UPDATE conversations SET status = 'archived', updated_at = now() WHERE id::text = $1 AND status <> 'deleted'`, id)
	if err != nil {
		return fmt.Errorf("archive conversation: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `UPDATE conversations SET status = 'deleted', updated_at = now() WHERE id::text = $1 AND status <> 'deleted'`, id)
	if err != nil {
		return fmt.Errorf("delete conversation: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) AddMessage(ctx context.Context, conversationID, role, content string, metadata map[string]any, parentID *string) (*Message, error) {
	if metadata == nil {
		metadata = map[string]any{}
	}
	raw, err := json.Marshal(metadata)
	if err != nil {
		return nil, fmt.Errorf("encode message metadata: %w", err)
	}
	m := &Message{}
	var rawOut []byte
	err = r.pool.QueryRow(ctx, `
		INSERT INTO messages (conversation_id, role, content, metadata, parent_message_id, created_at)
		VALUES ($1::uuid, $2, $3, $4::jsonb, $5::uuid, now())
		RETURNING id::text, conversation_id::text, role, content, metadata, parent_message_id::text, created_at`,
		conversationID, role, content, string(raw), parentID).
		Scan(&m.ID, &m.ConversationID, &m.Role, &m.Content, &rawOut, &m.ParentMessageID, &m.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("add message: %w", err)
	}
	if len(rawOut) > 0 {
		_ = json.Unmarshal(rawOut, &m.Metadata)
	}
	_, _ = r.pool.Exec(ctx, `UPDATE conversations SET updated_at = $2 WHERE id::text = $1`, conversationID, time.Now().UTC())
	return m, nil
}

func (r *PostgresRepository) ListMessages(ctx context.Context, conversationID string, limit int) ([]Message, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT * FROM (
			SELECT id::text, conversation_id::text, role, content, metadata, parent_message_id::text, created_at
			FROM messages WHERE conversation_id::text = $1
			ORDER BY created_at DESC, id DESC LIMIT $2
		) recent ORDER BY created_at ASC, id ASC`, conversationID, limit)
	if err != nil {
		return nil, fmt.Errorf("list messages: %w", err)
	}
	defer rows.Close()
	out := make([]Message, 0)
	for rows.Next() {
		var m Message
		var raw []byte
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.Role, &m.Content, &raw, &m.ParentMessageID, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan message: %w", err)
		}
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, &m.Metadata)
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
