package personality

import (
	"context"
	"errors"
	"testing"
)

func TestFixedCoreCannotBeOverridden(t *testing.T) {
	svc := NewService(NewMemoryRepository())
	ctx := context.Background()

	for _, key := range []string{"name", "role", "philosophy", "fixed_core", "traits"} {
		_, err := svc.UpdateAdaptive(ctx, map[string]any{key: "hacked"}, "owner")
		if !errors.Is(err, ErrImmutable) {
			t.Fatalf("key %s: expected ErrImmutable, got %v", key, err)
		}
	}
	if _, err := svc.UpdateAdaptive(ctx, map[string]any{"warmth": 11}, "owner"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected range validation error, got %v", err)
	}
	if _, err := svc.UpdateAdaptive(ctx, map[string]any{"tone": "robotic"}, "owner"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected tone validation error, got %v", err)
	}
	effective, err := svc.Resolve(ctx)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if effective.FixedCore.Name != "Fala" || effective.FixedCore.Philosophy != "Friend First, Assistant Second" {
		t.Fatalf("unexpected fixed core: %+v", effective.FixedCore)
	}
}

func TestVersioningAndRollback(t *testing.T) {
	svc := NewService(NewMemoryRepository())
	ctx := context.Background()

	p2, err := svc.UpdateAdaptive(ctx, map[string]any{"tone": "playful", "warmth": 9, "humor_level": 8}, "owner")
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if p2.Version != 2 || !p2.Active {
		t.Fatalf("unexpected profile: %+v", p2)
	}
	p3, err := svc.UpdateAdaptive(ctx, map[string]any{"tone": "calm", "verbosity": 3}, "owner")
	if err != nil {
		t.Fatalf("update 2: %v", err)
	}
	if p3.Version != 3 {
		t.Fatalf("expected version 3, got %d", p3.Version)
	}
	effective, _ := svc.Resolve(ctx)
	if effective.Adaptive.Tone != "calm" || effective.Version != 3 {
		t.Fatalf("expected active calm v3, got %+v", effective)
	}
	rolled, err := svc.ActivateVersion(ctx, 2)
	if err != nil || rolled.Version != 2 {
		t.Fatalf("activate v2: %+v err=%v", rolled, err)
	}
	effective, _ = svc.Resolve(ctx)
	if effective.Adaptive.Tone != "playful" || effective.Adaptive.Warmth != 9 {
		t.Fatalf("expected rollback to playful, got %+v", effective.Adaptive)
	}
	versions, err := svc.ListVersions(ctx)
	if err != nil || len(versions) != 3 {
		t.Fatalf("expected 3 versions, got %d err=%v", len(versions), err)
	}
}
