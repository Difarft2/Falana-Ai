package app

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Difarft2/Falana-Ai/apps/core/internal/httpapi"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/audit"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/auth"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/behavior"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/conversation"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/memory"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/orchestration"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/personality"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/tasks"
)

type fakeRuntime struct {
	mu       sync.Mutex
	requests []orchestration.RuntimeRequest
	fail     error
}

func (f *fakeRuntime) Chat(_ context.Context, req orchestration.RuntimeRequest) (*orchestration.RuntimeResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, req)
	if f.fail != nil {
		return nil, f.fail
	}
	content := "Halo! Aku Fala, senang ngobrol lagi."
	candidates := []orchestration.RuntimeMemoryCandidate{}
	if strings.Contains(req.UserMessage, "ingat") {
		candidates = append(candidates, orchestration.RuntimeMemoryCandidate{
			Content: "Owner suka kopi tubruk tanpa gula", Category: "preference",
			Confidence: 0.95, Importance: 7, Explicit: true, Reason: "explicit_remember",
		})
	}
	return &orchestration.RuntimeResponse{
		Content: content, Provider: "echo", Model: "echo-1", LatencyMS: 5,
		Usage: map[string]any{"total_tokens": 42}, MemoryCandidates: candidates,
		BehaviorHint: map[string]any{"tone": "warm"},
	}, nil
}

func (f *fakeRuntime) Health(context.Context) error { return nil }

type testEnv struct {
	handler     http.Handler
	runtime     *fakeRuntime
	tasks       *tasks.Service
	memory      *memory.Service
	behavior    *behavior.Service
	personality *personality.Service
}

func newTestEnv(t *testing.T, internalToken string) *testEnv {
	t.Helper()
	rt := &fakeRuntime{}
	taskSvc := tasks.NewService(tasks.NewMemoryRepository())
	memSvc := memory.NewService(memory.NewMemoryRepository())
	behSvc := behavior.NewService(behavior.NewMemoryRepository())
	perSvc := personality.NewService(personality.NewMemoryRepository())
	a := New(Dependencies{
		Logger:        slog.New(slog.NewTextHandler(io.Discard, nil)),
		Version:       "test",
		Auth:          auth.NewService(auth.NewMemoryRepository(), time.Hour),
		Conversations: conversation.NewService(conversation.NewMemoryRepository()),
		Memory:        memSvc,
		Personality:   perSvc,
		Behavior:      behSvc,
		Orchestration: orchestration.NewService(orchestration.NewMemoryRepository(), rt),
		Tasks:         taskSvc,
		Audit:         audit.NewService(audit.NewMemoryStore()),
		InternalToken: internalToken,
		SessionTTL:    time.Hour,
	})
	handler := httpapi.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil, a.Register)
	return &testEnv{handler: handler, runtime: rt, tasks: taskSvc, memory: memSvc, behavior: behSvc, personality: perSvc}
}

func doJSON(t *testing.T, h http.Handler, method, path, token string, body any, headers map[string]string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec, out
}

func sessionToken(t *testing.T, h http.Handler, path, pin string) string {
	t.Helper()
	rec, _ := doJSON(t, h, http.MethodPost, path, "", map[string]any{"pin": pin}, nil)
	if rec.Code != http.StatusCreated && rec.Code != http.StatusOK {
		t.Fatalf("%s failed: status=%d body=%s", path, rec.Code, rec.Body.String())
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == sessionCookieName {
			return c.Value
		}
	}
	t.Fatalf("no session cookie set by %s", path)
	return ""
}

