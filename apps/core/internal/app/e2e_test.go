//go:build e2e

package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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

const e2eInternalToken = "e2e-internal-service-token"

func freePort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve port: %v", err)
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port
}

func startRuntime(t *testing.T, root string, port int) (baseURL string, stop func()) {
	t.Helper()
	venvPython := filepath.Join(root, "apps", "ai-runtime", ".venv", "bin", "python")
	if _, err := os.Stat(venvPython); err != nil {
		t.Fatalf("python runtime venv not found at %s: %v", venvPython, err)
	}
	cmd := exec.Command(venvPython, "-m", "fala_ai_runtime")
	cmd.Dir = filepath.Join(root, "apps", "ai-runtime")
	cmd.Env = append(os.Environ(),
		"FALA_AI_RUNTIME_HOST=127.0.0.1",
		fmt.Sprintf("FALA_AI_RUNTIME_PORT=%d", port),
		"FALA_AI_RUNTIME_LOG_LEVEL=WARNING",
		"FALA_AI_RUNTIME_DOCS_ENABLED=false",
		fmt.Sprintf("FALA_INTERNAL_SERVICE_TOKEN=%s", e2eInternalToken),
	)
	var logs bytes.Buffer
	cmd.Stdout = &logs
	cmd.Stderr = &logs
	if err := cmd.Start(); err != nil {
		t.Fatalf("start python runtime: %v", err)
	}
	stop = func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		_, _ = cmd.Process.Wait()
		if t.Failed() {
			t.Logf("runtime logs:\n%s", logs.String())
		}
	}
	baseURL = fmt.Sprintf("http://127.0.0.1:%d", port)
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get(baseURL + "/healthz")
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return baseURL, stop
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	stop()
	t.Fatalf("python runtime did not become healthy in time")
	return "", nil
}

type e2eRepos struct {
	auth          auth.Repository
	conversation  conversation.Repository
	memory        memory.Repository
	personality   personality.Repository
	behavior      behavior.Repository
	orchestration orchestration.Repository
	tasks         tasks.Repository
	audit         audit.Store
}

func newE2ERepos() *e2eRepos {
	return &e2eRepos{
		auth:          auth.NewMemoryRepository(),
		conversation:  conversation.NewMemoryRepository(),
		memory:        memory.NewMemoryRepository(),
		personality:   personality.NewMemoryRepository(),
		behavior:      behavior.NewMemoryRepository(),
		orchestration: orchestration.NewMemoryRepository(),
		tasks:         tasks.NewMemoryRepository(),
		audit:         audit.NewMemoryStore(),
	}
}

// buildRestartedApp constructs a fresh application over the same repositories,
// standing in for a process restart while PostgreSQL live validation is pending.
func buildRestartedApp(t *testing.T, repos *e2eRepos, runtimeURL string) (http.Handler, *tasks.Service) {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	taskService := tasks.NewService(repos.tasks)
	application := New(Dependencies{
		Logger:          logger,
		Version:         "e2e",
		Auth:            auth.NewService(repos.auth, time.Hour),
		Conversations:   conversation.NewService(repos.conversation),
		Memory:          memory.NewService(repos.memory),
		Personality:     personality.NewService(repos.personality),
		Behavior:        behavior.NewService(repos.behavior),
		Orchestration:   orchestration.NewService(repos.orchestration, orchestration.NewHTTPRuntimeClient(runtimeURL, e2eInternalToken)),
		Tasks:           taskService,
		Audit:           audit.NewService(repos.audit),
		InternalToken:   e2eInternalToken,
		SessionTTL:      time.Hour,
		TaskWorkerReady: true,
	})
	router := httpapi.NewRouter(logger, nil, application.Register)
	return router, taskService
}

func e2eJSON(t *testing.T, client *http.Client, base, method, path, token string, body any, headers map[string]string) (int, map[string]any, *http.Response) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, base+path, reader)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var out map[string]any
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &out)
	}
	return resp.StatusCode, out, resp
}

