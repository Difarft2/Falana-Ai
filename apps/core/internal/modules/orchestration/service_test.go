package orchestration

import (
	"context"
	"errors"
	"testing"
)

type stubRuntime struct {
	responses []*RuntimeResponse
	errs      []error
	calls     int
}

func (s *stubRuntime) Chat(_ context.Context, _ RuntimeRequest) (*RuntimeResponse, error) {
	i := s.calls
	s.calls++
	if i < len(s.errs) && s.errs[i] != nil {
		return nil, s.errs[i]
	}
	if i < len(s.responses) {
		return s.responses[i], nil
	}
	return nil, &RuntimeError{Code: "unexpected", Message: "no stub response"}
}

func (s *stubRuntime) Health(context.Context) error { return nil }

func TestChatRetriesRetryableErrorsAndDemotesModel(t *testing.T) {
	repo := NewMemoryRepository()
	stub := &stubRuntime{
		errs: []error{
			&RuntimeError{StatusCode: 503, Code: "providers_unavailable", Message: "down", Retryable: true},
			nil,
		},
		responses: []*RuntimeResponse{
			nil,
			{Content: "Halo, aku Fala", Provider: "echo", Model: "echo-1", LatencyMS: 12},
		},
	}
	svc := NewService(repo, stub)
	out, err := svc.Chat(context.Background(), ChatInput{UserMessage: "halo", MaxAttempts: 2})
	if err != nil {
		t.Fatalf("chat: %v", err)
	}
	if out.Response.Content != "Halo, aku Fala" || out.Task.Status != "succeeded" || out.Task.Attempts != 2 {
		t.Fatalf("unexpected output: task=%+v resp=%+v", out.Task, out.Response)
	}
	detail, err := svc.GetTask(context.Background(), out.Task.ID)
	if err != nil || len(detail.Attempts) != 2 {
		t.Fatalf("expected 2 attempts recorded, got %d err=%v", len(detail.Attempts), err)
	}
	if detail.Attempts[0].Status != "failed" || detail.Attempts[1].Status != "succeeded" {
		t.Fatalf("unexpected attempts: %+v", detail.Attempts)
	}
}

func TestChatDoesNotRetryNonRetryableAndRecordsFailure(t *testing.T) {
	repo := NewMemoryRepository()
	stub := &stubRuntime{
		errs: []error{&RuntimeError{StatusCode: 401, Code: "runtime_auth_failed", Message: "rejected", Retryable: false}},
	}
	svc := NewService(repo, stub)
	out, err := svc.Chat(context.Background(), ChatInput{UserMessage: "halo", MaxAttempts: 3})
	if !errors.Is(err, ErrProvidersDown) {
		t.Fatalf("expected ErrProvidersDown, got %v", err)
	}
	if out.Task.Status != "failed" || out.Task.Attempts != 1 {
		t.Fatalf("expected single non-retryable attempt, got %+v", out.Task)
	}
}

func TestProviderValidationAndRouting(t *testing.T) {
	ctx := context.Background()
	svc := NewService(NewMemoryRepository(), &stubRuntime{})
	if _, err := svc.UpsertProvider(ctx, ProviderConfig{
		Name: "local-echo", Kind: "echo", Models: []string{"echo-1"}, Enabled: true, Priority: 10,
	}); err != nil {
		t.Fatalf("upsert echo: %v", err)
	}
	if _, err := svc.UpsertProvider(ctx, ProviderConfig{
		Name: "cloud", Kind: "openai_compatible", BaseURL: "https://api.example.com/v1",
		APIKeyEnv: "FALA_PROVIDER_CLOUD_KEY", Models: []string{"model-a", "model-b"}, Enabled: true, Priority: 20,
	}); err != nil {
		t.Fatalf("upsert cloud: %v", err)
	}
	if _, err := svc.UpsertProvider(ctx, ProviderConfig{
		Name: "bad", Kind: "openai_compatible", BaseURL: "ftp://x", APIKeyEnv: "not-valid", Models: []string{"m"},
	}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected validation error, got %v", err)
	}
	routing, err := svc.BuildRouting(ctx)
	if err != nil {
		t.Fatalf("routing: %v", err)
	}
	if len(routing) != 3 || routing[0].Provider != "local-echo" || routing[1].Model != "model-a" {
		t.Fatalf("unexpected routing order: %+v", routing)
	}
}