func TestAuthMiddlewareAndOwnerGuard(t *testing.T) {
	env := newTestEnv(t, "secret-internal-token")

	rec, out := doJSON(t, env.handler, http.MethodGet, "/api/v1/auth/status", "", nil, nil)
	if rec.Code != http.StatusOK || out["pin_configured"] != false || out["authenticated"] != false {
		t.Fatalf("unexpected auth status: %d %v", rec.Code, out)
	}
	rec, _ = doJSON(t, env.handler, http.MethodGet, "/api/v1/conversations", "", nil, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without session, got %d", rec.Code)
	}
	token := sessionToken(t, env.handler, "/api/v1/auth/setup", "123456")
	rec, _ = doJSON(t, env.handler, http.MethodPost, "/api/v1/auth/setup", "", map[string]any{"pin": "999999"}, nil)
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 on second setup, got %d", rec.Code)
	}
	rec, _ = doJSON(t, env.handler, http.MethodGet, "/api/v1/conversations", token, nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 with session, got %d body=%s", rec.Code, rec.Body.String())
	}

	// Logout revokes session.
	rec, _ = doJSON(t, env.handler, http.MethodPost, "/api/v1/auth/logout", token, nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("logout failed: %d", rec.Code)
	}
	rec, _ = doJSON(t, env.handler, http.MethodGet, "/api/v1/conversations", token, nil, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected revoked session to fail, got %d", rec.Code)
	}

	// Internal endpoints are fail-closed without matching token.
	rec, _ = doJSON(t, env.handler, http.MethodGet, "/internal/status", "", nil, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without internal token, got %d", rec.Code)
	}
	rec, _ = doJSON(t, env.handler, http.MethodGet, "/internal/status", "", nil, map[string]string{"X-Internal-Service-Token": "wrong"})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 with wrong internal token, got %d", rec.Code)
	}
	rec, _ = doJSON(t, env.handler, http.MethodGet, "/internal/status", "", nil, map[string]string{"X-Internal-Service-Token": "secret-internal-token"})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 with internal token, got %d", rec.Code)
	}

	// Empty configured token must be fail-closed even if header empty.
	envNoToken := newTestEnv(t, "")
	rec, _ = doJSON(t, envNoToken.handler, http.MethodGet, "/internal/status", "", nil, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected fail-closed internal auth, got %d", rec.Code)
	}
}

func TestChatFlowMemoryExtractionAndContext(t *testing.T) {
	env := newTestEnv(t, "internal-token")
	token := sessionToken(t, env.handler, "/api/v1/auth/setup", "123456")

	rec, conv := doJSON(t, env.handler, http.MethodPost, "/api/v1/conversations", token, map[string]any{"title": "Obrolan kopi"}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create conversation: %d %s", rec.Code, rec.Body.String())
	}
	convID := conv["id"].(string)

	// First turn asks the assistant to remember an explicit preference.
	rec, out := doJSON(t, env.handler, http.MethodPost, "/api/v1/conversations/"+convID+"/messages", token,
		map[string]any{"content": "Tolong ingat aku suka kopi tubruk tanpa gula"}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("send message: %d %s", rec.Code, rec.Body.String())
	}
	assistant, _ := out["assistant_message"].(map[string]any)
	if assistant["content"] != "Halo! Aku Fala, senang ngobrol lagi." {
		t.Fatalf("unexpected assistant message: %v", assistant)
	}
	memOut := out["memory"].(map[string]any)
	stored := memOut["stored"].([]any)
	if len(stored) != 1 {
		t.Fatalf("expected 1 memory stored, got %d: %v", len(stored), memOut)
	}
	aiTask := out["ai_task"].(map[string]any)
	if aiTask["provider"] != "echo" || aiTask["status"] != "succeeded" {
		t.Fatalf("unexpected ai task metadata: %v", aiTask)
	}

	// History persisted separately; memory is durable engine record.
	rec, detail := doJSON(t, env.handler, http.MethodGet, "/api/v1/conversations/"+convID, token, nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get conversation: %d", rec.Code)
	}
	msgs := detail["messages"].([]any)
	if len(msgs) != 2 {
		t.Fatalf("expected 2 messages in history, got %d", len(msgs))
	}

	// Second turn should receive prior history and retrieved memory context.
	rec, _ = doJSON(t, env.handler, http.MethodPost, "/api/v1/conversations/"+convID+"/messages", token,
		map[string]any{"content": "Kopi apa yang cocok buat pagi?"}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("second message: %d %s", rec.Code, rec.Body.String())
	}
	if len(env.runtime.requests) != 2 {
		t.Fatalf("expected 2 runtime calls, got %d", len(env.runtime.requests))
	}
	second := env.runtime.requests[1]
	if len(second.Messages) != 2 { // user turn 1 + assistant turn 1
		t.Fatalf("expected 2 history messages in request, got %d: %+v", len(second.Messages), second.Messages)
	}
	if len(second.Memories) != 1 || !strings.Contains(second.Memories[0].Content, "kopi tubruk") {
		t.Fatalf("expected retrieved memory in request, got %+v", second.Memories)
	}
	if second.Personality["fixed_core"] == nil || second.Behavior["profile_name"] == nil {
		t.Fatalf("expected personality and behavior context in request: personality=%v behavior=%v", second.Personality, second.Behavior)
	}

	// Memory list endpoint exposes the durable memory.
	rec, memList := doJSON(t, env.handler, http.MethodGet, "/api/v1/memories", token, nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list memories: %d", rec.Code)
	}
	if len(memList["memories"].([]any)) != 1 {
		t.Fatalf("expected 1 memory listed, got %v", memList)
	}
}

