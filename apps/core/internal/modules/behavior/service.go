// Package behavior owns companion behavior profiles, timers, quiet hours and
// proactive trigger lifecycle. Core remains the policy authority.
package behavior

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Difarft2/Falana-Ai/apps/core/internal/idgen"
)

var (
	ErrNotFound = errors.New("behavior resource not found")
	ErrInvalid  = errors.New("invalid behavior input")
)

var prohibitedTriggers = map[string]bool{
	"hidden_monitoring": true, "screen_monitoring": true, "screen_awareness": true,
	"microphone_monitoring": true, "microphone_access": true, "file_access": true,
	"file_access_without_permission": true, "location_tracking": true, "camera_access": true,
}

var allowedTriggers = map[string]bool{
	"proactive_initiation": true, "activity_companionship": true, "expressive_reaction": true,
	"context_aware_suggestion": true, "context_awareness": true,
	"project_followup": true, "background_awareness": true, "interaction_continuity": true,
}

var proactiveTriggers = map[string]bool{
	"proactive_initiation": true, "activity_companionship": true,
	"context_aware_suggestion": true, "project_followup": true,
}

// Settings are behavior capability flags.
type Settings struct {
	ProactiveInitiation   bool `json:"proactive_initiation"`
	ActivityCompanionship bool `json:"activity_companionship"`
	ExpressiveReactions   bool `json:"expressive_reactions"`
	ContextAwareness      bool `json:"context_awareness"`
	ContextualSuggestions bool `json:"contextual_suggestions"`
	ProjectFollowup       bool `json:"project_followup"`
	BackgroundAwareness   bool `json:"background_awareness"`
	InteractionContinuity bool `json:"interaction_continuity"`
}

// QuietHours configures a local-time quiet window.
type QuietHours struct {
	Enabled  bool   `json:"enabled"`
	Start    string `json:"start"`
	End      string `json:"end"`
	Timezone string `json:"timezone"`
}

// Profile is a versioned behavior profile.
type Profile struct {
	ID                 string     `json:"id"`
	Version            int        `json:"version"`
	Name               string     `json:"name"`
	Settings           Settings   `json:"settings"`
	QuietHours         QuietHours `json:"quiet_hours"`
	CooldownSeconds    int        `json:"cooldown_seconds"`
	MaxProactivePerDay int        `json:"max_proactive_per_day"`
	Active             bool       `json:"active"`
	CreatedAt          time.Time  `json:"created_at"`
}

// UpdateInput configures a new versioned behavior profile.
type UpdateInput struct {
	Name               string      `json:"name"`
	Settings           *Settings   `json:"settings"`
	QuietHours         *QuietHours `json:"quiet_hours"`
	CooldownSeconds    *int        `json:"cooldown_seconds"`
	MaxProactivePerDay *int        `json:"max_proactive_per_day"`
}

// State tracks interaction continuity and proactive rate limits.
type State struct {
	LastInteractionAt  *time.Time     `json:"last_interaction_at,omitempty"`
	LastConversationID *string        `json:"last_conversation_id,omitempty"`
	LastProactiveAt    *time.Time     `json:"last_proactive_at,omitempty"`
	ProactiveCount     int            `json:"proactive_count"`
	ProactiveDate      string         `json:"proactive_date"`
	TriggerStats       map[string]int `json:"trigger_stats"`
	UpdatedAt          time.Time      `json:"updated_at"`
}

