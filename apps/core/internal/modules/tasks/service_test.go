package tasks

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestTaskLifecycleRetryAndCancel(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepository()
	svc := NewService(repo)
	now := time.Date(2026, 4, 1, 10, 0, 0, 0, time.UTC)
	svc.SetClock(func() time.Time { return now })
	svc.RegisterHandler("noop", func(_ context.Context, _ *Task) (map[string]any, error) {
		return map[string]any{"ok": true}, nil
	})

	attempts := 0
	svc.RegisterHandler("flaky", func(_ context.Context, _ *Task) (map[string]any, error) {
		attempts++
		if attempts == 1 {
			return nil, errors.New("temporary failure")
		}
		return map[string]any{"attempts": attempts}, nil
	})

	task, err := svc.Create(ctx, CreateInput{Type: "flaky", MaxAttempts: 2})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if task.Status != StatusQueued {
		t.Fatalf("expected queued, got %s", task.Status)
	}
	processed, err := svc.ProcessDue(ctx, now)
	if err != nil || processed != 1 {
		t.Fatalf("process first: processed=%d err=%v", processed, err)
	}
	detail, _ := svc.Get(ctx, task.ID)
	if detail.Task.Status != StatusScheduled || detail.Task.Attempts != 1 || detail.Task.Error == "" {
		t.Fatalf("expected scheduled retry after failure, got %+v", detail.Task)
	}
	processed, _ = svc.ProcessDue(ctx, now)
	if processed != 0 {
		t.Fatalf("expected backoff to delay task, processed=%d", processed)
	}
	now = now.Add(10 * time.Second)
	processed, _ = svc.ProcessDue(ctx, now)
	if processed != 1 {
		t.Fatalf("expected retry to run after backoff, processed=%d", processed)
	}
	detail, _ = svc.Get(ctx, task.ID)
	if detail.Task.Status != StatusSucceeded || detail.Task.Attempts != 2 {
		t.Fatalf("expected succeeded after retry, got %+v", detail.Task)
	}
	if len(detail.Events) < 4 {
		t.Fatalf("expected lifecycle events, got %d", len(detail.Events))
	}

	cancelled, err := svc.Create(ctx, CreateInput{Type: "noop", RunAt: ptrTime(now.Add(time.Hour))})
	if err != nil {
		t.Fatal(err)
	}
	if cancelled.Status != StatusScheduled {
		t.Fatalf("expected scheduled, got %s", cancelled.Status)
	}
	cancelled, err = svc.Cancel(ctx, cancelled.ID)
	if err != nil || cancelled.Status != StatusCancelled {
		t.Fatalf("cancel scheduled: %+v err=%v", cancelled, err)
	}
	cancelDetail, _ := svc.Get(ctx, cancelled.ID)
	foundCancelledEvent := false
	for _, ev := range cancelDetail.Events {
		if ev.EventType == "cancelled" && ev.Detail["from"] == StatusScheduled {
			foundCancelledEvent = true
		}
	}
	if !foundCancelledEvent {
		t.Fatalf("expected cancelled event to record previous status, got %+v", cancelDetail.Events)
	}
	if _, err := svc.Cancel(ctx, cancelled.ID); !errors.Is(err, ErrState) {
		t.Fatalf("expected state error on double cancel, got %v", err)
	}
	retried, err := svc.Retry(ctx, cancelled.ID)
	if err != nil || retried.Status != StatusQueued || retried.Attempts != 0 {
		t.Fatalf("retry cancelled: %+v err=%v", retried, err)
	}
}

func TestCancelRunningAndStaleRecovery(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepository()
	svc := NewService(repo)
	now := time.Date(2026, 4, 1, 10, 0, 0, 0, time.UTC)
	svc.SetClock(func() time.Time { return now })
	svc.RegisterHandler("noop", func(_ context.Context, _ *Task) (map[string]any, error) {
		return map[string]any{"ok": true}, nil
	})

	started := make(chan struct{})
	release := make(chan struct{})
	svc.RegisterHandler("slow", func(_ context.Context, _ *Task) (map[string]any, error) {
		close(started)
		<-release
		return map[string]any{"done": true}, nil
	})
	task, _ := svc.Create(ctx, CreateInput{Type: "slow"})
	done := make(chan struct{})
	go func() {
		_, _ = svc.ProcessOne(ctx, now)
		close(done)
	}()
	<-started
	if _, err := svc.Cancel(ctx, task.ID); err != nil {
		t.Fatalf("cancel running: %v", err)
	}
	mid, _ := svc.Get(ctx, task.ID)
	if !mid.Task.CancelRequested || mid.Task.Status != StatusRunning {
		t.Fatalf("expected running with cancel requested, got %+v", mid.Task)
	}
	close(release)
	<-done
	detail, _ := svc.Get(ctx, task.ID)
	if detail.Task.Status != StatusCancelled {
		t.Fatalf("expected cancelled after handler finished, got %s", detail.Task.Status)
	}

	// Stale recovery: simulate a crashed worker leaving a task running.
	stale, _ := svc.Create(ctx, CreateInput{Type: "noop", MaxAttempts: 2})
	_, _ = repo.ClaimDue(ctx, now, 10)
	now = now.Add(2 * time.Hour)
	count, err := svc.RecoverStale(ctx, time.Hour)
	if err != nil || count != 1 {
		t.Fatalf("recover stale: count=%d err=%v", count, err)
	}
	detail, _ = svc.Get(ctx, stale.ID)
	if detail.Task.Status != StatusScheduled {
		t.Fatalf("expected stale task requeued, got %s", detail.Task.Status)
	}
}

func TestCreateRejectsUnregisteredTaskType(t *testing.T) {
	svc := NewService(NewMemoryRepository())
	if _, err := svc.Create(context.Background(), CreateInput{Type: "missing_handler"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected unregistered type rejection, got %v", err)
	}
}

func TestHandlerExecutionTimeoutUsesConfiguredLimit(t *testing.T) {
	ctx := context.Background()
	svc := NewService(NewMemoryRepository())
	now := time.Date(2026, 4, 1, 10, 0, 0, 0, time.UTC)
	svc.SetClock(func() time.Time { return now })
	svc.SetExecutionTimeout(35 * time.Millisecond)

	var sawDeadline bool
	svc.RegisterHandler("bounded", func(ctx context.Context, _ *Task) (map[string]any, error) {
		deadline, ok := ctx.Deadline()
		sawDeadline = ok && time.Until(deadline) <= 35*time.Millisecond
		<-ctx.Done()
		return nil, ctx.Err()
	})
	if _, err := svc.Create(ctx, CreateInput{Type: "bounded", MaxAttempts: 1}); err != nil {
		t.Fatalf("create: %v", err)
	}
	if processed, err := svc.ProcessDue(ctx, now); err != nil || processed != 1 {
		t.Fatalf("process: processed=%d err=%v", processed, err)
	}
	if !sawDeadline {
		t.Fatal("expected handler context to carry configured execution deadline")
	}
	detail, err := svc.List(ctx, Filter{Status: StatusFailed})
	if err != nil || len(detail) != 1 || detail[0].Status != StatusFailed {
		t.Fatalf("expected timed-out single-attempt task to fail, got %+v err=%v", detail, err)
	}
}

func ptrTime(t time.Time) *time.Time { return &t }
