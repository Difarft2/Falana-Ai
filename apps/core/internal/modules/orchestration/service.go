// Package orchestration owns AI task tracking, runtime contracts and provider policy.
package orchestration

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
)

var (
	ErrNotFound      = errors.New("task not found")
	ErrInvalid       = errors.New("invalid orchestration input")
	ErrProvidersDown = errors.New("all AI providers are unavailable")
)

var providerNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{1,47}$`)

// providerKeyEnvPattern restricts runtime API-key lookup to dedicated provider
// key variables. Provider policy must never be able to reference unrelated
// secrets such as the internal service token or database URL.
var providerKeyEnvPattern = regexp.MustCompile(`^FALA_PROVIDER_[A-Z0-9_]{1,48}$`)

// ProviderConfig is non-secret provider policy stored by the core.
type ProviderConfig struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Kind      string    `json:"kind"`
	BaseURL   string    `json:"base_url,omitempty"`
	APIKeyEnv string    `json:"api_key_env,omitempty"`
	Models    []string  `json:"models"`
	Enabled   bool      `json:"enabled"`
	Priority  int       `json:"priority"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// RoutingPreference asks the runtime to prefer a provider/model pair.
type RoutingPreference struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
}

// RuntimeProvider is the non-secret provider policy sent to the AI runtime.
// Secrets are never included; api_key_env names an environment variable that
// only the runtime process resolves.
type RuntimeProvider struct {
	Name      string   `json:"name"`
	Kind      string   `json:"kind"`
	BaseURL   string   `json:"base_url,omitempty"`
	APIKeyEnv string   `json:"api_key_env,omitempty"`
	Models    []string `json:"models"`
	Enabled   bool     `json:"enabled"`
	Priority  int      `json:"priority"`
}