func TestProviderPolicySecurityValidationAndDisabledExclusion(t *testing.T) {
	ctx := context.Background()
	svc := NewService(NewMemoryRepository(), &stubRuntime{})

	for _, envName := range []string{
		"FALA_INTERNAL_SERVICE_TOKEN", "FALA_DATABASE_URL", "OPENAI_API_KEY",
		"FALA_PROVIDER_", "fala_provider_lower", "FALA_PROVIDER_KEY;DROP",
	} {
		_, err := svc.UpsertProvider(ctx, ProviderConfig{
			Name: "cloud", Kind: "openai_compatible", BaseURL: "https://api.example.com/v1",
			APIKeyEnv: envName, Models: []string{"model-a"}, Enabled: true,
		})
		if !errors.Is(err, ErrInvalid) {
			t.Fatalf("api_key_env %q should be rejected, got %v", envName, err)
		}
	}
	for _, baseURL := range []string{
		"", "ftp://api.example.com/v1", "https://user:pass@api.example.com/v1",
		"https://api.example.com/v1?key=secret", "https://api.example.com/v1#frag",
	} {
		_, err := svc.UpsertProvider(ctx, ProviderConfig{
			Name: "cloud", Kind: "openai_compatible", BaseURL: baseURL,
			APIKeyEnv: "FALA_PROVIDER_CLOUD_KEY", Models: []string{"model-a"}, Enabled: true,
		})
		if !errors.Is(err, ErrInvalid) {
			t.Fatalf("base_url %q should be rejected, got %v", baseURL, err)
		}
	}
	if _, err := svc.UpsertProvider(ctx, ProviderConfig{
		Name: "cloud", Kind: "openai_compatible", BaseURL: "https://api.example.com/v1",
		APIKeyEnv: "", Models: []string{"model-a"}, Enabled: true,
	}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("openai_compatible without api_key_env should be rejected, got %v", err)
	}
	if _, err := svc.UpsertProvider(ctx, ProviderConfig{
		Name: "cloud", Kind: "openai_compatible", BaseURL: "https://api.example.com/v1",
		APIKeyEnv: "FALA_PROVIDER_CLOUD_KEY", Models: []string{"model-a"}, Enabled: true, Priority: 1,
	}); err != nil {
		t.Fatalf("valid provider rejected: %v", err)
	}
	if _, err := svc.UpsertProvider(ctx, ProviderConfig{
		Name: "disabled-cloud", Kind: "openai_compatible", BaseURL: "https://api.example.com/v1",
		APIKeyEnv: "FALA_PROVIDER_CLOUD_KEY", Models: []string{"model-b"}, Enabled: false, Priority: 0,
	}); err != nil {
		t.Fatalf("disabled provider rejection unexpected: %v", err)
	}
	if _, err := svc.UpsertProvider(ctx, ProviderConfig{
		Name: "local-echo", Kind: "echo", Models: []string{"echo-1"}, Enabled: true, Priority: 10,
	}); err != nil {
		t.Fatalf("echo provider: %v", err)
	}
	routing, err := svc.BuildRouting(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(routing) != 2 || routing[0].Provider != "cloud" || routing[1].Provider != "local-echo" {
		t.Fatalf("disabled provider must be excluded from routing: %+v", routing)
	}
	providers, err := svc.RuntimeProviders(ctx)
	if err != nil || len(providers) != 3 {
		t.Fatalf("runtime providers policy should include enabled flag: %+v err=%v", providers, err)
	}
}
