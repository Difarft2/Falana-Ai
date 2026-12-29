package tasks

import (
	"context"
	"sort"
	"sync"
	"time"
)

// MemoryRepository is an in-memory task repository for tests.
type MemoryRepository struct {
	mu     sync.Mutex
	tasks  map[string]*Task
	events map[string][]Event
}

// NewMemoryRepository constructs an empty in-memory task repository.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{tasks: map[string]*Task{}, events: map[string][]Event{}}
}

func cloneTask(t *Task) *Task {
	out := *t
	out.Payload = cloneMap(t.Payload)
	out.Result = cloneMap(t.Result)
	if t.StartedAt != nil {
		v := *t.StartedAt
		out.StartedAt = &v
	}
	if t.FinishedAt != nil {
		v := *t.FinishedAt
		out.FinishedAt = &v
	}
	if t.ParentTaskID != nil {
		v := *t.ParentTaskID
		out.ParentTaskID = &v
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

func (r *MemoryRepository) Create(_ context.Context, task *Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tasks[task.ID] = cloneTask(task)
	return nil
}

func (r *MemoryRepository) Get(_ context.Context, id string) (*Task, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tasks[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneTask(t), nil
}

func (r *MemoryRepository) List(_ context.Context, filter Filter) ([]Task, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Task, 0)
	for _, t := range r.tasks {
		if filter.Status != "" && filter.Status != "all" && t.Status != filter.Status {
			continue
		}
		if filter.Type != "" && t.Type != filter.Type {
			continue
		}
		out = append(out, *cloneTask(t))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, nil
}

func (r *MemoryRepository) ClaimDue(_ context.Context, now time.Time, limit int) ([]Task, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	candidates := make([]*Task, 0)
	for _, t := range r.tasks {
		if (t.Status == StatusQueued || t.Status == StatusScheduled) && !t.RunAt.After(now) {
			candidates = append(candidates, t)
		}
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].RunAt.Before(candidates[j].RunAt) })
	if len(candidates) > limit {
		candidates = candidates[:limit]
	}
	claimed := make([]Task, 0, len(candidates))
	for _, t := range candidates {
		t.Status = StatusRunning
		t.Attempts++
		started := now
		t.StartedAt = &started
		t.UpdatedAt = now
		claimed = append(claimed, *cloneTask(t))
	}
	return claimed, nil
}

func (r *MemoryRepository) Update(_ context.Context, task *Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.tasks[task.ID]; !ok {
		return ErrNotFound
	}
	r.tasks[task.ID] = cloneTask(task)
	return nil
}

func (r *MemoryRepository) AddEvent(_ context.Context, event Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events[event.TaskID] = append(r.events[event.TaskID], event)
	return nil
}

func (r *MemoryRepository) ListEvents(_ context.Context, taskID string) ([]Event, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := append([]Event(nil), r.events[taskID]...)
	return out, nil
}

func (r *MemoryRepository) RequeueStale(_ context.Context, cutoff, now time.Time) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	count := 0
	for _, t := range r.tasks {
		if t.Status == StatusRunning && t.StartedAt != nil && t.StartedAt.Before(cutoff) {
			count++
			if t.Attempts < t.MaxAttempts {
				t.Status = StatusScheduled
				t.RunAt = now
			} else {
				t.Status = StatusFailed
				t.FinishedAt = &now
				t.Error = "stale running task expired"
			}
			t.UpdatedAt = now
		}
	}
	return count, nil
}