// AITask is one orchestration task.
type AITask struct {
	ID             string         `json:"id"`
	ConversationID *string        `json:"conversation_id,omitempty"`
	Kind           string         `json:"kind"`
	Status         string         `json:"status"`
	Provider       string         `json:"provider"`
	Model          string         `json:"model"`
	Input          map[string]any `json:"input"`
	Output         map[string]any `json:"output"`
	Error          string         `json:"error,omitempty"`
	Attempts       int            `json:"attempts"`
	MaxAttempts    int            `json:"max_attempts"`
	TimeoutMS      int            `json:"timeout_ms"`
	CreatedAt      time.Time      `json:"created_at"`
	StartedAt      *time.Time     `json:"started_at,omitempty"`
	CompletedAt    *time.Time     `json:"completed_at,omitempty"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

// Attempt records one provider/runtime attempt for a task.
type Attempt struct {
	ID           string    `json:"id"`
	TaskID       string    `json:"task_id"`
	Attempt      int       `json:"attempt"`
	Provider     string    `json:"provider"`
	Model        string    `json:"model"`
	Status       string    `json:"status"`
	ErrorCode    string    `json:"error_code,omitempty"`
	ErrorMessage string    `json:"error_message,omitempty"`
	LatencyMS    int       `json:"latency_ms"`
	CreatedAt    time.Time `json:"created_at"`
}

// RuntimeMessage is a chat history item sent to the runtime.
type RuntimeMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// RuntimeMemory is a retrieved memory snippet sent to the runtime.
type RuntimeMemory struct {
	ID         string  `json:"id"`
	Content    string  `json:"content"`
	Category   string  `json:"category"`
	Confidence float64 `json:"confidence"`
}

// RuntimeRequest is the contract sent to POST /v1/chat on the AI runtime.
type RuntimeRequest struct {
	ConversationID     string              `json:"conversation_id,omitempty"`
	Messages           []RuntimeMessage    `json:"messages"`
	UserMessage        string              `json:"user_message"`
	Personality        map[string]any      `json:"personality"`
	Behavior           map[string]any      `json:"behavior"`
	Memories           []RuntimeMemory     `json:"memories"`
	RoutingPreferences []RoutingPreference `json:"routing_preferences,omitempty"`
	Providers          []RuntimeProvider   `json:"providers,omitempty"`
	Metadata           map[string]any      `json:"metadata,omitempty"`
}

// RuntimeMemoryCandidate is a memory proposal returned by the runtime.
type RuntimeMemoryCandidate struct {
	Content         string  `json:"content"`
	Category        string  `json:"category"`
	Confidence      float64 `json:"confidence"`
	Importance      int     `json:"importance"`
	Sensitivity     string  `json:"sensitivity"`
	PermissionScope string  `json:"permission_scope"`
	Explicit        bool    `json:"explicit"`
	Reason          string  `json:"reason"`
}

// RuntimeResponse is the contract returned by POST /v1/chat.
type RuntimeResponse struct {
	Content          string                   `json:"content"`
	Provider         string                   `json:"provider"`
	Model            string                   `json:"model"`
	LatencyMS        int                      `json:"latency_ms"`
	Usage            map[string]any           `json:"usage"`
	Fallbacks        []string                 `json:"fallbacks"`
	MemoryCandidates []RuntimeMemoryCandidate `json:"memory_candidates"`
	BehaviorHint     map[string]any           `json:"behavior_hint"`
	RequestID        string                   `json:"request_id,omitempty"`
}

// ChatInput is the orchestration request assembled by the application layer.
type ChatInput struct {
	ConversationID     *string
	Kind               string
	Messages           []RuntimeMessage
	UserMessage        string
	Personality        map[string]any
	Behavior           map[string]any
	Memories           []RuntimeMemory
	RoutingPreferences []RoutingPreference
	Providers          []RuntimeProvider
	Metadata           map[string]any
	MaxAttempts        int
}

// ChatOutput is the result of a successful orchestration task.
type ChatOutput struct {
	Task     *AITask
	Response *RuntimeResponse
}

// TaskDetail includes task attempts.
type TaskDetail struct {
	Task     *AITask   `json:"task"`
	Attempts []Attempt `json:"attempts"`
}

// Repository is the persistence boundary for orchestration state.
type Repository interface {
	CreateTask(ctx context.Context, task *AITask) error
	UpdateTask(ctx context.Context, task *AITask) error
	GetTask(ctx context.Context, id string) (*AITask, error)
	ListTasks(ctx context.Context, conversationID, status string, limit int) ([]AITask, error)
	AddAttempt(ctx context.Context, attempt Attempt) error
	ListAttempts(ctx context.Context, taskID string) ([]Attempt, error)
	ListProviders(ctx context.Context) ([]ProviderConfig, error)
	UpsertProvider(ctx context.Context, provider *ProviderConfig) (*ProviderConfig, error)
	DeleteProvider(ctx context.Context, id string) error
}

// Service coordinates AI task execution over the runtime client.
type Service struct {
	repo   Repository
	client RuntimeClient
	now    func() time.Time
}

// NewService constructs the orchestration service.
func NewService(repo Repository, client RuntimeClient) *Service {
	return &Service{repo: repo, client: client, now: time.Now}
}

// SetClock overrides the clock for tests.
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// Chat creates a tracked AI task, calls the runtime with bounded retry and records attempts.
func (s *Service) Chat(ctx context.Context, in ChatInput) (*ChatOutput, error) {
	if strings.TrimSpace(in.UserMessage) == "" {
		return nil, fmt.Errorf("%w: user message required", ErrInvalid)
	}
	kind := in.Kind
	if kind == "" {
		kind = "chat"
	}
	maxAttempts := in.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = 2
	}
	if maxAttempts > 4 {
		maxAttempts = 4
	}
	now := s.now().UTC()
	task := &AITask{
		ID: newTaskID(), ConversationID: in.ConversationID, Kind: kind, Status: "queued",
		Input: map[string]any{
			"user_message": in.UserMessage, "message_count": len(in.Messages),
			"memory_count": len(in.Memories), "routing_preferences": in.RoutingPreferences,
			"provider_count": len(in.Providers),
		},
		Output: map[string]any{}, MaxAttempts: maxAttempts, TimeoutMS: 30000,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := s.repo.CreateTask(ctx, task); err != nil {
		return nil, err
	}

	req := RuntimeRequest{
		Messages: in.Messages, UserMessage: in.UserMessage, Personality: in.Personality,
		Behavior: in.Behavior, Memories: in.Memories, RoutingPreferences: in.RoutingPreferences,
		Providers: in.Providers, Metadata: in.Metadata,
	}
	if in.ConversationID != nil {
		req.ConversationID = *in.ConversationID
	}
	if req.Messages == nil {
		req.Messages = []RuntimeMessage{}
	}
	if req.Memories == nil {
		req.Memories = []RuntimeMemory{}
	}
	if req.Personality == nil {
		req.Personality = map[string]any{}
	}
	if req.Behavior == nil {
		req.Behavior = map[string]any{}
	}

	started := s.now().UTC()
	task.Status = "running"
	task.StartedAt = &started
	task.UpdatedAt = started
	if err := s.repo.UpdateTask(ctx, task); err != nil {
		return nil, err
	}

	var lastErr error
	for attemptNo := 1; attemptNo <= maxAttempts; attemptNo++ {
		task.Attempts = attemptNo
		attemptStarted := s.now().UTC()
		attemptCtx, cancel := context.WithTimeout(ctx, time.Duration(task.TimeoutMS)*time.Millisecond)
		resp, err := s.client.Chat(attemptCtx, req)
		cancel()
		latency := int(s.now().Sub(attemptStarted).Milliseconds())
		attempt := Attempt{
			ID: newAttemptID(), TaskID: task.ID, Attempt: attemptNo, Status: "succeeded",
			LatencyMS: latency, CreatedAt: s.now().UTC(),
		}
		if err != nil {
			lastErr = err
			attempt.Status = "failed"
			attempt.ErrorCode, attempt.ErrorMessage = classifyRuntimeError(err)
			_ = s.repo.AddAttempt(ctx, attempt)
			if attemptNo >= maxAttempts || !isRetryable(err) {
				break
			}
			continue
		}
		attempt.Provider = resp.Provider
		attempt.Model = resp.Model
		_ = s.repo.AddAttempt(ctx, attempt)

		completed := s.now().UTC()
		task.Status = "succeeded"
		task.Provider = resp.Provider
		task.Model = resp.Model
		task.Output = map[string]any{
			"content": resp.Content, "provider": resp.Provider, "model": resp.Model,
			"latency_ms": resp.LatencyMS, "usage": resp.Usage, "fallbacks": resp.Fallbacks,
			"behavior_hint": resp.BehaviorHint,
		}
		if resp.MemoryCandidates != nil {
			task.Output["memory_candidate_count"] = len(resp.MemoryCandidates)
		}
		task.CompletedAt = &completed
		task.UpdatedAt = completed
		if err := s.repo.UpdateTask(ctx, task); err != nil {
			return nil, err
		}
		return &ChatOutput{Task: task, Response: resp}, nil
	}

	completed := s.now().UTC()
	task.Status = "failed"
	task.Error = "AI runtime request failed"
	if lastErr != nil {
		task.Error = safeRuntimeError(lastErr)
	}
	task.CompletedAt = &completed
	task.UpdatedAt = completed
	_ = s.repo.UpdateTask(ctx, task)
	return &ChatOutput{Task: task}, fmt.Errorf("%w: %s", ErrProvidersDown, task.Error)
}

// GetTask returns a task with attempts.
func (s *Service) GetTask(ctx context.Context, id string) (*TaskDetail, error) {
	t, err := s.repo.GetTask(ctx, id)
	if err != nil {
		return nil, err
	}
	attempts, err := s.repo.ListAttempts(ctx, id)
	if err != nil {
		return nil, err
	}
	return &TaskDetail{Task: t, Attempts: attempts}, nil
}

// ListTasks lists recent AI tasks.
func (s *Service) ListTasks(ctx context.Context, conversationID, status string, limit int) ([]AITask, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	return s.repo.ListTasks(ctx, conversationID, status, limit)
}

// ValidateProvider validates non-secret provider policy.
func ValidateProvider(p ProviderConfig) error {
	if !providerNamePattern.MatchString(p.Name) {
		return fmt.Errorf("%w: provider name must be lowercase letters, digits, _ or -", ErrInvalid)
	}
	switch p.Kind {
	case "echo", "openai_compatible":
	default:
		return fmt.Errorf("%w: provider kind must be echo or openai_compatible", ErrInvalid)
	}
	if len(p.Models) == 0 {
		return fmt.Errorf("%w: at least one model is required", ErrInvalid)
	}
	for _, model := range p.Models {
		if strings.TrimSpace(model) == "" || len(model) > 120 {
			return fmt.Errorf("%w: invalid model name", ErrInvalid)
		}
	}
	if p.APIKeyEnv != "" && !providerKeyEnvPattern.MatchString(p.APIKeyEnv) {
		return fmt.Errorf("%w: api_key_env must start with FALA_PROVIDER_ and contain only uppercase letters, digits, or underscores", ErrInvalid)
	}
	if p.Kind == "openai_compatible" {
		if err := validateBaseURL(p.BaseURL); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalid, err)
		}
		if p.APIKeyEnv == "" {
			return fmt.Errorf("%w: openai_compatible provider requires api_key_env", ErrInvalid)
		}
	}
	if p.Priority < 0 || p.Priority > 1000 {
		return fmt.Errorf("%w: priority must be between 0 and 1000", ErrInvalid)
	}
	return nil
}

func validateBaseURL(raw string) error {
	if raw == "" || len(raw) > 500 {
		return errors.New("base_url must be a non-empty http(s) URL up to 500 characters")
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return errors.New("base_url must be a valid http(s) URL")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return errors.New("base_url must be an http(s) URL")
	}
	if parsed.User != nil {
		return errors.New("base_url must not contain embedded credentials")
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return errors.New("base_url must not contain a query string or fragment")
	}
	return nil
}

// UpsertProvider validates and stores provider policy.
func (s *Service) UpsertProvider(ctx context.Context, p ProviderConfig) (*ProviderConfig, error) {
	p.Name = strings.TrimSpace(p.Name)
	p.Kind = strings.TrimSpace(p.Kind)
	p.BaseURL = strings.TrimRight(strings.TrimSpace(p.BaseURL), "/")
	p.APIKeyEnv = strings.TrimSpace(p.APIKeyEnv)
	if len(p.Models) == 0 {
		p.Models = []string{"default"}
	}
	if err := ValidateProvider(p); err != nil {
		return nil, err
	}
	now := s.now().UTC()
	p.UpdatedAt = now
	if p.ID == "" {
		p.CreatedAt = now
	} else if p.CreatedAt.IsZero() {
		p.CreatedAt = now
	}
	return s.repo.UpsertProvider(ctx, &p)
}

// ListProviders returns provider policies sorted by priority.
func (s *Service) ListProviders(ctx context.Context) ([]ProviderConfig, error) {
	items, err := s.repo.ListProviders(ctx)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Priority == items[j].Priority {
			return items[i].Name < items[j].Name
		}
		return items[i].Priority < items[j].Priority
	})
	return items, nil
}

// DeleteProvider removes a provider policy.
func (s *Service) DeleteProvider(ctx context.Context, id string) error {
	return s.repo.DeleteProvider(ctx, id)
}

// BuildRouting returns explicit provider/model routing preferences from enabled policies.
func (s *Service) BuildRouting(ctx context.Context) ([]RoutingPreference, error) {
	providers, err := s.ListProviders(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]RoutingPreference, 0)
	for _, p := range providers {
		if !p.Enabled {
			continue
		}
		for _, model := range p.Models {
			out = append(out, RoutingPreference{Provider: p.Name, Model: model})
		}
	}
	return out, nil
}

// RuntimeProviders returns the non-secret provider policy sent to the runtime.
func (s *Service) RuntimeProviders(ctx context.Context) ([]RuntimeProvider, error) {
	providers, err := s.ListProviders(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]RuntimeProvider, 0, len(providers))
	for _, p := range providers {
		out = append(out, RuntimeProvider{
			Name: p.Name, Kind: p.Kind, BaseURL: p.BaseURL, APIKeyEnv: p.APIKeyEnv,
			Models: append([]string(nil), p.Models...), Enabled: p.Enabled, Priority: p.Priority,
		})
	}
	return out, nil
}

// Health checks runtime reachability.
func (s *Service) Health(ctx context.Context) error {
	if s.client == nil {
		return fmt.Errorf("runtime client not configured")
	}
	return s.client.Health(ctx)
}
