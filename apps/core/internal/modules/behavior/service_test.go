package behavior

import (
	"context"
	"errors"
	"testing"
	"time"
)

func newBehaviorService() (*Service, *time.Time) {
	svc := NewService(NewMemoryRepository())
	now := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	svc.SetClock(func() time.Time { return now })
	return svc, &now
}

func TestQuietHoursCooldownAndFrequency(t *testing.T) {
	ctx := context.Background()
	svc, now := newBehaviorService()

	quiet := QuietHours{Enabled: true, Start: "22:00", End: "07:00", Timezone: "UTC"}
	cooldown := 600
	maxDaily := 2
	if _, err := svc.UpdateProfile(ctx, UpdateInput{Name: "default", QuietHours: &quiet, CooldownSeconds: &cooldown, MaxProactivePerDay: &maxDaily}); err != nil {
		t.Fatalf("update profile: %v", err)
	}

	*now = time.Date(2026, 3, 1, 23, 30, 0, 0, time.UTC)
	res, err := svc.EvaluateTrigger(ctx, EvaluateInput{TriggerType: "proactive_initiation", Consent: true})
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if res.Allowed || res.Reason != "quiet_hours" {
		t.Fatalf("expected quiet hours suppression, got %+v", res)
	}

	*now = time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)
	res, _ = svc.EvaluateTrigger(ctx, EvaluateInput{TriggerType: "proactive_initiation", Consent: true})
	if !res.Allowed || res.Status != "scheduled" {
		t.Fatalf("expected allowed trigger, got %+v", res)
	}
	res, _ = svc.EvaluateTrigger(ctx, EvaluateInput{TriggerType: "proactive_initiation", Consent: true})
	if res.Allowed || res.Reason != "cooldown" {
		t.Fatalf("expected cooldown suppression, got %+v", res)
	}

	*now = now.Add(11 * time.Minute)
	res, _ = svc.EvaluateTrigger(ctx, EvaluateInput{TriggerType: "proactive_initiation", Consent: true})
	if !res.Allowed {
		t.Fatalf("expected second allowed trigger, got %+v", res)
	}
	*now = now.Add(11 * time.Minute)
	res, _ = svc.EvaluateTrigger(ctx, EvaluateInput{TriggerType: "proactive_initiation", Consent: true})
	if res.Allowed || res.Reason != "frequency_limit" {
		t.Fatalf("expected frequency limit, got %+v", res)
	}
}

func TestProhibitedConsentDisabledAndLifecycle(t *testing.T) {
	ctx := context.Background()
	svc, _ := newBehaviorService()

	res, err := svc.EvaluateTrigger(ctx, EvaluateInput{TriggerType: "screen_monitoring"})
	if err != nil {
		t.Fatalf("prohibited trigger should be recorded as suppressed, got err=%v", err)
	}
	if res.Allowed || res.Reason != "prohibited_hidden_monitoring" {
		t.Fatalf("expected prohibited suppression, got %+v", res)
	}
	res, err = svc.EvaluateTrigger(ctx, EvaluateInput{TriggerType: "context_aware_suggestion", Consent: false})
	if err != nil {
		t.Fatalf("evaluate consent: %v", err)
	}
	if res.Allowed || res.Reason != "consent_required" {
		t.Fatalf("expected consent suppression, got %+v", res)
	}
	if _, err := svc.EvaluateTrigger(ctx, EvaluateInput{TriggerType: "unknown_trigger"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected unsupported trigger error, got %v", err)
	}
	res, _ = svc.EvaluateTrigger(ctx, EvaluateInput{TriggerType: "activity_companionship"})
	if !res.Allowed || res.Trigger == nil {
		t.Fatalf("expected allowed trigger with record, got %+v", res)
	}
	delivered, err := svc.UpdateTriggerStatus(ctx, res.Trigger.ID, "delivered")
	if err != nil || delivered.Status != "delivered" || delivered.DeliveredAt == nil {
		t.Fatalf("deliver trigger: %+v err=%v", delivered, err)
	}
	if _, err := svc.UpdateTriggerStatus(ctx, res.Trigger.ID, "cancelled"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected terminal transition error, got %v", err)
	}
}

func TestContinuity(t *testing.T) {
	ctx := context.Background()
	svc, now := newBehaviorService()
	if err := svc.RecordInteraction(ctx, "conv-1"); err != nil {
		t.Fatalf("record interaction: %v", err)
	}
	*now = now.Add(13 * time.Hour)
	continuity, err := svc.Continuity(ctx)
	if err != nil {
		t.Fatalf("continuity: %v", err)
	}
	if !continuity.IsReturning || continuity.LastConversationID == nil || *continuity.LastConversationID != "conv-1" {
		t.Fatalf("unexpected continuity: %+v", continuity)
	}
	if continuity.HoursSinceLastInteraction == nil || *continuity.HoursSinceLastInteraction != 13 {
		t.Fatalf("unexpected hours since interaction: %+v", continuity.HoursSinceLastInteraction)
	}
}
