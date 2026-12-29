package auth

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestSetupLoginAndAuthenticate(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepository()
	svc := NewService(repo, 24*time.Hour)
	now := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
	svc.SetClock(func() time.Time { return now })

	configured, err := svc.Status(ctx)
	if err != nil || configured {
		t.Fatalf("expected unconfigured, got configured=%v err=%v", configured, err)
	}
	token, err := svc.Setup(ctx, "123456")
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	if token == "" {
		t.Fatal("expected session token")
	}
	if _, err := svc.Setup(ctx, "654321"); !errors.Is(err, ErrAlreadyConfigured) {
		t.Fatalf("expected ErrAlreadyConfigured, got %v", err)
	}
	if err := svc.Authenticate(ctx, token); err != nil {
		t.Fatalf("authenticate new session: %v", err)
	}
	loginToken, err := svc.Login(ctx, "123456")
	if err != nil || loginToken == "" {
		t.Fatalf("login: token=%q err=%v", loginToken, err)
	}
	if err := svc.Logout(ctx, loginToken); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if err := svc.Authenticate(ctx, loginToken); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("expected unauthenticated after logout, got %v", err)
	}
}

func TestLockoutAndExpiry(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepository()
	svc := NewService(repo, time.Hour)
	now := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
	svc.SetClock(func() time.Time { return now })

	if _, err := svc.Setup(ctx, "correct-horse"); err != nil {
		t.Fatalf("setup: %v", err)
	}
	for i := 0; i < MaxFailures-1; i++ {
		if _, err := svc.Login(ctx, "wrong-pin"); !errors.Is(err, ErrInvalidPIN) {
			t.Fatalf("attempt %d: expected invalid pin, got %v", i, err)
		}
	}
	if _, err := svc.Login(ctx, "wrong-pin"); !errors.Is(err, ErrLocked) {
		t.Fatalf("expected lock on final failed attempt, got %v", err)
	}
	if _, err := svc.Login(ctx, "correct-horse"); !errors.Is(err, ErrLocked) {
		t.Fatalf("expected locked, got %v", err)
	}
	now = now.Add(LockDuration + time.Minute)
	if _, err := svc.Login(ctx, "correct-horse"); err != nil {
		t.Fatalf("expected login after lock expiry, got %v", err)
	}
	now = now.Add(PINLifetime + time.Hour)
	if _, err := svc.Login(ctx, "correct-horse"); !errors.Is(err, ErrExpired) {
		t.Fatalf("expected expired PIN, got %v", err)
	}
}

func TestConcurrentFailureUpdatesAreAtomic(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepository()
	svc := NewService(repo, time.Hour)
	if _, err := svc.Setup(ctx, "correct-horse"); err != nil {
		t.Fatalf("setup: %v", err)
	}

	const attempts = 16
	deadline := time.Now().Add(LockDuration)
	var wg sync.WaitGroup
	errs := make(chan error, attempts)
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- repo.UpdateFailures(ctx, 1, 1, &deadline)
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("record concurrent failure: %v", err)
		}
	}
	creds, err := repo.GetCredentials(ctx)
	if err != nil {
		t.Fatalf("get credentials: %v", err)
	}
	if creds.Failures != attempts {
		t.Fatalf("expected %d atomic failures, got %d", attempts, creds.Failures)
	}
	if creds.LockUntil == nil {
		t.Fatal("expected lock deadline after threshold")
	}
}

func TestInvalidPINFormat(t *testing.T) {
	svc := NewService(NewMemoryRepository(), time.Hour)
	if _, err := svc.Setup(context.Background(), "12"); !errors.Is(err, ErrInvalidPINFormat) {
		t.Fatalf("expected invalid format, got %v", err)
	}
}