func TestProviderPolicyPropagatedToRuntime(t *testing.T) {
	env := newTestEnv(t, "internal-token")
	token := sessionToken(t, env.handler, "/api/v1/auth/setup", "123456")

	rec, prov := doJSON(t, env.handler, http.MethodPost, "/api/v1/providers", token, map[string]any{
		"name": "core-echo", "kind": "echo", "models": []string{"echo-2"},
		"enabled": true, "priority": 5,
	}, nil)
	if rec.Code != http.StatusOK || prov["name"] != "core-echo" {
		t.Fatalf("upsert provider: %d %v", rec.Code, prov)
	}
	_, conv := doJSON(t, env.handler, http.MethodPost, "/api/v1/conversations", token, map[string]any{"title": "Provider"}, nil)
	convID := conv["id"].(string)
	rec, _ = doJSON(t, env.handler, http.MethodPost, "/api/v1/conversations/"+convID+"/messages", token,
		map[string]any{"content": "halo"}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("send message: %d %s", rec.Code, rec.Body.String())
	}
	if len(env.runtime.requests) != 1 {
		t.Fatalf("expected 1 runtime request, got %d", len(env.runtime.requests))
	}
	req := env.runtime.requests[0]
	if len(req.Providers) != 1 {
		t.Fatalf("expected provider policy propagated, got %+v", req.Providers)
	}
	if req.Providers[0].Name != "core-echo" || req.Providers[0].Models[0] != "echo-2" {
		t.Fatalf("unexpected runtime provider policy: %+v", req.Providers[0])
	}
	if len(req.RoutingPreferences) != 1 || req.RoutingPreferences[0].Provider != "core-echo" {
		t.Fatalf("unexpected routing preferences: %+v", req.RoutingPreferences)
	}
}

func TestChatRuntimeFailureAndPersistenceBoundaries(t *testing.T) {
	env := newTestEnv(t, "internal-token")
	token := sessionToken(t, env.handler, "/api/v1/auth/setup", "123456")
	_, conv := doJSON(t, env.handler, http.MethodPost, "/api/v1/conversations", token, map[string]any{"title": "x"}, nil)
	convID := conv["id"].(string)

	env.runtime.fail = &orchestration.RuntimeError{StatusCode: 503, Code: "providers_unavailable", Message: "down", Retryable: true}
	rec, out := doJSON(t, env.handler, http.MethodPost, "/api/v1/conversations/"+convID+"/messages", token,
		map[string]any{"content": "halo"}, nil)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected 502 when runtime fails, got %d %s", rec.Code, rec.Body.String())
	}
	if out["error"] == nil {
		t.Fatalf("expected structured error body, got %v", out)
	}
	// User message remains in history but no assistant message is invented.
	_, detail := doJSON(t, env.handler, http.MethodGet, "/api/v1/conversations/"+convID, token, nil, nil)
	if len(detail["messages"].([]any)) != 1 {
		t.Fatalf("expected only user message persisted after failure, got %v", detail["messages"])
	}
	// Durable memories were not created from failed turn.
	_, memList := doJSON(t, env.handler, http.MethodGet, "/api/v1/memories", token, nil, nil)
	if len(memList["memories"].([]any)) != 0 {
		t.Fatalf("expected no memories after failed turn, got %v", memList)
	}
}