// TriggerEvent is a proactive trigger lifecycle record.
type TriggerEvent struct {
	ID             string         `json:"id"`
	TriggerType    string         `json:"trigger_type"`
	Status         string         `json:"status"`
	Reason         string         `json:"reason"`
	ScheduledFor   *time.Time     `json:"scheduled_for,omitempty"`
	DeliveredAt    *time.Time     `json:"delivered_at,omitempty"`
	ConversationID *string        `json:"conversation_id,omitempty"`
	Payload        map[string]any `json:"payload"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

// EvaluateInput requests a trigger policy decision.
type EvaluateInput struct {
	TriggerType    string         `json:"trigger_type"`
	Context        map[string]any `json:"context"`
	Consent        bool           `json:"consent"`
	ConversationID *string        `json:"conversation_id"`
	ScheduledFor   *time.Time     `json:"scheduled_for"`
}

// EvaluateResult reports the policy decision and trigger record.
type EvaluateResult struct {
	Allowed        bool          `json:"allowed"`
	Status         string        `json:"status"`
	Reason         string        `json:"reason"`
	ProfileVersion int           `json:"profile_version"`
	Trigger        *TriggerEvent `json:"trigger,omitempty"`
	EvaluatedAt    time.Time     `json:"evaluated_at"`
}

// Continuity summarises interaction continuity for prompts/UI.
type Continuity struct {
	LastInteractionAt         *time.Time `json:"last_interaction_at,omitempty"`
	LastConversationID        *string    `json:"last_conversation_id,omitempty"`
	IsReturning               bool       `json:"is_returning"`
	HoursSinceLastInteraction *float64   `json:"hours_since_last_interaction,omitempty"`
}

// Repository is the persistence boundary for companion behavior.
type Repository interface {
	GetActiveProfile(ctx context.Context) (*Profile, error)
	ListProfiles(ctx context.Context) ([]Profile, error)
	CreateProfile(ctx context.Context, p *Profile) (*Profile, error)
	GetState(ctx context.Context) (*State, error)
	SaveState(ctx context.Context, state *State) error
	CreateTrigger(ctx context.Context, t *TriggerEvent) error
	UpdateTrigger(ctx context.Context, t *TriggerEvent) error
	GetTrigger(ctx context.Context, id string) (*TriggerEvent, error)
	ListTriggers(ctx context.Context, limit int) ([]TriggerEvent, error)
}

// Service implements behavior policy and lifecycle.
type Service struct {
	repo Repository
	now  func() time.Time
}

// NewService constructs a behavior service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

// SetClock overrides the clock for tests.
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// DefaultSettings enables all documented behavior capabilities.
func DefaultSettings() Settings {
	return Settings{
		ProactiveInitiation: true, ActivityCompanionship: true, ExpressiveReactions: true,
		ContextAwareness: true, ContextualSuggestions: true, ProjectFollowup: true,
		BackgroundAwareness: true, InteractionContinuity: true,
	}
}

// QuietSettings is the conservative quiet preset.
func QuietSettings() Settings {
	return Settings{
		ProactiveInitiation: false, ActivityCompanionship: false, ExpressiveReactions: true,
		ContextAwareness: true, ContextualSuggestions: false, ProjectFollowup: false,
		BackgroundAwareness: false, InteractionContinuity: true,
	}
}

// DefaultProfile returns the baseline profile.
func DefaultProfile(now time.Time) *Profile {
	return &Profile{
		ID: idgen.NewUUID(), Version: 1, Name: "default", Settings: DefaultSettings(),
		QuietHours:      QuietHours{Enabled: false, Start: "22:00", End: "07:00", Timezone: "UTC"},
		CooldownSeconds: 1800, MaxProactivePerDay: 3, Active: true, CreatedAt: now,
	}
}

func validateQuietHours(q QuietHours) error {
	if _, err := time.Parse("15:04", q.Start); err != nil {
		return fmt.Errorf("%w: quiet_hours.start must be HH:MM", ErrInvalid)
	}
	if _, err := time.Parse("15:04", q.End); err != nil {
		return fmt.Errorf("%w: quiet_hours.end must be HH:MM", ErrInvalid)
	}
	if q.Timezone == "" {
		return fmt.Errorf("%w: quiet_hours.timezone required", ErrInvalid)
	}
	if _, err := time.LoadLocation(q.Timezone); err != nil {
		return fmt.Errorf("%w: invalid timezone", ErrInvalid)
	}
	return nil
}

// ActiveProfile returns the active behavior profile.
func (s *Service) ActiveProfile(ctx context.Context) (*Profile, error) {
	p, err := s.repo.GetActiveProfile(ctx)
	if errors.Is(err, ErrNotFound) {
		return DefaultProfile(s.now().UTC()), nil
	}
	return p, err
}

// Profiles lists behavior profile versions.
func (s *Service) Profiles(ctx context.Context) ([]Profile, error) {
	return s.repo.ListProfiles(ctx)
}

// UpdateProfile validates and persists a new behavior profile version.
func (s *Service) UpdateProfile(ctx context.Context, in UpdateInput) (*Profile, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = "custom"
	}
	if name != "default" && name != "quiet" && name != "friendly" && name != "custom" {
		return nil, fmt.Errorf("%w: unknown profile name", ErrInvalid)
	}
	base := DefaultProfile(s.now().UTC())
	var settings Settings
	switch name {
	case "quiet":
		settings = QuietSettings()
	case "friendly":
		settings = DefaultSettings()
	default:
		settings = DefaultSettings()
	}
	if in.Settings != nil {
		settings = *in.Settings
	}
	quiet := base.QuietHours
	if in.QuietHours != nil {
		quiet = *in.QuietHours
	}
	if err := validateQuietHours(quiet); err != nil {
		return nil, err
	}
	cooldown := base.CooldownSeconds
	if in.CooldownSeconds != nil {
		if *in.CooldownSeconds < 0 || *in.CooldownSeconds > 604800 {
			return nil, fmt.Errorf("%w: cooldown_seconds out of range", ErrInvalid)
		}
		cooldown = *in.CooldownSeconds
	}
	maxDaily := base.MaxProactivePerDay
	if in.MaxProactivePerDay != nil {
		if *in.MaxProactivePerDay < 0 || *in.MaxProactivePerDay > 100 {
			return nil, fmt.Errorf("%w: max_proactive_per_day out of range", ErrInvalid)
		}
		maxDaily = *in.MaxProactivePerDay
	}
	profile := &Profile{
		ID: idgen.NewUUID(), Name: name, Settings: settings, QuietHours: quiet,
		CooldownSeconds: cooldown, MaxProactivePerDay: maxDaily, Active: true, CreatedAt: s.now().UTC(),
	}
	return s.repo.CreateProfile(ctx, profile)
}

func profileAllows(p *Profile, trigger string) bool {
	switch trigger {
	case "proactive_initiation":
		return p.Settings.ProactiveInitiation
	case "activity_companionship":
		return p.Settings.ActivityCompanionship
	case "expressive_reaction":
		return p.Settings.ExpressiveReactions
	case "context_aware_suggestion", "context_awareness":
		return p.Settings.ContextAwareness && p.Settings.ContextualSuggestions
	case "project_followup":
		return p.Settings.ProjectFollowup
	case "background_awareness":
		return p.Settings.BackgroundAwareness
	case "interaction_continuity":
		return p.Settings.InteractionContinuity
	default:
		return false
	}
}

func inQuietHours(q QuietHours, now time.Time) bool {
	if !q.Enabled {
		return false
	}
	loc, err := time.LoadLocation(q.Timezone)
	if err != nil {
		return true // fail safe: unknown timezone suppresses proactive triggers
	}
	local := now.In(loc)
	start, _ := time.Parse("15:04", q.Start)
	end, _ := time.Parse("15:04", q.End)
	nowMinutes := local.Hour()*60 + local.Minute()
	startMinutes := start.Hour()*60 + start.Minute()
	endMinutes := end.Hour()*60 + end.Minute()
	if startMinutes == endMinutes {
		return false
	}
	if startMinutes < endMinutes {
		return nowMinutes >= startMinutes && nowMinutes < endMinutes
	}
	return nowMinutes >= startMinutes || nowMinutes < endMinutes
}

// CheckPermission returns nil only for allowed triggers; hidden monitoring is always denied.
func CheckPermission(trigger string) error {
	if prohibitedTriggers[trigger] {
		return fmt.Errorf("%w: prohibited trigger %s", ErrInvalid, trigger)
	}
	if !allowedTriggers[trigger] {
		return fmt.Errorf("%w: unsupported trigger %s", ErrInvalid, trigger)
	}
	return nil
}

// EvaluateTrigger enforces permissions, profile settings, quiet hours, cooldown
// and daily frequency limits, and persists a trigger lifecycle record.
func (s *Service) EvaluateTrigger(ctx context.Context, in EvaluateInput) (*EvaluateResult, error) {
	profile, err := s.ActiveProfile(ctx)
	if err != nil {
		return nil, err
	}
	state, err := s.repo.GetState(ctx)
	if err != nil {
		return nil, err
	}
	if state.TriggerStats == nil {
		state.TriggerStats = map[string]int{}
	}
	now := s.now().UTC()
	result := &EvaluateResult{ProfileVersion: profile.Version, EvaluatedAt: now}
	event := &TriggerEvent{
		ID: idgen.NewUUID(), TriggerType: in.TriggerType, ConversationID: in.ConversationID,
		ScheduledFor: in.ScheduledFor, Payload: in.Context, CreatedAt: now, UpdatedAt: now,
	}
	if event.Payload == nil {
		event.Payload = map[string]any{}
	}

	status := "scheduled"
	reason := "allowed"
	allowed := true

	switch {
	case prohibitedTriggers[in.TriggerType]:
		allowed, status, reason = false, "suppressed", "prohibited_hidden_monitoring"
	case !allowedTriggers[in.TriggerType]:
		return nil, fmt.Errorf("%w: unsupported trigger %s", ErrInvalid, in.TriggerType)
	case !profileAllows(profile, in.TriggerType):
		allowed, status, reason = false, "suppressed", "disabled_by_profile"
	case !in.Consent && (in.TriggerType == "context_aware_suggestion" || in.TriggerType == "context_awareness"):
		allowed, status, reason = false, "suppressed", "consent_required"
	case proactiveTriggers[in.TriggerType] && inQuietHours(profile.QuietHours, now):
		allowed, status, reason = false, "suppressed", "quiet_hours"
	case proactiveTriggers[in.TriggerType] && state.LastProactiveAt != nil &&
		now.Sub(*state.LastProactiveAt) < time.Duration(profile.CooldownSeconds)*time.Second:
		allowed, status, reason = false, "suppressed", "cooldown"
	default:
		today := now.In(profileLocation(profile.QuietHours)).Format("2006-01-02")
		count := state.ProactiveCount
		if state.ProactiveDate != today {
			count = 0
		}
		if proactiveTriggers[in.TriggerType] && count >= profile.MaxProactivePerDay {
			allowed, status, reason = false, "suppressed", "frequency_limit"
		}
	}

	if proactiveTriggers[in.TriggerType] {
		today := now.In(profileLocation(profile.QuietHours)).Format("2006-01-02")
		if state.ProactiveDate != today {
			state.ProactiveCount = 0
			state.ProactiveDate = today
		}
		if allowed {
			t := now
			state.LastProactiveAt = &t
			state.ProactiveCount++
			state.ProactiveDate = today
		}
	}
	if state.TriggerStats == nil {
		state.TriggerStats = map[string]int{}
	}
	state.TriggerStats[in.TriggerType]++
	if allowed {
		event.Status = "scheduled"
		event.Reason = reason
	} else {
		event.Status = status
		event.Reason = reason
	}
	state.UpdatedAt = now
	if err := s.repo.SaveState(ctx, state); err != nil {
		return nil, err
	}
	if err := s.repo.CreateTrigger(ctx, event); err != nil {
		return nil, err
	}
	result.Allowed = allowed
	result.Status = event.Status
	result.Reason = reason
	result.Trigger = event
	return result, nil
}

func profileLocation(q QuietHours) *time.Location {
	if loc, err := time.LoadLocation(q.Timezone); err == nil {
		return loc
	}
	return time.UTC
}

// UpdateTriggerStatus advances a trigger through its lifecycle.
func (s *Service) UpdateTriggerStatus(ctx context.Context, id, next string) (*TriggerEvent, error) {
	event, err := s.repo.GetTrigger(ctx, id)
	if err != nil {
		return nil, err
	}
	if event.Status != "scheduled" {
		return nil, fmt.Errorf("%w: trigger is terminal (%s)", ErrInvalid, event.Status)
	}
	now := s.now().UTC()
	switch next {
	case "delivered":
		event.DeliveredAt = &now
	case "cancelled", "expired":
	default:
		return nil, fmt.Errorf("%w: invalid trigger status transition %s -> %s", ErrInvalid, event.Status, next)
	}
	event.Status = next
	event.UpdatedAt = now
	if err := s.repo.UpdateTrigger(ctx, event); err != nil {
		return nil, err
	}
	return event, nil
}

// Triggers lists recent trigger events.
func (s *Service) Triggers(ctx context.Context, limit int) ([]TriggerEvent, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	return s.repo.ListTriggers(ctx, limit)
}

// RecordInteraction updates last interaction state for continuity.
func (s *Service) RecordInteraction(ctx context.Context, conversationID string) error {
	state, err := s.repo.GetState(ctx)
	if err != nil {
		return err
	}
	now := s.now().UTC()
	state.LastInteractionAt = &now
	if conversationID != "" {
		id := conversationID
		state.LastConversationID = &id
	}
	state.UpdatedAt = now
	return s.repo.SaveState(ctx, state)
}

// GetState returns companion state.
func (s *Service) GetState(ctx context.Context) (*State, error) {
	return s.repo.GetState(ctx)
}

// Continuity computes returning-user context.
func (s *Service) Continuity(ctx context.Context) (*Continuity, error) {
	state, err := s.repo.GetState(ctx)
	if err != nil {
		return nil, err
	}
	out := &Continuity{LastInteractionAt: state.LastInteractionAt, LastConversationID: state.LastConversationID}
	if state.LastInteractionAt != nil {
		hours := s.now().UTC().Sub(*state.LastInteractionAt).Hours()
		if hours < 0 {
			hours = 0
		}
		out.HoursSinceLastInteraction = &hours
		out.IsReturning = hours >= 12
	}
	return out, nil
}
