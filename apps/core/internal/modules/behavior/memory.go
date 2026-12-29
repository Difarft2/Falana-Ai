package behavior

import (
	"context"
	"sort"
	"sync"
	"time"
)

// MemoryRepository is an in-memory behavior repository for tests.
type MemoryRepository struct {
	mu       sync.Mutex
	profiles []*Profile
	state    *State
	triggers []*TriggerEvent
	now      func() time.Time
}

// NewMemoryRepository creates a memory repo seeded with the default profile.
func NewMemoryRepository() *MemoryRepository {
	now := time.Now().UTC()
	return &MemoryRepository{
		profiles: []*Profile{DefaultProfile(now)},
		state:    &State{TriggerStats: map[string]int{}, UpdatedAt: now},
		triggers: []*TriggerEvent{},
		now:      time.Now,
	}
}

func cloneProfile(p *Profile) *Profile {
	out := *p
	return &out
}

func cloneState(s *State) *State {
	out := *s
	if s.LastInteractionAt != nil {
		t := *s.LastInteractionAt
		out.LastInteractionAt = &t
	}
	if s.LastProactiveAt != nil {
		t := *s.LastProactiveAt
		out.LastProactiveAt = &t
	}
	if s.LastConversationID != nil {
		v := *s.LastConversationID
		out.LastConversationID = &v
	}
	out.TriggerStats = map[string]int{}
	for k, v := range s.TriggerStats {
		out.TriggerStats[k] = v
	}
	return &out
}

func cloneTrigger(t *TriggerEvent) *TriggerEvent {
	out := *t
	if t.ScheduledFor != nil {
		v := *t.ScheduledFor
		out.ScheduledFor = &v
	}
	if t.DeliveredAt != nil {
		v := *t.DeliveredAt
		out.DeliveredAt = &v
	}
	if t.ConversationID != nil {
		v := *t.ConversationID
		out.ConversationID = &v
	}
	out.Payload = map[string]any{}
	for k, v := range t.Payload {
		out.Payload[k] = v
	}
	return &out
}

func (r *MemoryRepository) GetActiveProfile(context.Context) (*Profile, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := len(r.profiles) - 1; i >= 0; i-- {
		if r.profiles[i].Active {
			return cloneProfile(r.profiles[i]), nil
		}
	}
	return nil, ErrNotFound
}

func (r *MemoryRepository) ListProfiles(context.Context) ([]Profile, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Profile, 0, len(r.profiles))
	for _, p := range r.profiles {
		out = append(out, *p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version > out[j].Version })
	return out, nil
}

func (r *MemoryRepository) CreateProfile(_ context.Context, p *Profile) (*Profile, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	maxVersion := 0
	for _, existing := range r.profiles {
		existing.Active = false
		if existing.Version > maxVersion {
			maxVersion = existing.Version
		}
	}
	p.Version = maxVersion + 1
	p.Active = true
	stored := cloneProfile(p)
	r.profiles = append(r.profiles, stored)
	return cloneProfile(stored), nil
}

func (r *MemoryRepository) GetState(context.Context) (*State, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return cloneState(r.state), nil
}

func (r *MemoryRepository) SaveState(_ context.Context, state *State) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.state = cloneState(state)
	return nil
}

func (r *MemoryRepository) CreateTrigger(_ context.Context, t *TriggerEvent) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.triggers = append(r.triggers, cloneTrigger(t))
	return nil
}

func (r *MemoryRepository) UpdateTrigger(_ context.Context, t *TriggerEvent) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, existing := range r.triggers {
		if existing.ID == t.ID {
			r.triggers[i] = cloneTrigger(t)
			return nil
		}
	}
	return ErrNotFound
}

func (r *MemoryRepository) GetTrigger(_ context.Context, id string) (*TriggerEvent, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, t := range r.triggers {
		if t.ID == id {
			return cloneTrigger(t), nil
		}
	}
	return nil, ErrNotFound
}

func (r *MemoryRepository) ListTriggers(_ context.Context, limit int) ([]TriggerEvent, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]TriggerEvent, 0, len(r.triggers))
	for i := len(r.triggers) - 1; i >= 0; i-- {
		out = append(out, *cloneTrigger(r.triggers[i]))
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}