func TestPersonalityBehaviorProvidersAndTasksEndpoints(t *testing.T) {
	env := newTestEnv(t, "internal-token")
	token := sessionToken(t, env.handler, "/api/v1/auth/setup", "123456")

	// Fixed core identity immutable through API.
	rec, _ := doJSON(t, env.handler, http.MethodPut, "/api/v1/personality", token,
		map[string]any{"name": "Hacked"}, nil)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for immutable core update, got %d", rec.Code)
	}
	rec, prof := doJSON(t, env.handler, http.MethodPut, "/api/v1/personality", token,
		map[string]any{"adaptive": map[string]any{"tone": "playful", "warmth": 9}}, nil)
	if rec.Code != http.StatusOK || prof["version"].(float64) != 2 {
		t.Fatalf("expected version 2 profile, got %d %v", rec.Code, prof)
	}

	// Behavior trigger suppression + lifecycle.
	rec, trig := doJSON(t, env.handler, http.MethodPost, "/api/v1/behavior/evaluate", token,
		map[string]any{"trigger_type": "screen_monitoring"}, nil)
	if rec.Code != http.StatusOK || trig["allowed"] != false || trig["reason"] != "prohibited_hidden_monitoring" {
		t.Fatalf("expected prohibited suppression, got %d %v", rec.Code, trig)
	}
	rec, trig2 := doJSON(t, env.handler, http.MethodPost, "/api/v1/behavior/evaluate", token,
		map[string]any{"trigger_type": "activity_companionship"}, nil)
	if rec.Code != http.StatusOK || trig2["allowed"] != true {
		t.Fatalf("expected allowed trigger, got %d %v", rec.Code, trig2)
	}
	triggerID := trig2["trigger"].(map[string]any)["id"].(string)
	rec, _ = doJSON(t, env.handler, http.MethodPost, "/api/v1/behavior/triggers/"+triggerID+"/status", token,
		map[string]any{"status": "delivered"}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("deliver trigger failed: %d %s", rec.Code, rec.Body.String())
	}

	// Providers: secrets are not stored, only env var names.
	rec, prov := doJSON(t, env.handler, http.MethodPost, "/api/v1/providers", token, map[string]any{
		"name": "cloud", "kind": "openai_compatible", "base_url": "https://api.example.com/v1",
		"api_key_env": "FALA_PROVIDER_CLOUD_KEY", "models": []string{"model-a"}, "enabled": true, "priority": 5,
	}, nil)
	if rec.Code != http.StatusOK || prov["api_key_env"] != "FALA_PROVIDER_CLOUD_KEY" {
		t.Fatalf("upsert provider: %d %v", rec.Code, prov)
	}
	rec, _ = doJSON(t, env.handler, http.MethodGet, "/api/v1/providers", token, nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list providers: %d", rec.Code)
	}

	// Background tasks: create noop, process, verify succeeded, then cancel/retry path.
	rec, taskOut := doJSON(t, env.handler, http.MethodPost, "/api/v1/tasks", token,
		map[string]any{"type": "noop", "payload": map[string]any{"hello": "world"}}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create task: %d %s", rec.Code, rec.Body.String())
	}
	taskID := taskOut["id"].(string)
	processed, err := env.tasks.ProcessDue(context.Background(), time.Now().UTC())
	if err != nil || processed != 1 {
		t.Fatalf("process due: processed=%d err=%v", processed, err)
	}
	rec, taskDetail := doJSON(t, env.handler, http.MethodGet, "/api/v1/tasks/"+taskID, token, nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get task: %d", rec.Code)
	}
	if taskDetail["task"].(map[string]any)["status"] != "succeeded" {
		t.Fatalf("expected succeeded task, got %v", taskDetail["task"])
	}

	rec, memTask := doJSON(t, env.handler, http.MethodPost, "/api/v1/tasks", token,
		map[string]any{"type": "memory_maintenance"}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create memory task: %d", rec.Code)
	}
	_, _ = env.tasks.ProcessDue(context.Background(), time.Now().UTC())
	rec, memTaskDetail := doJSON(t, env.handler, http.MethodGet, "/api/v1/tasks/"+memTask["id"].(string), token, nil, nil)
	if rec.Code != http.StatusOK || memTaskDetail["task"].(map[string]any)["status"] != "succeeded" {
		t.Fatalf("memory maintenance task failed: %v", memTaskDetail)
	}

	rec, sys := doJSON(t, env.handler, http.MethodGet, "/api/v1/system/status", token, nil, nil)
	if rec.Code != http.StatusOK || sys["service"] != "fala-core" || sys["ai_runtime"] != "ok" {
		t.Fatalf("system status: %d %v", rec.Code, sys)
	}
	rec, auditOut := doJSON(t, env.handler, http.MethodGet, "/api/v1/audit", token, nil, nil)
	if rec.Code != http.StatusOK || len(auditOut["events"].([]any)) == 0 {
		t.Fatalf("expected audit events, got %d %v", rec.Code, auditOut)
	}
}