func TestE2EPhase8FlowWithRealRuntime(t *testing.T) {
	root, err := filepath.Abs("../../../..")
	if err != nil {
		t.Fatal(err)
	}
	port := freePort(t)
	runtimeURL, stopRuntime := startRuntime(t, root, port)
	defer stopRuntime()

	// Verify runtime internal auth is fail-closed without token and open with it.
	client := &http.Client{Timeout: 10 * time.Second}
	req, _ := http.NewRequest(http.MethodGet, runtimeURL+"/internal/status", nil)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected runtime internal status 401 without token, got %d", resp.StatusCode)
	}
	statusCode, rtStatus, _ := e2eJSON(t, client, runtimeURL, http.MethodGet, "/internal/status", "", nil,
		map[string]string{"X-Internal-Service-Token": e2eInternalToken})
	if statusCode != http.StatusOK || rtStatus["service"] != "fala-ai-runtime" {
		t.Fatalf("runtime internal status: %d %v", statusCode, rtStatus)
	}

	repos := newE2ERepos()
	handler, taskService := buildRestartedApp(t, repos, runtimeURL)
	server := httptest.NewServer(handler)
	base := server.URL

	// 1. Auth setup + session.
	statusCode, authStatus, _ := e2eJSON(t, client, base, http.MethodGet, "/api/v1/auth/status", "", nil, nil)
	if statusCode != 200 || authStatus["pin_configured"] != false {
		t.Fatalf("auth status: %d %v", statusCode, authStatus)
	}
	statusCode, _, resp = e2eJSON(t, client, base, http.MethodPost, "/api/v1/auth/setup", "", map[string]any{"pin": "246810"}, nil)
	if statusCode != http.StatusCreated {
		t.Fatalf("setup failed: %d", statusCode)
	}
	var token string
	for _, cookie := range resp.Cookies() {
		if cookie.Name == sessionCookieName {
			token = cookie.Value
		}
	}
	if token == "" {
		t.Fatal("missing session cookie")
	}

	// 2. Provider policy from core must be non-secret and reach runtime routing.
	statusCode, _, _ = e2eJSON(t, client, base, http.MethodPost, "/api/v1/providers", token, map[string]any{
		"name": "echo", "kind": "echo", "models": []string{"echo-1"}, "enabled": true, "priority": 10,
		"api_key": "should-be-rejected",
	}, nil)
	if statusCode != http.StatusBadRequest {
		t.Fatalf("expected secret/unknown provider field rejection, got %d", statusCode)
	}
	// This provider exists only in core policy, not in the runtime process env;
	// using it proves core policy is propagated to the runtime registry.
	statusCode, provider, _ := e2eJSON(t, client, base, http.MethodPost, "/api/v1/providers", token, map[string]any{
		"name": "core-echo", "kind": "echo", "models": []string{"echo-2"}, "enabled": true, "priority": 10,
	}, nil)
	if statusCode != http.StatusOK || provider["name"] != "core-echo" {
		t.Fatalf("upsert provider: %d %v", statusCode, provider)
	}

	// 3. Conversation + chat through real Python runtime.
	statusCode, conv, _ := e2eJSON(t, client, base, http.MethodPost, "/api/v1/conversations", token,
		map[string]any{"title": "E2E Phase 8"}, nil)
	if statusCode != http.StatusCreated {
		t.Fatalf("create conversation: %d %v", statusCode, conv)
	}
	convID := conv["id"].(string)

	statusCode, turn1, _ := e2eJSON(t, client, base, http.MethodPost, "/api/v1/conversations/"+convID+"/messages", token,
		map[string]any{"content": "Tolong ingat aku suka kopi tubruk tanpa gula"}, nil)
	if statusCode != http.StatusCreated {
		t.Fatalf("turn 1: %d %v", statusCode, turn1)
	}
	aiTask1 := turn1["ai_task"].(map[string]any)
	if aiTask1["provider"] != "core-echo" || aiTask1["model"] != "echo-2" || aiTask1["status"] != "succeeded" {
		t.Fatalf("unexpected ai task (core provider policy not applied?): %v", aiTask1)
	}
	memStored := turn1["memory"].(map[string]any)["stored"].([]any)
	if len(memStored) != 1 {
		t.Fatalf("expected 1 extracted memory, got %v", turn1["memory"])
	}
	memID := memStored[0].(map[string]any)["id"].(string)

	// 4. Second turn must retrieve the memory and use it in real runtime reply.
	statusCode, turn2, _ := e2eJSON(t, client, base, http.MethodPost, "/api/v1/conversations/"+convID+"/messages", token,
		map[string]any{"content": "Kopi apa yang cocok buat pagi?"}, nil)
	if statusCode != http.StatusCreated {
		t.Fatalf("turn 2: %d %v", statusCode, turn2)
	}
	reply2 := turn2["assistant_message"].(map[string]any)["content"].(string)
	if !strings.Contains(strings.ToLower(reply2), "kopi tubruk") {
		t.Fatalf("expected retrieved memory in runtime reply, got %q", reply2)
	}

	// 5. Personality adaptive update + immutable fixed core rejection.
	statusCode, _, _ = e2eJSON(t, client, base, http.MethodPut, "/api/v1/personality", token,
		map[string]any{"name": "Evil"}, nil)
	if statusCode != http.StatusUnprocessableEntity {
		t.Fatalf("expected fixed core rejection, got %d", statusCode)
	}
	statusCode, profile, _ := e2eJSON(t, client, base, http.MethodPut, "/api/v1/personality", token,
		map[string]any{"adaptive": map[string]any{"tone": "playful", "warmth": 9}}, nil)
	if statusCode != http.StatusOK || profile["version"].(float64) != 2 {
		t.Fatalf("personality update: %d %v", statusCode, profile)
	}

	// 6. Behavior trigger policy + lifecycle.
	statusCode, suppressed, _ := e2eJSON(t, client, base, http.MethodPost, "/api/v1/behavior/evaluate", token,
		map[string]any{"trigger_type": "screen_monitoring"}, nil)
	if statusCode != 200 || suppressed["allowed"] != false || suppressed["reason"] != "prohibited_hidden_monitoring" {
		t.Fatalf("expected prohibited suppression, got %d %v", statusCode, suppressed)
	}
	statusCode, allowed, _ := e2eJSON(t, client, base, http.MethodPost, "/api/v1/behavior/evaluate", token,
		map[string]any{"trigger_type": "proactive_initiation", "consent": true}, nil)
	if statusCode != 200 || allowed["allowed"] != true {
		t.Fatalf("expected allowed trigger, got %d %v", statusCode, allowed)
	}
	triggerID := allowed["trigger"].(map[string]any)["id"].(string)
	statusCode, delivered, _ := e2eJSON(t, client, base, http.MethodPost, "/api/v1/behavior/triggers/"+triggerID+"/status", token,
		map[string]any{"status": "delivered"}, nil)
	if statusCode != 200 || delivered["status"] != "delivered" {
		t.Fatalf("deliver trigger: %d %v", statusCode, delivered)
	}

	// 7. Background task persisted queue + worker handler execution.
	statusCode, taskOut, _ := e2eJSON(t, client, base, http.MethodPost, "/api/v1/tasks", token,
		map[string]any{
			"type": "proactive_check",
			"payload": map[string]any{
				"trigger_type": "activity_companionship", "consent": true,
				"context": map[string]any{"source": "e2e"},
			},
		}, nil)
	if statusCode != http.StatusCreated {
		t.Fatalf("create proactive task: %d %v", statusCode, taskOut)
	}
	taskID := taskOut["id"].(string)
	processed, err := taskService.ProcessDue(context.Background(), time.Now().UTC())
	if err != nil || processed < 1 {
		t.Fatalf("process due tasks: processed=%d err=%v", processed, err)
	}
	statusCode, taskDetail, _ := e2eJSON(t, client, base, http.MethodGet, "/api/v1/tasks/"+taskID, token, nil, nil)
	if statusCode != 200 || taskDetail["task"].(map[string]any)["status"] != "succeeded" {
		t.Fatalf("expected proactive task succeeded, got %d %v", statusCode, taskDetail)
	}

	// 8. Memory revision update and relation.
	newContent := "Owner suka kopi tubruk hangat tanpa gula"
	statusCode, updatedMem, _ := e2eJSON(t, client, base, http.MethodPatch, "/api/v1/memories/"+memID, token,
		map[string]any{"content": newContent, "reason": "e2e refinement"}, nil)
	if statusCode != 200 || updatedMem["revision"].(float64) != 2 {
		t.Fatalf("memory update: %d %v", statusCode, updatedMem)
	}
	statusCode, _, _ = e2eJSON(t, client, base, http.MethodPost, "/api/v1/memories", token,
		map[string]any{"content": "Owner suka teh hangat di sore hari", "category": "preference"}, nil)
	if statusCode != http.StatusCreated {
		t.Fatalf("create second memory: %d", statusCode)
	}
	_, memList, _ := e2eJSON(t, client, base, http.MethodGet, "/api/v1/memories", token, nil, nil)
	memories := memList["memories"].([]any)
	if len(memories) != 2 {
		t.Fatalf("expected 2 memories, got %d", len(memories))
	}
	secondMemID := ""
	for _, raw := range memories {
		m := raw.(map[string]any)
		if m["id"].(string) != memID {
			secondMemID = m["id"].(string)
		}
	}
	statusCode, relation, _ := e2eJSON(t, client, base, http.MethodPost, "/api/v1/memories/"+memID+"/relations", token,
		map[string]any{"to_memory_id": secondMemID, "relation_type": "related_to"}, nil)
	if statusCode != http.StatusCreated || relation["relation_type"] != "related_to" {
		t.Fatalf("add relation: %d %v", statusCode, relation)
	}

	// 9. Simulated restart: new app instance over same repositories.
	server.Close()
	handler2, _ := buildRestartedApp(t, repos, runtimeURL)
	server2 := httptest.NewServer(handler2)
	defer server2.Close()
	base = server2.URL

	statusCode, convDetail, _ := e2eJSON(t, client, base, http.MethodGet, "/api/v1/conversations/"+convID, token, nil, nil)
	if statusCode != 200 {
		t.Fatalf("conversation after restart: %d %v", statusCode, convDetail)
	}
	if len(convDetail["messages"].([]any)) != 4 {
		t.Fatalf("expected 4 persisted messages after restart, got %d", len(convDetail["messages"].([]any)))
	}
	statusCode, memAfter, _ := e2eJSON(t, client, base, http.MethodGet, "/api/v1/memories/"+memID, token, nil, nil)
	if statusCode != 200 || len(memAfter["revisions"].([]any)) != 2 {
		t.Fatalf("memory revision history after restart: %d %v", statusCode, memAfter)
	}
	statusCode, personalityAfter, _ := e2eJSON(t, client, base, http.MethodGet, "/api/v1/personality", token, nil, nil)
	if statusCode != 200 || personalityAfter["effective"].(map[string]any)["version"].(float64) != 2 {
		t.Fatalf("personality after restart: %d %v", statusCode, personalityAfter)
	}
	statusCode, taskAfter, _ := e2eJSON(t, client, base, http.MethodGet, "/api/v1/tasks/"+taskID, token, nil, nil)
	if statusCode != 200 || taskAfter["task"].(map[string]any)["status"] != "succeeded" {
		t.Fatalf("task after restart: %d %v", statusCode, taskAfter)
	}
	statusCode, systemAfter, _ := e2eJSON(t, client, base, http.MethodGet, "/api/v1/system/status", token, nil, nil)
	if statusCode != 200 || systemAfter["ai_runtime"] != "ok" || systemAfter["active_memories"].(float64) != 2 {
		t.Fatalf("system status after restart: %d %v", statusCode, systemAfter)
	}
}
