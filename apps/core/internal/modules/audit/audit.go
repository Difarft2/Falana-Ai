// Package audit records owner-visible security and lifecycle events.
package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Event is one audit record.
type Event struct {
	ID           int64          `json:"id"`
	Actor        string         `json:"actor"`
	Action       string         `json:"action"`
	ResourceType string         `json:"resource_type"`
	ResourceID   string         `json:"resource_id"`
	Metadata     map[string]any `json:"metadata"`
	CreatedAt    time.Time      `json:"created_at"`
}

// Store persists audit events.
type Store interface {
	Record(ctx context.Context, event Event) error
	List(ctx context.Context, limit int) ([]Event, error)
}

// Recorder is a small interface used by other modules via callbacks.
type Recorder interface {
	Record(ctx context.Context, actor, action, resourceType, resourceID string, metadata map[string]any)
}

// Service implements Recorder over a Store.
type Service struct {
	store Store
	now   func() time.Time
}

// NewService constructs an audit service.
func NewService(store Store) *Service {
	return &Service{store: store, now: time.Now}
}

// Record stores an audit event, ignoring persistence errors to not break primary flows.
func (s *Service) Record(ctx context.Context, actor, action, resourceType, resourceID string, metadata map[string]any) {
	if s == nil || s.store == nil {
		return
	}
	if actor == "" {
		actor = "owner"
	}
	if metadata == nil {
		metadata = map[string]any{}
	}
	_ = s.store.Record(ctx, Event{
		Actor: actor, Action: action, ResourceType: resourceType,
		ResourceID: resourceID, Metadata: metadata, CreatedAt: s.now().UTC(),
	})
}

// List returns recent audit events newest first.
func (s *Service) List(ctx context.Context, limit int) ([]Event, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	return s.store.List(ctx, limit)
}

// MemoryStore is an in-memory audit store for tests.
type MemoryStore struct {
	mu     sync.Mutex
	events []Event
	nextID int64
}

// NewMemoryStore constructs an empty in-memory audit store.
func NewMemoryStore() *MemoryStore { return &MemoryStore{} }

func (m *MemoryStore) Record(_ context.Context, event Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextID++
	event.ID = m.nextID
	m.events = append(m.events, event)
	return nil
}

func (m *MemoryStore) List(_ context.Context, limit int) ([]Event, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Event, 0)
	for i := len(m.events) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, m.events[i])
	}
	return out, nil
}

// PostgresStore persists audit events in PostgreSQL.
type PostgresStore struct {
	pool *pgxpool.Pool
}

// NewPostgresStore constructs a PostgreSQL audit store.
func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore { return &PostgresStore{pool: pool} }

func (p *PostgresStore) Record(ctx context.Context, event Event) error {
	raw, err := json.Marshal(event.Metadata)
	if err != nil {
		return fmt.Errorf("encode audit metadata: %w", err)
	}
	_, err = p.pool.Exec(ctx, `
		INSERT INTO audit_events (actor, action, resource_type, resource_id, metadata, created_at)
		VALUES ($1, $2, $3, $4, $5::jsonb, $6)`,
		event.Actor, event.Action, event.ResourceType, event.ResourceID, string(raw), event.CreatedAt)
	if err != nil {
		return fmt.Errorf("record audit event: %w", err)
	}
	return nil
}

func (p *PostgresStore) List(ctx context.Context, limit int) ([]Event, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id, actor, action, resource_type, resource_id, metadata, created_at
		FROM audit_events ORDER BY id DESC LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("list audit events: %w", err)
	}
	defer rows.Close()
	out := make([]Event, 0)
	for rows.Next() {
		var e Event
		var raw []byte
		if err := rows.Scan(&e.ID, &e.Actor, &e.Action, &e.ResourceType, &e.ResourceID, &raw, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan audit event: %w", err)
		}
		e.Metadata = map[string]any{}
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, &e.Metadata)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
