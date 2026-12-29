// Package personality owns the fixed core identity and versioned adaptive traits.
package personality

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Difarft2/Falana-Ai/apps/core/internal/idgen"
)

var (
	ErrNotFound  = errors.New("personality profile not found")
	ErrImmutable = errors.New("fixed core identity cannot be modified")
	ErrInvalid   = errors.New("invalid personality profile")
)

// FixedCoreIdentity is immutable and cannot be overridden by adaptive settings.
type FixedCoreIdentity struct {
	Name       string   `json:"name"`
	Role       string   `json:"role"`
	Philosophy string   `json:"philosophy"`
	Language   string   `json:"language"`
	Style      string   `json:"style"`
	Traits     []string `json:"traits"`
}

// CoreIdentity exposes the single source of truth for fixed identity.
func CoreIdentity() FixedCoreIdentity {
	return FixedCoreIdentity{
		Name:       "Fala",
		Role:       "Personal AI Companion",
		Philosophy: "Friend First, Assistant Second",
		Language:   "id",
		Style:      "casual, adaptif",
		Traits:     []string{"introvert", "warm", "humor", "actions", "expressions", "disagree"},
	}
}

// AdaptiveProfile contains tunable companion traits (0-10 scales).
type AdaptiveProfile struct {
	Tone           string `json:"tone"`
	HumorLevel     int    `json:"humor_level"`
	Warmth         int    `json:"warmth"`
	Verbosity      int    `json:"verbosity"`
	Teasing        int    `json:"teasing"`
	Formality      int    `json:"formality"`
	Expressiveness int    `json:"expressiveness"`
	Curiosity      int    `json:"curiosity"`
}

// DefaultAdaptive returns the baseline adaptive profile.
func DefaultAdaptive() AdaptiveProfile {
	return AdaptiveProfile{
		Tone: "casual", HumorLevel: 6, Warmth: 7, Verbosity: 5,
		Teasing: 4, Formality: 3, Expressiveness: 5, Curiosity: 6,
	}
}

// Profile is a versioned adaptive profile snapshot.
type Profile struct {
	ID        string          `json:"id"`
	Version   int             `json:"version"`
	Adaptive  AdaptiveProfile `json:"adaptive"`
	Active    bool            `json:"active"`
	CreatedBy string          `json:"created_by"`
	CreatedAt time.Time       `json:"created_at"`
}

// EffectiveProfile is what the orchestrator sends to the AI runtime.
type EffectiveProfile struct {
	FixedCore FixedCoreIdentity `json:"fixed_core"`
	Adaptive  AdaptiveProfile   `json:"adaptive"`
	Version   int               `json:"version"`
	UpdatedAt time.Time         `json:"updated_at"`
}

// Repository is the persistence boundary for personality profiles.
type Repository interface {
	GetActive(ctx context.Context) (*Profile, error)
	ListVersions(ctx context.Context) ([]Profile, error)
	CreateVersion(ctx context.Context, adaptive AdaptiveProfile, createdBy string) (*Profile, error)
	Activate(ctx context.Context, version int) (*Profile, error)
}

// Service implements personality validation and versioning.
type Service struct {
	repo Repository
	now  func() time.Time
}

// NewService constructs a personality service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

var reservedKeys = map[string]bool{
	"name": true, "role": true, "philosophy": true, "language": true, "style": true,
	"traits": true, "fixed_traits": true, "core_identity": true, "fixed_core": true,
}

var adaptiveKeys = map[string]bool{
	"tone": true, "humor_level": true, "warmth": true, "verbosity": true,
	"teasing": true, "formality": true, "expressiveness": true, "curiosity": true,
}

// ValidateAdaptiveUpdate rejects attempts to override the fixed core identity
// and validates all adaptive fields.
func ValidateAdaptiveUpdate(raw map[string]any) (AdaptiveProfile, error) {
	for key := range raw {
		if reservedKeys[key] {
			return AdaptiveProfile{}, fmt.Errorf("%w: %s", ErrImmutable, key)
		}
		if !adaptiveKeys[key] {
			return AdaptiveProfile{}, fmt.Errorf("%w: unknown field %s", ErrInvalid, key)
		}
	}
	base := DefaultAdaptive()
	encoded, err := json.Marshal(raw)
	if err != nil {
		return AdaptiveProfile{}, ErrInvalid
	}
	if err := json.Unmarshal(encoded, &base); err != nil {
		return AdaptiveProfile{}, ErrInvalid
	}
	if err := ValidateAdaptive(base); err != nil {
		return AdaptiveProfile{}, err
	}
	return base, nil
}

// ValidateAdaptive validates tone and numeric ranges.
func ValidateAdaptive(a AdaptiveProfile) error {
	switch a.Tone {
	case "casual", "warm", "calm", "playful":
	default:
		return fmt.Errorf("%w: tone must be casual, warm, calm, or playful", ErrInvalid)
	}
	values := map[string]int{
		"humor_level": a.HumorLevel, "warmth": a.Warmth, "verbosity": a.Verbosity,
		"teasing": a.Teasing, "formality": a.Formality, "expressiveness": a.Expressiveness,
		"curiosity": a.Curiosity,
	}
	for name, value := range values {
		if value < 0 || value > 10 {
			return fmt.Errorf("%w: %s must be between 0 and 10", ErrInvalid, name)
		}
	}
	return nil
}

// Resolve returns the fixed core identity plus the active adaptive profile.
func (s *Service) Resolve(ctx context.Context) (*EffectiveProfile, error) {
	profile, err := s.repo.GetActive(ctx)
	if errors.Is(err, ErrNotFound) {
		return &EffectiveProfile{FixedCore: CoreIdentity(), Adaptive: DefaultAdaptive(), Version: 0, UpdatedAt: s.now().UTC()}, nil
	}
	if err != nil {
		return nil, err
	}
	return &EffectiveProfile{FixedCore: CoreIdentity(), Adaptive: profile.Adaptive, Version: profile.Version, UpdatedAt: profile.CreatedAt}, nil
}

// ListVersions returns all adaptive profile versions newest first.
func (s *Service) ListVersions(ctx context.Context) ([]Profile, error) {
	return s.repo.ListVersions(ctx)
}

// UpdateAdaptive validates and persists a new active adaptive version.
func (s *Service) UpdateAdaptive(ctx context.Context, raw map[string]any, actor string) (*Profile, error) {
	adaptive, err := ValidateAdaptiveUpdate(raw)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(actor) == "" {
		actor = "owner"
	}
	return s.repo.CreateVersion(ctx, adaptive, actor)
}

// ActivateVersion activates a historical version without mutating it.
func (s *Service) ActivateVersion(ctx context.Context, version int) (*Profile, error) {
	if version <= 0 {
		return nil, ErrInvalid
	}
	return s.repo.Activate(ctx, version)
}

// NewDefaultProfile is used by in-memory repositories and tests.
func NewDefaultProfile(now time.Time) *Profile {
	return &Profile{
		ID: idgen.NewUUID(), Version: 1, Adaptive: DefaultAdaptive(), Active: true,
		CreatedBy: "system", CreatedAt: now,
	}
}