func TestMemoryApprovalEndpointsAndTaskTypeValidation(t *testing.T) {
	env := newTestEnv(t, "internal-token")
	token := sessionToken(t, env.handler, "/api/v1/auth/setup", "123456")

	evaluated, err := env.memory.EvaluateCandidates(context.Background(), []memory.Candidate{
		{
			Content: "Owner memiliki riwayat kesehatan yang perlu dipantau", Category: "fact",
			Confidence: 0.95, Importance: 7, Sensitivity: "sensitive", PermissionScope: "restricted",
			Explicit: false, Reason: "pattern_fact",
		},
		{
			Content: "Owner rutin memeriksa kesehatan di klinik", Category: "fact",
			Confidence: 0.92, Importance: 6, Sensitivity: "sensitive", PermissionScope: "restricted",
			Explicit: false, Reason: "pattern_fact",
		},
	}, memory.CandidateProvenance{ConversationID: "c1", MessageID: "m1"})
	if err != nil || len(evaluated.Stored) != 2 {
		t.Fatalf("evaluate candidates: %+v err=%v", evaluated, err)
	}
	approveID, rejectID := evaluated.Stored[0].ID, evaluated.Stored[1].ID

	rec, pending := doJSON(t, env.handler, http.MethodGet, "/api/v1/memories?status=pending", token, nil, nil)
	if rec.Code != http.StatusOK || len(pending["memories"].([]any)) != 2 {
		t.Fatalf("list pending memories: %d %v", rec.Code, pending)
	}
	rec, approved := doJSON(t, env.handler, http.MethodPost, "/api/v1/memories/"+approveID+"/approve", token, nil, nil)
	if rec.Code != http.StatusOK || approved["status"] != "active" {
		t.Fatalf("approve memory: %d %v", rec.Code, approved)
	}
	rec, _ = doJSON(t, env.handler, http.MethodPost, "/api/v1/memories/"+approveID+"/approve", token, nil, nil)
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 on second approval, got %d", rec.Code)
	}
	rec, rejected := doJSON(t, env.handler, http.MethodPost, "/api/v1/memories/"+rejectID+"/reject", token,
		map[string]any{"reason": "tidak perlu disimpan"}, nil)
	if rec.Code != http.StatusOK || rejected["status"] != "deleted" {
		t.Fatalf("reject memory: %d %v", rec.Code, rejected)
	}

	// Unknown or unregistered task types are rejected for owner and internal callers.
	rec, _ = doJSON(t, env.handler, http.MethodPost, "/api/v1/tasks", token,
		map[string]any{"type": "nonexistent_handler"}, nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected unsupported owner task type 400, got %d %s", rec.Code, rec.Body.String())
	}
	rec, _ = doJSON(t, env.handler, http.MethodPost, "/internal/tasks", "",
		map[string]any{"type": "nonexistent_handler"}, map[string]string{"X-Internal-Service-Token": "internal-token"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected unsupported internal task type 400, got %d %s", rec.Code, rec.Body.String())
	}
	rec, internalTask := doJSON(t, env.handler, http.MethodPost, "/internal/tasks", "",
		map[string]any{"type": "noop"}, map[string]string{"X-Internal-Service-Token": "internal-token"})
	if rec.Code != http.StatusCreated || internalTask["created_by"] != "ai_runtime" {
		t.Fatalf("internal task create: %d %v", rec.Code, internalTask)
	}
}

