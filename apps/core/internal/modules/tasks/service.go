// Package tasks owns the persistent background task queue and worker lifecycle.
package tasks

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/Difarft2/Falana-Ai/apps/core/internal/idgen"
)

var (
	ErrNotFound = errors.New("task not found")
	ErrInvalid  = errors.New("invalid task input")
	ErrState    = errors.New("invalid task state transition")
)

const (
	StatusQueued    = "queued"
	StatusScheduled = "scheduled"
	StatusRunning   = "running"
	StatusSucceeded = "succeeded"
	StatusFailed    = "failed"
	StatusCancelled = "cancelled"
)

var validType = regexp.MustCompile(`^[a-z][a-z0-9_]{1,63}$`)

// Task is a persistent background task.
type Task struct {
	ID              string         `json:"id"`
	Type            string         `json:"type"`
	Status          string         `json:"status"`
	Payload         map[string]any `json:"payload"`
	Result          map[string]any `json:"result"`
	Attempts        int            `json:"attempts"`
	MaxAttempts     int            `json:"max_attempts"`
	RunAt           time.Time      `json:"run_at"`
	StartedAt       *time.Time     `json:"started_at,omitempty"`
	FinishedAt      *time.Time     `json:"finished_at,omitempty"`
	Error           string         `json:"error,omitempty"`
	CancelRequested bool           `json:"cancel_requested"`
	CreatedBy       string         `json:"created_by"`
	ParentTaskID    *string        `json:"parent_task_id,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

// Event is a task lifecycle audit event.
type Event struct {
	ID        string         `json:"id"`
	TaskID    string         `json:"task_id"`
	EventType string         `json:"event_type"`
	Detail    map[string]any `json:"detail"`
	CreatedAt time.Time      `json:"created_at"`
}

// Detail is a task with its event history.
type Detail struct {
	Task   *Task   `json:"task"`
	Events []Event `json:"events"`
}

// Filter filters task listing.
type Filter struct {
	Status string
	Type   string
	Limit  int
}

// CreateInput describes a new background task.
type CreateInput struct {
	Type         string         `json:"type"`
	Payload      map[string]any `json:"payload"`
	RunAt        *time.Time     `json:"run_at"`
	MaxAttempts  int            `json:"max_attempts"`
	CreatedBy    string         `json:"created_by"`
	ParentTaskID *string        `json:"parent_task_id"`
}

// Handler executes a task type.
type Handler func(ctx context.Context, task *Task) (map[string]any, error)

// AuditFunc records lifecycle transitions without importing the audit module.
type AuditFunc func(ctx context.Context, action, resourceID string, metadata map[string]any)

// Repository is the persistence boundary for background tasks.
type Repository interface {
	Create(ctx context.Context, task *Task) error
	Get(ctx context.Context, id string) (*Task, error)
	List(ctx context.Context, filter Filter) ([]Task, error)
	ClaimDue(ctx context.Context, now time.Time, limit int) ([]Task, error)
	Update(ctx context.Context, task *Task) error
	AddEvent(ctx context.Context, event Event) error
	ListEvents(ctx context.Context, taskID string) ([]Event, error)
	RequeueStale(ctx context.Context, cutoff, now time.Time) (int, error)
}

// Service manages task lifecycle and the worker loop.
type Service struct {
	repo     Repository
	handlers map[string]Handler
	now      func() time.Time
	audit    AuditFunc
	timeout  time.Duration
}

// NewService constructs a task service.
func NewService(repo Repository) *Service {
	return &Service{
		repo: repo, handlers: map[string]Handler{}, now: time.Now, timeout: 45 * time.Second,
	}
}

// SetExecutionTimeout bounds a single handler execution.
func (s *Service) SetExecutionTimeout(timeout time.Duration) {
	if timeout > 0 {
		s.timeout = timeout
	}
}

// SetClock overrides the clock for tests.
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// SetAudit configures the optional audit callback.
func (s *Service) SetAudit(fn AuditFunc) { s.audit = fn }

// RegisterHandler binds a task type to its worker handler.
func (s *Service) RegisterHandler(taskType string, handler Handler) {
	s.handlers[taskType] = handler
}

func (s *Service) emitAudit(ctx context.Context, action, id string, meta map[string]any) {
	if s.audit != nil {
		s.audit(ctx, action, id, meta)
	}
}

// Create validates and enqueues a task.
func (s *Service) Create(ctx context.Context, in CreateInput) (*Task, error) {
	if !validType.MatchString(in.Type) {
		return nil, fmt.Errorf("%w: invalid task type", ErrInvalid)
	}
	if _, ok := s.handlers[in.Type]; !ok {
		return nil, fmt.Errorf("%w: unsupported task type", ErrInvalid)
	}
	maxAttempts := in.MaxAttempts
	if maxAttempts == 0 {
		maxAttempts = 3
	}
	if maxAttempts < 1 || maxAttempts > 10 {
		return nil, fmt.Errorf("%w: max_attempts must be 1-10", ErrInvalid)
	}
	now := s.now().UTC()
	runAt := now
	if in.RunAt != nil {
		runAt = in.RunAt.UTC()
	}
	status := StatusQueued
	if runAt.After(now) {
		status = StatusScheduled
	}
	payload := in.Payload
	if payload == nil {
		payload = map[string]any{}
	}
	createdBy := strings.TrimSpace(in.CreatedBy)
	if createdBy == "" {
		createdBy = "owner"
	}
	task := &Task{
		ID: idgen.NewUUID(), Type: in.Type, Status: status, Payload: payload,
		Result: map[string]any{}, Attempts: 0, MaxAttempts: maxAttempts,
		RunAt: runAt, CreatedBy: createdBy, ParentTaskID: in.ParentTaskID,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := s.repo.Create(ctx, task); err != nil {
		return nil, err
	}
	_ = s.repo.AddEvent(ctx, Event{
		ID: idgen.NewUUID(), TaskID: task.ID, EventType: "created",
		Detail: map[string]any{"status": status, "type": in.Type}, CreatedAt: now,
	})
	s.emitAudit(ctx, "task.created", task.ID, map[string]any{"type": in.Type, "status": status})
	return task, nil
}

// Get returns a task and its events.
func (s *Service) Get(ctx context.Context, id string) (*Detail, error) {
	task, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	events, err := s.repo.ListEvents(ctx, id)
	if err != nil {
		return nil, err
	}
	return &Detail{Task: task, Events: events}, nil
}

// List lists tasks, newest first.
func (s *Service) List(ctx context.Context, filter Filter) ([]Task, error) {
	if filter.Limit <= 0 || filter.Limit > 200 {
		filter.Limit = 100
	}
	return s.repo.List(ctx, filter)
}

// Cancel transitions queued/scheduled tasks to cancelled or requests running cancellation.
func (s *Service) Cancel(ctx context.Context, id string) (*Task, error) {
	task, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	switch task.Status {
	case StatusQueued, StatusScheduled:
		previous := task.Status
		task.Status = StatusCancelled
		task.FinishedAt = &now
		task.UpdatedAt = now
		if err := s.repo.Update(ctx, task); err != nil {
			return nil, err
		}
		_ = s.repo.AddEvent(ctx, Event{
			ID: idgen.NewUUID(), TaskID: task.ID, EventType: "cancelled",
			Detail: map[string]any{"from": previous}, CreatedAt: now,
		})
		s.emitAudit(ctx, "task.cancelled", task.ID, nil)
		return task, nil
	case StatusRunning:
		if task.CancelRequested {
			return task, nil
		}
		task.CancelRequested = true
		task.UpdatedAt = now
		if err := s.repo.Update(ctx, task); err != nil {
			return nil, err
		}
		_ = s.repo.AddEvent(ctx, Event{
			ID: idgen.NewUUID(), TaskID: task.ID, EventType: "cancel_requested", CreatedAt: now,
		})
		s.emitAudit(ctx, "task.cancel_requested", task.ID, nil)
		return task, nil
	default:
		return nil, fmt.Errorf("%w: cannot cancel %s task", ErrState, task.Status)
	}
}

// Retry requeues a failed or cancelled task with a fresh attempt budget.
func (s *Service) Retry(ctx context.Context, id string) (*Task, error) {
	task, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if task.Status != StatusFailed && task.Status != StatusCancelled {
		return nil, fmt.Errorf("%w: only failed/cancelled tasks can be retried", ErrState)
	}
	now := s.now().UTC()
	previous := task.Status
	task.Status = StatusQueued
	task.Attempts = 0
	task.Error = ""
	task.Result = map[string]any{}
	task.RunAt = now
	task.StartedAt = nil
	task.FinishedAt = nil
	task.CancelRequested = false
	task.UpdatedAt = now
	if err := s.repo.Update(ctx, task); err != nil {
		return nil, err
	}
	_ = s.repo.AddEvent(ctx, Event{
		ID: idgen.NewUUID(), TaskID: task.ID, EventType: "retried",
		Detail: map[string]any{"from": previous}, CreatedAt: now,
	})
	s.emitAudit(ctx, "task.retried", task.ID, nil)
	return task, nil
}

// RecoverStale requeues or fails tasks left running by a crashed process.
func (s *Service) RecoverStale(ctx context.Context, olderThan time.Duration) (int, error) {
	now := s.now().UTC()
	count, err := s.repo.RequeueStale(ctx, now.Add(-olderThan), now)
	if err == nil && count > 0 {
		s.emitAudit(ctx, "task.stale_recovered", "", map[string]any{"count": count})
	}
	return count, err
}

// ProcessOne claims and executes at most one due task.
func (s *Service) ProcessOne(ctx context.Context, now time.Time) (bool, error) {
	claimed, err := s.repo.ClaimDue(ctx, now, 1)
	if err != nil {
		return false, err
	}
	if len(claimed) == 0 {
		return false, nil
	}
	task := &claimed[0]
	_ = s.repo.AddEvent(ctx, Event{
		ID: idgen.NewUUID(), TaskID: task.ID, EventType: "started",
		Detail: map[string]any{"attempt": task.Attempts}, CreatedAt: now,
	})
	s.emitAudit(ctx, "task.started", task.ID, map[string]any{"attempt": task.Attempts})

	handler, ok := s.handlers[task.Type]
	var result map[string]any
	var runErr error
	if !ok {
		runErr = fmt.Errorf("no handler registered for task type %s", task.Type)
	} else {
		timeout := s.timeout
		if timeout <= 0 {
			timeout = 45 * time.Second
		}
		runCtx, cancel := context.WithTimeout(ctx, timeout)
		result, runErr = handler(runCtx, task)
		cancel()
	}
	if result == nil {
		result = map[string]any{}
	}

	// Reload to observe cancellation requested while the handler was running.
	latest, err := s.repo.Get(context.Background(), task.ID)
	if err == nil {
		task.CancelRequested = latest.CancelRequested
	}
	finish := s.now().UTC()
	task.UpdatedAt = finish
	task.Result = result

	if task.CancelRequested {
		task.Status = StatusCancelled
		task.Error = ""
		task.FinishedAt = &finish
		if err := s.repo.Update(context.Background(), task); err != nil {
			return true, err
		}
		_ = s.repo.AddEvent(context.Background(), Event{
			ID: idgen.NewUUID(), TaskID: task.ID, EventType: "cancelled",
			Detail: map[string]any{"after_attempt": task.Attempts}, CreatedAt: finish,
		})
		s.emitAudit(context.Background(), "task.cancelled", task.ID, map[string]any{"attempt": task.Attempts})
		return true, nil
	}

	if runErr != nil {
		task.Error = runErr.Error()
		if task.Attempts < task.MaxAttempts {
			backoff := time.Duration(1<<min(task.Attempts, 8)) * time.Second
			if backoff > 5*time.Minute {
				backoff = 5 * time.Minute
			}
			task.Status = StatusScheduled
			task.RunAt = finish.Add(backoff)
			if err := s.repo.Update(context.Background(), task); err != nil {
				return true, err
			}
			_ = s.repo.AddEvent(context.Background(), Event{
				ID: idgen.NewUUID(), TaskID: task.ID, EventType: "retry_scheduled",
				Detail:    map[string]any{"attempt": task.Attempts, "backoff_seconds": int(backoff.Seconds()), "error": runErr.Error()},
				CreatedAt: finish,
			})
			s.emitAudit(context.Background(), "task.retry_scheduled", task.ID, map[string]any{"attempt": task.Attempts})
			return true, nil
		}
		task.Status = StatusFailed
		task.FinishedAt = &finish
		if err := s.repo.Update(context.Background(), task); err != nil {
			return true, err
		}
		_ = s.repo.AddEvent(context.Background(), Event{
			ID: idgen.NewUUID(), TaskID: task.ID, EventType: "failed",
			Detail: map[string]any{"attempt": task.Attempts, "error": runErr.Error()}, CreatedAt: finish,
		})
		s.emitAudit(context.Background(), "task.failed", task.ID, map[string]any{"attempt": task.Attempts})
		return true, nil
	}

	task.Status = StatusSucceeded
	task.Error = ""
	task.FinishedAt = &finish
	if err := s.repo.Update(context.Background(), task); err != nil {
		return true, err
	}
	_ = s.repo.AddEvent(context.Background(), Event{
		ID: idgen.NewUUID(), TaskID: task.ID, EventType: "succeeded",
		Detail: map[string]any{"attempt": task.Attempts}, CreatedAt: finish,
	})
	s.emitAudit(context.Background(), "task.succeeded", task.ID, map[string]any{"attempt": task.Attempts})
	return true, nil
}

// ProcessDue drains all currently due tasks.
func (s *Service) ProcessDue(ctx context.Context, now time.Time) (int, error) {
	processed := 0
	for i := 0; i < 100; i++ {
		if ctx.Err() != nil {
			return processed, ctx.Err()
		}
		did, err := s.ProcessOne(ctx, now)
		if err != nil {
			return processed, err
		}
		if !did {
			break
		}
		processed++
	}
	return processed, nil
}

// Run polls for due tasks until the context is cancelled.
func (s *Service) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_, _ = s.ProcessDue(ctx, s.now().UTC())
		}
	}
}
