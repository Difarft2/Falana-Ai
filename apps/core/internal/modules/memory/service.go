// Package memory owns the permanent memory engine (separate from conversation history).
package memory

import (
	"context"
	"errors"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Difarft2/Falana-Ai/apps/core/internal/idgen"
)

var (
	ErrNotFound    = errors.New("memory not found")
	ErrInvalid     = errors.New("invalid memory input")
	ErrDuplicate   = errors.New("active or pending memory with this content already exists")
	ErrConflict    = errors.New("memory relation already exists")
	ErrInvalidType = errors.New("invalid memory relation type")
)

var allowedCategories = map[string]bool{
	"preference": true, "fact": true, "relationship": true, "project": true,
	"goal": true, "routine": true, "emotional_pattern": true, "boundary": true, "other": true,
}

var allowedStatuses = map[string]bool{
	"pending": true, "active": true, "archived": true, "deleted": true, "superseded": true,
}

var allowedSensitivities = map[string]bool{"normal": true, "personal": true, "sensitive": true}
var allowedScopes = map[string]bool{"owner_only": true, "restricted": true}
var allowedRelations = map[string]bool{
	"related_to": true, "contradicts": true, "supports": true,
	"updates": true, "part_of": true, "caused_by": true,
}

var secretPattern = regexp.MustCompile(`(?i)\b(password|passwd|api[_ -]?key|token|secret|pin|kata sandi|kode rahasia|private key)\b|bearer\s`)

var stopwords = map[string]bool{
	"yang": true, "dan": true, "di": true, "ke": true, "dari": true, "untuk": true,
	"dengan": true, "saya": true, "aku": true, "kamu": true, "itu": true, "ini": true,
	"the": true, "and": true, "that": true, "this": true, "with": true, "for": true,
	"are": true, "was": true, "have": true, "you": true, "your": true, "about": true,
}