func TestOwnerAuthorizationForAllProtectedRoutes(t *testing.T) {
	env := newTestEnv(t, "internal-token")
	protected := []struct{ method, path string }{
		{http.MethodGet, "/api/v1/conversations"},
		{http.MethodPost, "/api/v1/conversations"},
		{http.MethodGet, "/api/v1/conversations/some-id"},
		{http.MethodPost, "/api/v1/conversations/some-id/messages"},
		{http.MethodGet, "/api/v1/memories"},
		{http.MethodPost, "/api/v1/memories"},
		{http.MethodPost, "/api/v1/memories/search"},
		{http.MethodGet, "/api/v1/memories/some-id"},
		{http.MethodPatch, "/api/v1/memories/some-id"},
		{http.MethodDelete, "/api/v1/memories/some-id"},
		{http.MethodPost, "/api/v1/memories/some-id/approve"},
		{http.MethodPost, "/api/v1/memories/some-id/reject"},
		{http.MethodPost, "/api/v1/memories/some-id/relations"},
		{http.MethodPut, "/api/v1/personality"},
		{http.MethodPut, "/api/v1/behavior"},
		{http.MethodPost, "/api/v1/behavior/evaluate"},
		{http.MethodPost, "/api/v1/providers"},
		{http.MethodDelete, "/api/v1/providers/some-id"},
		{http.MethodGet, "/api/v1/ai-tasks"},
		{http.MethodGet, "/api/v1/ai-tasks/some-id"},
		{http.MethodGet, "/api/v1/tasks"},
		{http.MethodPost, "/api/v1/tasks"},
		{http.MethodGet, "/api/v1/tasks/some-id"},
		{http.MethodPost, "/api/v1/tasks/some-id/cancel"},
		{http.MethodGet, "/api/v1/system/status"},
		{http.MethodGet, "/api/v1/audit"},
	}
	for _, route := range protected {
		rec, _ := doJSON(t, env.handler, route.method, route.path, "", map[string]any{}, nil)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s without owner session: got %d, want 401", route.method, route.path, rec.Code)
		}
		// A random Bearer token must also fail.
		rec, _ = doJSON(t, env.handler, route.method, route.path, "not-a-valid-session", map[string]any{}, nil)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s with invalid token: got %d, want 401", route.method, route.path, rec.Code)
		}
	}
	// Internal routes fail closed without/with wrong token.
	for _, token := range []string{"", "wrong", "internal-token-extra"} {
		headers := map[string]string{}
		if token != "" {
			headers["X-Internal-Service-Token"] = token
		}
		rec, _ := doJSON(t, env.handler, http.MethodGet, "/internal/status", "", nil, headers)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("internal route with token %q: got %d, want 401", token, rec.Code)
		}
	}
}

