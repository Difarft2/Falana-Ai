package orchestration

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/Difarft2/Falana-Ai/apps/core/internal/idgen"
)

func newTaskID() string    { return idgen.NewUUID() }
func newAttemptID() string { return idgen.NewUUID() }

// MemoryRepository is an in-memory orchestration repository for tests.
type MemoryRepository struct {
	mu        sync.Mutex
	tasks     map[string]*AITask
	attempts  []Attempt
	providers map[string]*ProviderConfig
}

// NewMemoryRepository constructs an empty in-memory orchestration repository.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		tasks:     map[string]*AITask{},
		providers: map[string]*ProviderConfig{},
	}
}

func cloneTask(t *AITask) *AITask {
	out := *t
	out.Input = cloneMap(t.Input)
	out.Output = cloneMap(t.Output)
	if t.ConversationID != nil {
		v := *t.ConversationID
		out.ConversationID = &v
	}
	if t.StartedAt != nil {
		v := *t.StartedAt
		out.StartedAt = &v
	}
	if t.CompletedAt != nil {
		v := *t.CompletedAt
		out.CompletedAt = &v
	}
	return &out
}

func cloneMap(in map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range in {
		out[k] = v
	}
	return out
}

func cloneProvider(p *ProviderConfig) *ProviderConfig {
	out := *p
	out.Models = append([]string(nil), p.Models...)
	return &out
}

func (r *MemoryRepository) CreateTask(_ context.Context, task *AITask) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tasks[task.ID] = cloneTask(task)
	return nil
}

func (r *MemoryRepository) UpdateTask(_ context.Context, task *AITask) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.tasks[task.ID]; !ok {
		return ErrNotFound
	}
	r.tasks[task.ID] = cloneTask(task)
	return nil
}

func (r *MemoryRepository) GetTask(_ context.Context, id string) (*AITask, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tasks[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneTask(t), nil
}

func (r *MemoryRepository) ListTasks(_ context.Context, conversationID, status string, limit int) ([]AITask, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]AITask, 0)
	for _, t := range r.tasks {
		if conversationID != "" && (t.ConversationID == nil || *t.ConversationID != conversationID) {
			continue
		}
		if status != "" && status != "all" && t.Status != status {
			continue
		}
		out = append(out, *cloneTask(t))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (r *MemoryRepository) AddAttempt(_ context.Context, attempt Attempt) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.attempts = append(r.attempts, attempt)
	return nil
}

func (r *MemoryRepository) ListAttempts(_ context.Context, taskID string) ([]Attempt, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Attempt, 0)
	for _, a := range r.attempts {
		if a.TaskID == taskID {
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Attempt < out[j].Attempt })
	return out, nil
}

func (r *MemoryRepository) ListProviders(context.Context) ([]ProviderConfig, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]ProviderConfig, 0, len(r.providers))
	for _, p := range r.providers {
		out = append(out, *cloneProvider(p))
	}
	return out, nil
}

func (r *MemoryRepository) UpsertProvider(_ context.Context, provider *ProviderConfig) (*ProviderConfig, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, existing := range r.providers {
		if existing.Name == provider.Name || id == provider.ID {
			if provider.ID == "" {
				provider.ID = id
				provider.CreatedAt = existing.CreatedAt
			}
			r.providers[id] = cloneProvider(provider)
			return cloneProvider(provider), nil
		}
	}
	if provider.ID == "" {
		provider.ID = idgen.NewUUID()
	}
	if provider.CreatedAt.IsZero() {
		provider.CreatedAt = time.Now().UTC()
	}
	r.providers[provider.ID] = cloneProvider(provider)
	return cloneProvider(provider), nil
}

func (r *MemoryRepository) DeleteProvider(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.providers[id]; !ok {
		return ErrNotFound
	}
	delete(r.providers, id)
	return nil
}