// Memory is a durable long-term memory item.
type Memory struct {
	ID                   string         `json:"id"`
	Content              string         `json:"content"`
	Category             string         `json:"category"`
	SourceType           string         `json:"source_type"`
	SourceConversationID *string        `json:"source_conversation_id,omitempty"`
	SourceMessageID      *string        `json:"source_message_id,omitempty"`
	Provenance           map[string]any `json:"provenance"`
	Confidence           float64        `json:"confidence"`
	Importance           int            `json:"importance"`
	Sensitivity          string         `json:"sensitivity"`
	PermissionScope      string         `json:"permission_scope"`
	Status               string         `json:"status"`
	Revision             int            `json:"revision"`
	AccessCount          int            `json:"access_count"`
	LastAccessedAt       *time.Time     `json:"last_accessed_at,omitempty"`
	ExpiresAt            *time.Time     `json:"expires_at,omitempty"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
	Score                float64        `json:"score,omitempty"`
}

// Revision is an immutable snapshot of a memory after each mutation.
type Revision struct {
	ID              string    `json:"id"`
	MemoryID        string    `json:"memory_id"`
	Revision        int       `json:"revision"`
	Content         string    `json:"content"`
	Category        string    `json:"category"`
	Confidence      float64   `json:"confidence"`
	Importance      int       `json:"importance"`
	Sensitivity     string    `json:"sensitivity"`
	PermissionScope string    `json:"permission_scope"`
	Status          string    `json:"status"`
	Reason          string    `json:"reason"`
	Actor           string    `json:"actor"`
	CreatedAt       time.Time `json:"created_at"`
}

// Relation links two memories.
type Relation struct {
	ID           string    `json:"id"`
	FromMemoryID string    `json:"from_memory_id"`
	ToMemoryID   string    `json:"to_memory_id"`
	RelationType string    `json:"relation_type"`
	CreatedAt    time.Time `json:"created_at"`
}

// Candidate is a proposed memory extracted by the AI runtime.
type Candidate struct {
	Content         string  `json:"content"`
	Category        string  `json:"category"`
	Confidence      float64 `json:"confidence"`
	Importance      int     `json:"importance"`
	Sensitivity     string  `json:"sensitivity"`
	PermissionScope string  `json:"permission_scope"`
	Explicit        bool    `json:"explicit"`
	Reason          string  `json:"reason"`
}

// CandidateProvenance ties extracted candidates to their source turn.
type CandidateProvenance struct {
	ConversationID string
	MessageID      string
	Provider       string
	Model          string
}

// SkippedCandidate explains why a candidate was not persisted.
type SkippedCandidate struct {
	Content string `json:"content"`
	Reason  string `json:"reason"`
}

// EvaluationResult reports what was stored and skipped.
type EvaluationResult struct {
	Stored  []*Memory          `json:"stored"`
	Skipped []SkippedCandidate `json:"skipped"`
}

// CreateInput is used for manual memory creation.
type CreateInput struct {
	Content         string         `json:"content"`
	Category        string         `json:"category"`
	Confidence      float64        `json:"confidence"`
	Importance      int            `json:"importance"`
	Sensitivity     string         `json:"sensitivity"`
	PermissionScope string         `json:"permission_scope"`
	Provenance      map[string]any `json:"provenance"`
	ExpiresAt       *time.Time     `json:"expires_at"`
}

// UpdateInput patches a memory and records a revision.
type UpdateInput struct {
	Content         *string        `json:"content"`
	Category        *string        `json:"category"`
	Confidence      *float64       `json:"confidence"`
	Importance      *int           `json:"importance"`
	Sensitivity     *string        `json:"sensitivity"`
	PermissionScope *string        `json:"permission_scope"`
	Status          *string        `json:"status"`
	Provenance      map[string]any `json:"provenance"`
	Reason          string         `json:"reason"`
	Actor           string         `json:"actor"`
}

// ListFilter filters memory listing.
type ListFilter struct {
	Category string
	Status   string
	Limit    int
}

// SearchOptions controls memory retrieval.
type SearchOptions struct {
	Query             string
	Categories        []string
	Limit             int
	IncludeRestricted bool
	Now               time.Time
}

// Repository is the persistence boundary for memories.
type Repository interface {
	Create(ctx context.Context, m *Memory, rev Revision) error
	Get(ctx context.Context, id string) (*Memory, error)
	List(ctx context.Context, filter ListFilter) ([]Memory, error)
	Update(ctx context.Context, m *Memory, rev Revision) error
	ListRevisions(ctx context.Context, memoryID string) ([]Revision, error)
	AddRelation(ctx context.Context, rel *Relation) error
	ListRelations(ctx context.Context, memoryID string) ([]Relation, error)
	FindDuplicate(ctx context.Context, content string) (*Memory, error)
	ListActive(ctx context.Context, includeRestricted bool, categories []string, limit int) ([]Memory, error)
	TouchAccess(ctx context.Context, ids []string, now time.Time) error
	ArchiveExpired(ctx context.Context, now time.Time) (int, error)
}

// Service implements the permanent memory engine.
type Service struct {
	repo Repository
	now  func() time.Time
}

// NewService constructs the memory service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

// SetClock overrides the clock for tests.
func (s *Service) SetClock(now func() time.Time) { s.now = now }

func clamp(v, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, v))
}

func validateContent(content string) (string, error) {
	content = strings.TrimSpace(content)
	if utf8.RuneCountInString(content) < 3 || utf8.RuneCountInString(content) > 2000 {
		return "", ErrInvalid
	}
	return content, nil
}

// Create stores a manually provided memory with provenance and revision 1.
func (s *Service) Create(ctx context.Context, in CreateInput) (*Memory, error) {
	content, err := validateContent(in.Content)
	if err != nil {
		return nil, err
	}
	category := in.Category
	if category == "" {
		category = "fact"
	}
	if !allowedCategories[category] {
		return nil, ErrInvalid
	}
	sensitivity := in.Sensitivity
	if sensitivity == "" {
		sensitivity = "normal"
	}
	if !allowedSensitivities[sensitivity] {
		return nil, ErrInvalid
	}
	scope := in.PermissionScope
	if scope == "" {
		scope = "owner_only"
	}
	if !allowedScopes[scope] {
		return nil, ErrInvalid
	}
	// Sensitive memories must never be downgraded to the normal retrieval scope.
	if sensitivity == "sensitive" {
		scope = "restricted"
	}
	confidence := in.Confidence
	if confidence <= 0 {
		confidence = 1.0
	}
	if confidence > 1 {
		return nil, ErrInvalid
	}
	importance := in.Importance
	if importance <= 0 {
		importance = 5
	}
	if importance > 10 {
		return nil, ErrInvalid
	}
	if secretPattern.MatchString(content) {
		return nil, ErrInvalid
	}
	now := s.now().UTC()
	provenance := in.Provenance
	if provenance == nil {
		provenance = map[string]any{}
	}
	provenance["source"] = "manual"
	if provenance["created_by"] == nil {
		provenance["created_by"] = "owner"
	}
	m := &Memory{
		ID: idgen.NewUUID(), Content: content, Category: category, SourceType: "manual",
		Provenance: provenance, Confidence: confidence, Importance: importance,
		Sensitivity: sensitivity, PermissionScope: scope, Status: "active", Revision: 1,
		ExpiresAt: in.ExpiresAt, CreatedAt: now, UpdatedAt: now,
	}
	rev := Revision{
		ID: idgen.NewUUID(), MemoryID: m.ID, Revision: 1, Content: m.Content, Category: m.Category,
		Confidence: m.Confidence, Importance: m.Importance, Sensitivity: m.Sensitivity,
		PermissionScope: m.PermissionScope, Status: m.Status, Reason: "created", Actor: "owner", CreatedAt: now,
	}
	if err := s.repo.Create(ctx, m, rev); err != nil {
		return nil, err
	}
	return m, nil
}

// EvaluateCandidates applies storage policy to runtime-proposed candidates.
// It intentionally rejects generic messages and only stores durable, explicit
// or high-confidence facts, never secrets, with bounded writes per turn.
func (s *Service) EvaluateCandidates(ctx context.Context, candidates []Candidate, prov CandidateProvenance) (*EvaluationResult, error) {
	result := &EvaluationResult{Stored: []*Memory{}, Skipped: []SkippedCandidate{}}
	storedCount := 0
	for _, c := range candidates {
		content := strings.TrimSpace(c.Content)
		reason := ""
		switch {
		case storedCount >= 3:
			reason = "turn_limit"
		case utf8.RuneCountInString(content) < 8 || utf8.RuneCountInString(content) > 500:
			reason = "length"
		case secretPattern.MatchString(content):
			reason = "secret_detected"
		case !allowedCategories[c.Category]:
			reason = "category"
		case !c.Explicit && (c.Confidence < 0.85 || !persistentCategory(c.Category)):
			reason = "not_durable_enough"
		}
		if reason == "" {
			existing, err := s.repo.FindDuplicate(ctx, content)
			if err != nil {
				return nil, err
			}
			if existing != nil {
				reason = "duplicate"
			}
		}
		if reason != "" {
			result.Skipped = append(result.Skipped, SkippedCandidate{Content: content, Reason: reason})
			continue
		}

		category := c.Category
		if category == "" {
			category = "fact"
		}
		sensitivity := c.Sensitivity
		if !allowedSensitivities[sensitivity] {
			sensitivity = "normal"
		}
		scope := c.PermissionScope
		if !allowedScopes[scope] {
			scope = "owner_only"
		}
		if sensitivity == "sensitive" {
			scope = "restricted"
		}
		// Implicitly extracted sensitive/restricted memories require owner
		// approval before they enter active retrieval. Explicit owner requests
		// are already an approval decision and remain restricted to owner scope.
		status := "active"
		revisionReason := "extracted from conversation"
		if !c.Explicit && (sensitivity == "sensitive" || scope == "restricted") {
			status = "pending"
			revisionReason = "awaiting owner approval for sensitive extraction"
		}
		confidence := clamp(c.Confidence, 0, 1)
		if confidence == 0 {
			confidence = 0.85
		}
		importance := c.Importance
		if importance <= 0 {
			importance = 5
		}
		if importance > 10 {
			importance = 10
		}
		now := s.now().UTC()
		provenance := map[string]any{
			"source":          "ai_extraction",
			"extractor":       "fala-ai-runtime",
			"extracted_at":    now.Format(time.RFC3339),
			"provider":        prov.Provider,
			"model":           prov.Model,
			"explicit":        c.Explicit,
			"extract_reason":  c.Reason,
			"conversation_id": prov.ConversationID,
			"message_id":      prov.MessageID,
		}
		var convID, msgID *string
		if prov.ConversationID != "" {
			v := prov.ConversationID
			convID = &v
		}
		if prov.MessageID != "" {
			v := prov.MessageID
			msgID = &v
		}
		m := &Memory{
			ID: idgen.NewUUID(), Content: content, Category: category, SourceType: "conversation",
			SourceConversationID: convID, SourceMessageID: msgID, Provenance: provenance,
			Confidence: confidence, Importance: importance, Sensitivity: sensitivity,
			PermissionScope: scope, Status: status, Revision: 1, CreatedAt: now, UpdatedAt: now,
		}
		rev := Revision{
			ID: idgen.NewUUID(), MemoryID: m.ID, Revision: 1, Content: m.Content, Category: m.Category,
			Confidence: m.Confidence, Importance: m.Importance, Sensitivity: m.Sensitivity,
			PermissionScope: m.PermissionScope, Status: m.Status, Reason: revisionReason,
			Actor: "ai_runtime", CreatedAt: now,
		}
		if err := s.repo.Create(ctx, m, rev); err != nil {
			if errors.Is(err, ErrDuplicate) {
				result.Skipped = append(result.Skipped, SkippedCandidate{Content: content, Reason: "duplicate"})
				continue
			}
			return nil, err
		}
		result.Stored = append(result.Stored, m)
		storedCount++
	}
	return result, nil
}

func persistentCategory(cat string) bool {
	switch cat {
	case "preference", "fact", "boundary", "relationship", "goal", "project":
		return true
	default:
		return false
	}
}

// Get returns a memory item.
func (s *Service) Get(ctx context.Context, id string) (*Memory, error) {
	return s.repo.Get(ctx, id)
}

// Revisions lists the revision history of a memory.
func (s *Service) Revisions(ctx context.Context, id string) ([]Revision, error) {
	if _, err := s.repo.Get(ctx, id); err != nil {
		return nil, err
	}
	return s.repo.ListRevisions(ctx, id)
}

// List lists memories with a filter.
func (s *Service) List(ctx context.Context, filter ListFilter) ([]Memory, error) {
	if filter.Status == "" {
		filter.Status = "active"
	}
	if !allowedStatuses[filter.Status] && filter.Status != "all" {
		return nil, ErrInvalid
	}
	if filter.Category != "" && !allowedCategories[filter.Category] {
		return nil, ErrInvalid
	}
	if filter.Limit <= 0 || filter.Limit > 200 {
		filter.Limit = 100
	}
	return s.repo.List(ctx, filter)
}

// Update mutates a memory and appends a new revision.
func (s *Service) Update(ctx context.Context, id string, in UpdateInput) (*Memory, error) {
	m, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if in.Content != nil {
		content, err := validateContent(*in.Content)
		if err != nil {
			return nil, err
		}
		if secretPattern.MatchString(content) {
			return nil, ErrInvalid
		}
		m.Content = content
	}
	if in.Category != nil {
		if !allowedCategories[*in.Category] {
			return nil, ErrInvalid
		}
		m.Category = *in.Category
	}
	if in.Confidence != nil {
		if *in.Confidence < 0 || *in.Confidence > 1 {
			return nil, ErrInvalid
		}
		m.Confidence = *in.Confidence
	}
	if in.Importance != nil {
		if *in.Importance < 1 || *in.Importance > 10 {
			return nil, ErrInvalid
		}
		m.Importance = *in.Importance
	}
	if in.Sensitivity != nil {
		if !allowedSensitivities[*in.Sensitivity] {
			return nil, ErrInvalid
		}
		m.Sensitivity = *in.Sensitivity
		if m.Sensitivity == "sensitive" {
			m.PermissionScope = "restricted"
		}
	}
	if in.PermissionScope != nil {
		if !allowedScopes[*in.PermissionScope] {
			return nil, ErrInvalid
		}
		m.PermissionScope = *in.PermissionScope
	}
	if in.Status != nil {
		if !allowedStatuses[*in.Status] {
			return nil, ErrInvalid
		}
		m.Status = *in.Status
	}
	// Apply this invariant after all patch fields so PermissionScope cannot
	// override the restriction when Sensitivity is sensitive.
	if m.Sensitivity == "sensitive" {
		m.PermissionScope = "restricted"
	}
	if in.Provenance != nil {
		if m.Provenance == nil {
			m.Provenance = map[string]any{}
		}
		for k, v := range in.Provenance {
			m.Provenance[k] = v
		}
	}
	m.Revision++
	now := s.now().UTC()
	m.UpdatedAt = now
	actor := in.Actor
	if actor == "" {
		actor = "owner"
	}
	rev := Revision{
		ID: idgen.NewUUID(), MemoryID: m.ID, Revision: m.Revision, Content: m.Content,
		Category: m.Category, Confidence: m.Confidence, Importance: m.Importance,
		Sensitivity: m.Sensitivity, PermissionScope: m.PermissionScope, Status: m.Status,
		Reason: strings.TrimSpace(in.Reason), Actor: actor, CreatedAt: now,
	}
	if err := s.repo.Update(ctx, m, rev); err != nil {
		return nil, err
	}
	return m, nil
}

// Approve activates a pending memory after owner review.
func (s *Service) Approve(ctx context.Context, id, actor string) (*Memory, error) {
	m, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if m.Status != "pending" {
		return nil, fmt.Errorf("%w: memory is not pending approval", ErrInvalid)
	}
	status := "active"
	return s.Update(ctx, id, UpdateInput{Status: &status, Reason: "owner approved memory", Actor: actor})
}

// Reject marks a pending memory deleted without exposing it to retrieval.
func (s *Service) Reject(ctx context.Context, id, actor, reason string) (*Memory, error) {
	m, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if m.Status != "pending" {
		return nil, fmt.Errorf("%w: memory is not pending approval", ErrInvalid)
	}
	status := "deleted"
	if strings.TrimSpace(reason) == "" {
		reason = "owner rejected memory"
	}
	return s.Update(ctx, id, UpdateInput{Status: &status, Reason: reason, Actor: actor})
}

// AddRelation links two memories with a typed relation.
func (s *Service) AddRelation(ctx context.Context, fromID, toID, relType string) (*Relation, error) {
	if fromID == toID || !allowedRelations[relType] {
		return nil, ErrInvalidType
	}
	if _, err := s.repo.Get(ctx, fromID); err != nil {
		return nil, err
	}
	if _, err := s.repo.Get(ctx, toID); err != nil {
		return nil, err
	}
	rel := &Relation{ID: idgen.NewUUID(), FromMemoryID: fromID, ToMemoryID: toID, RelationType: relType, CreatedAt: s.now().UTC()}
	if err := s.repo.AddRelation(ctx, rel); err != nil {
		return nil, err
	}
	return rel, nil
}

// Relations lists outgoing and incoming relations for a memory.
func (s *Service) Relations(ctx context.Context, id string) ([]Relation, error) {
	if _, err := s.repo.Get(ctx, id); err != nil {
		return nil, err
	}
	return s.repo.ListRelations(ctx, id)
}

// Search retrieves active visible memories ranked by lexical relevance, importance and recency.
func (s *Service) Search(ctx context.Context, opts SearchOptions) ([]Memory, error) {
	if opts.Now.IsZero() {
		opts.Now = s.now()
	}
	if opts.Limit <= 0 || opts.Limit > 50 {
		opts.Limit = 10
	}
	items, err := s.repo.ListActive(ctx, opts.IncludeRestricted, opts.Categories, 300)
	if err != nil {
		return nil, err
	}
	queryTokens := tokenize(opts.Query)
	scored := make([]Memory, 0, len(items))
	for _, m := range items {
		if m.ExpiresAt != nil && !opts.Now.Before(*m.ExpiresAt) {
			continue
		}
		// Defense in depth: legacy rows with an inconsistent scope must not
		// leak sensitive memories into ordinary model context.
		if !opts.IncludeRestricted && (m.PermissionScope == "restricted" || m.Sensitivity == "sensitive") {
			continue
		}
		score := 0.0
		if len(queryTokens) > 0 {
			contentTokens := tokenize(m.Content + " " + m.Category)
			matches := 0
			for token := range contentTokens {
				if queryTokens[token] {
					matches++
				}
			}
			if matches == 0 {
				continue
			}
			score += 0.7 * float64(matches) / float64(len(queryTokens))
		}
		score += 0.15 * float64(m.Importance) / 10.0
		ageDays := opts.Now.Sub(m.UpdatedAt).Hours() / 24.0
		if ageDays < 0 {
			ageDays = 0
		}
		score += 0.10 * math.Exp(-ageDays/60.0)
		score += 0.05 * m.Confidence
		m.Score = math.Round(score*1000) / 1000
		scored = append(scored, m)
	}
	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].Score == scored[j].Score {
			return scored[i].UpdatedAt.After(scored[j].UpdatedAt)
		}
		return scored[i].Score > scored[j].Score
	})
	if len(scored) > opts.Limit {
		scored = scored[:opts.Limit]
	}
	if len(scored) > 0 {
		ids := make([]string, len(scored))
		for i := range scored {
			ids[i] = scored[i].ID
		}
		if err := s.repo.TouchAccess(ctx, ids, opts.Now); err == nil {
			for i := range scored {
				scored[i].AccessCount++
				t := opts.Now
				scored[i].LastAccessedAt = &t
			}
		}
	}
	return scored, nil
}

// ArchiveExpired archives active memories past their expiry.
func (s *Service) ArchiveExpired(ctx context.Context) (int, error) {
	return s.repo.ArchiveExpired(ctx, s.now().UTC())
}

var nonAlnum = regexp.MustCompile(`[^\p{L}\p{N}]+`)

func tokenize(text string) map[string]bool {
	parts := nonAlnum.Split(strings.ToLower(text), -1)
	out := make(map[string]bool)
	for _, p := range parts {
		if utf8.RuneCountInString(p) >= 3 && !stopwords[p] {
			out[p] = true
		}
	}
	return out
}