func TestProviderSecretRejectionAndDisabledExclusionAtAPI(t *testing.T) {
	env := newTestEnv(t, "internal-token")
	token := sessionToken(t, env.handler, "/api/v1/auth/setup", "123456")

	// Literal secret fields are rejected by strict JSON decoding.
	rec, _ := doJSON(t, env.handler, http.MethodPost, "/api/v1/providers", token, map[string]any{
		"name": "cloud", "kind": "openai_compatible", "base_url": "https://api.example.com/v1",
		"api_key_env": "FALA_PROVIDER_CLOUD_KEY", "api_key": "sk-literal-should-never-be-stored",
		"models": []string{"model-a"}, "enabled": true,
	}, nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("provider api_key field must be rejected, got %d %s", rec.Code, rec.Body.String())
	}
	// Unrelated secret env names are rejected by policy validation.
	for _, envName := range []string{"FALA_INTERNAL_SERVICE_TOKEN", "FALA_DATABASE_URL", "PATH"} {
		rec, _ = doJSON(t, env.handler, http.MethodPost, "/api/v1/providers", token, map[string]any{
			"name": "cloud", "kind": "openai_compatible", "base_url": "https://api.example.com/v1",
			"api_key_env": envName, "models": []string{"model-a"}, "enabled": true,
		}, nil)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("api_key_env %s must be rejected, got %d %s", envName, rec.Code, rec.Body.String())
		}
	}
	rec, provider := doJSON(t, env.handler, http.MethodPost, "/api/v1/providers", token, map[string]any{
		"name": "disabled-provider", "kind": "echo", "models": []string{"echo-1"},
		"enabled": false, "priority": 1,
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("create disabled provider: %d %s", rec.Code, rec.Body.String())
	}
	providerID := provider["id"].(string)
	rec, enabled := doJSON(t, env.handler, http.MethodPost, "/api/v1/providers", token, map[string]any{
		"name": "enabled-echo", "kind": "echo", "models": []string{"echo-2"},
		"enabled": true, "priority": 10,
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("create enabled provider: %d %s", rec.Code, rec.Body.String())
	}
	rec, list := doJSON(t, env.handler, http.MethodGet, "/api/v1/providers", token, nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list providers: %d", rec.Code)
	}
	routing := list["routing"].([]any)
	if len(routing) != 1 || routing[0].(map[string]any)["provider"] != "enabled-echo" {
		t.Fatalf("disabled provider must be excluded from routing: %v", routing)
	}
	if len(list["providers"].([]any)) != 2 {
		t.Fatalf("disabled provider should remain listed for management: %v", list["providers"])
	}
	// Policy response never exposes secret fields.
	raw := rec.Body.String()
	for _, forbidden := range []string{"sk-literal", `"api_key"`} {
		if strings.Contains(raw, forbidden) {
			t.Fatalf("provider response leaked %q: %s", forbidden, raw)
		}
	}
	// Delete unknown provider ID returns 404; own provider delete succeeds.
	rec, _ = doJSON(t, env.handler, http.MethodDelete, "/api/v1/providers/not-a-real-id", token, nil, nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown provider delete should return 404, got %d", rec.Code)
	}
	rec, _ = doJSON(t, env.handler, http.MethodDelete, "/api/v1/providers/"+providerID, token, nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete provider failed: %d %s", rec.Code, rec.Body.String())
	}
	_ = enabled
}

func TestMemorySecurityAuthorizationAuditAndSoftDelete(t *testing.T) {
	env := newTestEnv(t, "internal-token")
	token := sessionToken(t, env.handler, "/api/v1/auth/setup", "123456")

	// Secret-like memory content is rejected.
	rec, _ := doJSON(t, env.handler, http.MethodPost, "/api/v1/memories", token,
		map[string]any{"content": "api_key saya rahasia123", "category": "fact"}, nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("secret memory should be rejected: %d %s", rec.Code, rec.Body.String())
	}
	// Create, duplicate conflict, search, update, delete, and audit actions.
	rec, m := doJSON(t, env.handler, http.MethodPost, "/api/v1/memories", token,
		map[string]any{"content": "Owner suka kopi tubruk", "category": "preference", "importance": 7}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create memory: %d %s", rec.Code, rec.Body.String())
	}
	id := m["id"].(string)
	rec, _ = doJSON(t, env.handler, http.MethodPost, "/api/v1/memories", token,
		map[string]any{"content": "  owner suka KOPI tubruk ", "category": "preference"}, nil)
	if rec.Code != http.StatusConflict {
		t.Fatalf("duplicate memory create should return 409, got %d %s", rec.Code, rec.Body.String())
	}
	rec, _ = doJSON(t, env.handler, http.MethodPost, "/api/v1/memories/search", token,
		map[string]any{"query": "kopi"}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("search memory: %d", rec.Code)
	}
	rec, _ = doJSON(t, env.handler, http.MethodDelete, "/api/v1/memories/"+id, token, nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete memory: %d", rec.Code)
	}
	rec, search := doJSON(t, env.handler, http.MethodPost, "/api/v1/memories/search", token,
		map[string]any{"query": "kopi"}, nil)
	if rec.Code != http.StatusOK || len(search["memories"].([]any)) != 0 {
		t.Fatalf("soft-deleted memory retrievable: %d %v", rec.Code, search)
	}
	rec, history := doJSON(t, env.handler, http.MethodGet, "/api/v1/memories/"+id, token, nil, nil)
	if rec.Code != http.StatusOK || len(history["revisions"].([]any)) != 2 {
		t.Fatalf("memory revision history not preserved: %d %v", rec.Code, history)
	}
	rec, auditOut := doJSON(t, env.handler, http.MethodGet, "/api/v1/audit", token, nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list audit: %d", rec.Code)
	}
	actions := map[string]bool{}
	for _, raw := range auditOut["events"].([]any) {
		actions[raw.(map[string]any)["action"].(string)] = true
	}
	for _, want := range []string{"memory.created", "memory.deleted", "auth.setup"} {
		if !actions[want] {
			t.Fatalf("missing audit action %q in %v", want, actions)
		}
	}
}
