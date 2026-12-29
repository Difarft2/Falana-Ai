package behavior

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresRepository stores behavior profiles, state and trigger lifecycle.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository constructs a PostgreSQL behavior repository.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

const profileColumns = `id::text, version, name, settings, quiet_hours, cooldown_seconds, max_proactive_per_day, is_active, created_at`

func scanBehaviorProfile(row pgx.Row) (*Profile, error) {
	var p Profile
	var settingsRaw, quietRaw []byte
	err := row.Scan(&p.ID, &p.Version, &p.Name, &settingsRaw, &quietRaw,
		&p.CooldownSeconds, &p.MaxProactivePerDay, &p.Active, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scan behavior profile: %w", err)
	}
	p.Settings = DefaultSettings()
	_ = json.Unmarshal(settingsRaw, &p.Settings)
	p.QuietHours = QuietHours{Enabled: false, Start: "22:00", End: "07:00", Timezone: "UTC"}
	if len(quietRaw) > 0 {
		if err := json.Unmarshal(quietRaw, &p.QuietHours); err != nil {
			return nil, fmt.Errorf("decode quiet hours: %w", err)
		}
	}
	return &p, nil
}

func (r *PostgresRepository) GetActiveProfile(ctx context.Context) (*Profile, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+profileColumns+` FROM behavior_profiles WHERE is_active ORDER BY version DESC LIMIT 1`)
	return scanBehaviorProfile(row)
}

func (r *PostgresRepository) ListProfiles(ctx context.Context) ([]Profile, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+profileColumns+` FROM behavior_profiles ORDER BY version DESC`)
	if err != nil {
		return nil, fmt.Errorf("list behavior profiles: %w", err)
	}
	defer rows.Close()
	out := make([]Profile, 0)
	for rows.Next() {
		p, err := scanBehaviorProfile(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) CreateProfile(ctx context.Context, p *Profile) (*Profile, error) {
	settingsRaw, err := json.Marshal(p.Settings)
	if err != nil {
		return nil, ErrInvalid
	}
	quietRaw, err := json.Marshal(p.QuietHours)
	if err != nil {
		return nil, ErrInvalid
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin behavior profile: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	var next int
	if err := tx.QueryRow(ctx, `SELECT COALESCE(MAX(version), 0) + 1 FROM behavior_profiles`).Scan(&next); err != nil {
		return nil, fmt.Errorf("next behavior version: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE behavior_profiles SET is_active = FALSE`); err != nil {
		return nil, fmt.Errorf("deactivate behavior profiles: %w", err)
	}
	row := tx.QueryRow(ctx, `
		INSERT INTO behavior_profiles (version, name, settings, quiet_hours, cooldown_seconds, max_proactive_per_day, is_active, created_at)
		VALUES ($1, $2, $3::jsonb, $4::jsonb, $5, $6, TRUE, $7)
		RETURNING `+profileColumns,
		next, p.Name, string(settingsRaw), string(quietRaw), p.CooldownSeconds, p.MaxProactivePerDay, p.CreatedAt)
	created, err := scanBehaviorProfile(row)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit behavior profile: %w", err)
	}
	return created, nil
}

func (r *PostgresRepository) GetState(ctx context.Context) (*State, error) {
	var s State
	var statsRaw []byte
	err := r.pool.QueryRow(ctx, `
		SELECT last_interaction_at, last_conversation_id::text, last_proactive_at,
		       proactive_count, proactive_date, trigger_stats, updated_at
		FROM companion_state WHERE id = 'owner'`).
		Scan(&s.LastInteractionAt, &s.LastConversationID, &s.LastProactiveAt,
			&s.ProactiveCount, &s.ProactiveDate, &statsRaw, &s.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return &State{TriggerStats: map[string]int{}, UpdatedAt: time.Now().UTC()}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get companion state: %w", err)
	}
	s.TriggerStats = map[string]int{}
	if len(statsRaw) > 0 {
		_ = json.Unmarshal(statsRaw, &s.TriggerStats)
	}
	return &s, nil
}

func (r *PostgresRepository) SaveState(ctx context.Context, state *State) error {
	statsRaw, err := json.Marshal(state.TriggerStats)
	if err != nil {
		return fmt.Errorf("encode trigger stats: %w", err)
	}
	var conversationID *string
	if state.LastConversationID != nil && *state.LastConversationID != "" {
		conversationID = state.LastConversationID
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO companion_state (id, last_interaction_at, last_conversation_id, last_proactive_at,
			proactive_count, proactive_date, trigger_stats, updated_at)
		VALUES ('owner', $1, $2::uuid, $3, $4, $5, $6::jsonb, $7)
		ON CONFLICT (id) DO UPDATE SET
			last_interaction_at = EXCLUDED.last_interaction_at,
			last_conversation_id = EXCLUDED.last_conversation_id,
			last_proactive_at = EXCLUDED.last_proactive_at,
			proactive_count = EXCLUDED.proactive_count,
			proactive_date = EXCLUDED.proactive_date,
			trigger_stats = EXCLUDED.trigger_stats,
			updated_at = EXCLUDED.updated_at`,
		state.LastInteractionAt, conversationID, state.LastProactiveAt,
		state.ProactiveCount, state.ProactiveDate, string(statsRaw), state.UpdatedAt)
	if err != nil {
		return fmt.Errorf("save companion state: %w", err)
	}
	return nil
}

func scanTrigger(row pgx.Row) (*TriggerEvent, error) {
	var t TriggerEvent
	var raw []byte
	err := row.Scan(&t.ID, &t.TriggerType, &t.Status, &t.Reason, &t.ScheduledFor,
		&t.DeliveredAt, &t.ConversationID, &raw, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scan trigger event: %w", err)
	}
	t.Payload = map[string]any{}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &t.Payload)
	}
	return &t, nil
}

const triggerColumns = `id::text, trigger_type, status, reason, scheduled_for, delivered_at,
	conversation_id::text, payload, created_at, updated_at`

func (r *PostgresRepository) CreateTrigger(ctx context.Context, t *TriggerEvent) error {
	payload, err := json.Marshal(t.Payload)
	if err != nil {
		return fmt.Errorf("encode trigger payload: %w", err)
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO proactive_triggers (id, trigger_type, status, reason, scheduled_for, delivered_at,
			conversation_id, payload, created_at, updated_at)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7::uuid, $8::jsonb, $9, $10)`,
		t.ID, t.TriggerType, t.Status, t.Reason, t.ScheduledFor, t.DeliveredAt,
		t.ConversationID, string(payload), t.CreatedAt, t.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create trigger event: %w", err)
	}
	return nil
}

func (r *PostgresRepository) UpdateTrigger(ctx context.Context, t *TriggerEvent) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE proactive_triggers SET status=$2, reason=$3, delivered_at=$4, updated_at=$5
		WHERE id::text = $1`, t.ID, t.Status, t.Reason, t.DeliveredAt, t.UpdatedAt)
	if err != nil {
		return fmt.Errorf("update trigger event: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) GetTrigger(ctx context.Context, id string) (*TriggerEvent, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+triggerColumns+` FROM proactive_triggers WHERE id::text = $1`, id)
	return scanTrigger(row)
}

func (r *PostgresRepository) ListTriggers(ctx context.Context, limit int) ([]TriggerEvent, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+triggerColumns+` FROM proactive_triggers ORDER BY created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("list trigger events: %w", err)
	}
	defer rows.Close()
	out := make([]TriggerEvent, 0)
	for rows.Next() {
		t, err := scanTrigger(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
	}
	return out, rows.Err()
}
