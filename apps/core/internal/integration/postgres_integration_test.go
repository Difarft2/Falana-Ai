//go:build integration

package integration

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/Difarft2/Falana-Ai/apps/core/internal/idgen"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/auth"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/memory"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/tasks"
)

func TestPostgresAppFlowPersistenceAcrossRestart(t *testing.T) {
	db := openIntegrationDB(t)
	ctx := context.Background()
	runtime := &stubRuntime{}
	stack := newAppStack(db.pool, runtime)
	token := sessionToken(t, stack.handler, "/api/v1/auth/setup", "123456")

	// Conversation history persists separately from permanent memory.
	rec, conv := doJSON(t, stack.handler, http.MethodPost, "/api/v1/conversations", token,
		map[string]any{"title": "Postgres flow"}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create conversation: %d %s", rec.Code, rec.Body.String())
	}
	convID := conv["id"].(string)

	rec, out := doJSON(t, stack.handler, http.MethodPost, "/api/v1/conversations/"+convID+"/messages", token,
		map[string]any{"content": "Tolong ingat aku suka kopi tubruk tanpa gula"}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("first message: %d %s", rec.Code, rec.Body.String())
	}
	stored := out["memory"].(map[string]any)["stored"].([]any)
	if len(stored) != 1 {
		t.Fatalf("expected one stored memory candidate, got %v", stored)
	}
	rec, _ = doJSON(t, stack.handler, http.MethodPost, "/api/v1/conversations/"+convID+"/messages", token,
		map[string]any{"content": "Apa kabar hari ini?"}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("second message: %d %s", rec.Code, rec.Body.String())
	}
	if len(runtime.requests) != 2 || len(runtime.requests[1].Memories) != 1 {
		t.Fatalf("expected retrieved memory in second turn, got %+v", runtime.requests)
	}

	// Memory update records a revision; relation connects memories.
	rec, memList := doJSON(t, stack.handler, http.MethodGet, "/api/v1/memories", token, nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list memories: %d", rec.Code)
	}
	activeMemories := memList["memories"].([]any)
	if len(activeMemories) != 1 {
		t.Fatalf("expected one active memory, got %v", activeMemories)
	}
	activeID := activeMemories[0].(map[string]any)["id"].(string)
	rec, updated := doJSON(t, stack.handler, http.MethodPatch, "/api/v1/memories/"+activeID, token,
		map[string]any{"content": "Owner suka kopi tubruk hangat tanpa gula", "importance": 8, "reason": "refined"}, nil)
	if rec.Code != http.StatusOK || updated["revision"].(float64) != 2 {
		t.Fatalf("update memory: %d %v", rec.Code, updated)
	}
	rec, mem2 := doJSON(t, stack.handler, http.MethodPost, "/api/v1/memories", token,
		map[string]any{"content": "Belajar bahasa Jepang setiap minggu", "category": "goal"}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create second memory: %d %s", rec.Code, rec.Body.String())
	}
	mem2ID := mem2["id"].(string)
	rec, _ = doJSON(t, stack.handler, http.MethodPost, "/api/v1/memories/"+activeID+"/relations", token,
		map[string]any{"to_memory_id": mem2ID, "relation_type": "related_to"}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("add relation: %d %s", rec.Code, rec.Body.String())
	}

	// Sensitive implicit extraction waits for owner approval; soft delete hides
	// a memory from retrieval while preserving revisions.
	pendingResult, err := stack.memory.EvaluateCandidates(ctx, []memory.Candidate{{
		Content: "Owner rutin memeriksa kesehatan di klinik", Category: "fact",
		Confidence: 0.93, Importance: 6, Sensitivity: "sensitive",
		PermissionScope: "restricted", Explicit: false, Reason: "pattern_fact",
	}}, memory.CandidateProvenance{ConversationID: convID})
	if err != nil || len(pendingResult.Stored) != 1 {
		t.Fatalf("evaluate sensitive candidate: %+v err=%v", pendingResult, err)
	}
	pendingID := pendingResult.Stored[0].ID
	if pendingResult.Stored[0].Status != "pending" {
		t.Fatalf("expected pending sensitive memory, got %+v", pendingResult.Stored[0])
	}
	rec, deleted := doJSON(t, stack.handler, http.MethodPost, "/api/v1/memories", token,
		map[string]any{"content": "Kebiasaan sementara minum soda", "category": "routine"}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create deleted memory: %d %s", rec.Code, rec.Body.String())
	}
	deletedID := deleted["id"].(string)
	rec, _ = doJSON(t, stack.handler, http.MethodDelete, "/api/v1/memories/"+deletedID, token, nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete memory: %d %s", rec.Code, rec.Body.String())
	}

	// Provider policy, personality, behavior, tasks and audit persist.
	rec, provider := doJSON(t, stack.handler, http.MethodPost, "/api/v1/providers", token,
		map[string]any{
			"name": "local-echo", "kind": "echo", "models": []string{"echo-1"},
			"enabled": true, "priority": 10,
		}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("upsert provider: %d %s", rec.Code, rec.Body.String())
	}
	providerID := provider["id"].(string)
	rec, provider = doJSON(t, stack.handler, http.MethodPost, "/api/v1/providers", token,
		map[string]any{
			"id": providerID, "name": "local-echo", "kind": "echo", "models": []string{"echo-1", "echo-2"},
			"enabled": true, "priority": 7,
		}, nil)
	if rec.Code != http.StatusOK || provider["priority"].(float64) != 7 {
		t.Fatalf("update provider: %d %s", rec.Code, rec.Body.String())
	}

	rec, _ = doJSON(t, stack.handler, http.MethodPut, "/api/v1/personality", token,
		map[string]any{"adaptive": map[string]any{"tone": "calm", "warmth": 9}}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("update personality: %d %s", rec.Code, rec.Body.String())
	}
	rec, trigger := doJSON(t, stack.handler, http.MethodPost, "/api/v1/behavior/evaluate", token,
		map[string]any{"trigger_type": "activity_companionship"}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("evaluate behavior: %d %s", rec.Code, rec.Body.String())
	}
	triggerID := trigger["trigger"].(map[string]any)["id"].(string)
	rec, _ = doJSON(t, stack.handler, http.MethodPost, "/api/v1/behavior/triggers/"+triggerID+"/status", token,
		map[string]any{"status": "delivered"}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("update trigger status: %d %s", rec.Code, rec.Body.String())
	}

	rec, task1 := doJSON(t, stack.handler, http.MethodPost, "/api/v1/tasks", token,
		map[string]any{"type": "noop", "payload": map[string]any{"phase": "before"}}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create task1: %d %s", rec.Code, rec.Body.String())
	}
	task1ID := task1["id"].(string)
	processed, err := stack.tasks.ProcessDue(ctx, time.Now().UTC())
	if err != nil || processed != 1 {
		t.Fatalf("process task1: processed=%d err=%v", processed, err)
	}
	rec, task2 := doJSON(t, stack.handler, http.MethodPost, "/api/v1/tasks", token,
		map[string]any{"type": "noop", "payload": map[string]any{"phase": "after_restart"}}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create task2: %d %s", rec.Code, rec.Body.String())
	}
	task2ID := task2["id"].(string)

	// Simulate process restart with fresh services over the same PostgreSQL pool.
	restarted := newAppStack(db.pool, runtime)

	rec, list := doJSON(t, restarted.handler, http.MethodGet, "/api/v1/conversations", token, nil, nil)
	if rec.Code != http.StatusOK || len(list["conversations"].([]any)) != 1 {
		t.Fatalf("conversations after restart: %d %v", rec.Code, list)
	}
	rec, detail := doJSON(t, restarted.handler, http.MethodGet, "/api/v1/conversations/"+convID, token, nil, nil)
	if rec.Code != http.StatusOK || len(detail["messages"].([]any)) != 4 {
		t.Fatalf("messages after restart: %d %v", rec.Code, detail)
	}

	rec, active := doJSON(t, restarted.handler, http.MethodGet, "/api/v1/memories?status=active", token, nil, nil)
	if rec.Code != http.StatusOK || len(active["memories"].([]any)) != 2 {
		t.Fatalf("active memories after restart: %d %v", rec.Code, active)
	}
	rec, memDetail := doJSON(t, restarted.handler, http.MethodGet, "/api/v1/memories/"+activeID, token, nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("memory detail after restart: %d %s", rec.Code, rec.Body.String())
	}
	revs := memDetail["revisions"].([]any)
	rels := memDetail["relations"].([]any)
	if len(revs) != 2 || len(rels) != 1 {
		t.Fatalf("expected revisions and relations after restart, got revisions=%v relations=%v", revs, rels)
	}
	if memDetail["memory"].(map[string]any)["content"] != "Owner suka kopi tubruk hangat tanpa gula" {
		t.Fatalf("updated memory content not persisted: %v", memDetail["memory"])
	}
	rec, deletedDetail := doJSON(t, restarted.handler, http.MethodGet, "/api/v1/memories/"+deletedID, token, nil, nil)
	if rec.Code != http.StatusOK || len(deletedDetail["revisions"].([]any)) != 2 {
		t.Fatalf("soft-deleted memory history not preserved: %d %v", rec.Code, deletedDetail)
	}
	rec, search := doJSON(t, restarted.handler, http.MethodPost, "/api/v1/memories/search", token,
		map[string]any{"query": "soda"}, nil)
	if rec.Code != http.StatusOK || len(search["memories"].([]any)) != 0 {
		t.Fatalf("soft-deleted memory must not be retrievable: %d %v", rec.Code, search)
	}
	rec, pending := doJSON(t, restarted.handler, http.MethodGet, "/api/v1/memories?status=pending", token, nil, nil)
	if rec.Code != http.StatusOK || len(pending["memories"].([]any)) != 1 {
		t.Fatalf("pending memories after restart: %d %v", rec.Code, pending)
	}
	rec, approved := doJSON(t, restarted.handler, http.MethodPost, "/api/v1/memories/"+pendingID+"/approve", token, nil, nil)
	if rec.Code != http.StatusOK || approved["status"] != "active" {
		t.Fatalf("approve memory after restart: %d %v", rec.Code, approved)
	}
	rec, restrictedSearch := doJSON(t, restarted.handler, http.MethodPost, "/api/v1/memories/search", token,
		map[string]any{"query": "kesehatan", "include_restricted": true}, nil)
	if rec.Code != http.StatusOK || len(restrictedSearch["memories"].([]any)) != 1 {
		t.Fatalf("approved restricted memory should be retrievable with explicit scope: %d %v", rec.Code, restrictedSearch)
	}

	rec, providers := doJSON(t, restarted.handler, http.MethodGet, "/api/v1/providers", token, nil, nil)
	if rec.Code != http.StatusOK || len(providers["providers"].([]any)) != 1 {
		t.Fatalf("providers after restart: %d %v", rec.Code, providers)
	}
	rec, personality := doJSON(t, restarted.handler, http.MethodGet, "/api/v1/personality", token, nil, nil)
	effective := personality["effective"].(map[string]any)
	if rec.Code != http.StatusOK || effective["version"].(float64) != 2 {
		t.Fatalf("personality after restart: %d %v", rec.Code, personality)
	}
	rec, behavior := doJSON(t, restarted.handler, http.MethodGet, "/api/v1/behavior", token, nil, nil)
	if rec.Code != http.StatusOK || len(behavior["triggers"].([]any)) != 1 {
		t.Fatalf("behavior after restart: %d %v", rec.Code, behavior)
	}

	rec, task1Detail := doJSON(t, restarted.handler, http.MethodGet, "/api/v1/tasks/"+task1ID, token, nil, nil)
	if rec.Code != http.StatusOK || task1Detail["task"].(map[string]any)["status"] != "succeeded" {
		t.Fatalf("task1 after restart: %d %v", rec.Code, task1Detail)
	}
	if len(task1Detail["events"].([]any)) != 3 {
		t.Fatalf("expected created/started/succeeded events, got %v", task1Detail["events"])
	}
	processed, err = restarted.tasks.ProcessDue(ctx, time.Now().UTC())
	if err != nil || processed != 1 {
		t.Fatalf("process task2 after restart: processed=%d err=%v", processed, err)
	}
	rec, task2Detail := doJSON(t, restarted.handler, http.MethodGet, "/api/v1/tasks/"+task2ID, token, nil, nil)
	if rec.Code != http.StatusOK || task2Detail["task"].(map[string]any)["status"] != "succeeded" {
		t.Fatalf("task2 after restart: %d %v", rec.Code, task2Detail)
	}

	rec, aiTasks := doJSON(t, restarted.handler, http.MethodGet, "/api/v1/ai-tasks", token, nil, nil)
	aiList := aiTasks["tasks"].([]any)
	if rec.Code != http.StatusOK || len(aiList) < 2 {
		t.Fatalf("AI tasks after restart: %d %v", rec.Code, aiTasks)
	}
	aiTaskID := aiList[0].(map[string]any)["id"].(string)
	rec, aiDetail := doJSON(t, restarted.handler, http.MethodGet, "/api/v1/ai-tasks/"+aiTaskID, token, nil, nil)
	if rec.Code != http.StatusOK || len(aiDetail["attempts"].([]any)) < 1 {
		t.Fatalf("AI task attempts after restart: %d %v", rec.Code, aiDetail)
	}
	rec, auditOut := doJSON(t, restarted.handler, http.MethodGet, "/api/v1/audit", token, nil, nil)
	if rec.Code != http.StatusOK || len(auditOut["events"].([]any)) == 0 {
		t.Fatalf("audit events after restart: %d %v", rec.Code, auditOut)
	}
	if len(runtime.requests) != 2 {
		t.Fatalf("restart should not replay runtime requests, got %d", len(runtime.requests))
	}
}

func TestPostgresTransactionRollbackOnMemoryWriteFailure(t *testing.T) {
	db := openIntegrationDB(t)
	ctx := context.Background()
	repo := memory.NewPostgresRepository(db.pool)
	now := time.Now().UTC()

	// Create fails when the revision row is invalid; the memory insert must roll back.
	m := &memory.Memory{
		ID: idgen.NewUUID(), Content: "Transaksi harus rollback", Category: "fact",
		SourceType: "manual", Provenance: map[string]any{"source": "test"},
		Confidence: 1, Importance: 5, Sensitivity: "normal", PermissionScope: "owner_only",
		Status: "active", Revision: 1, CreatedAt: now, UpdatedAt: now,
	}
	badRev := memory.Revision{
		ID: idgen.NewUUID(), MemoryID: idgen.NewUUID(), Revision: 1, Content: m.Content,
		Category: m.Category, Confidence: m.Confidence, Importance: m.Importance,
		Sensitivity: m.Sensitivity, PermissionScope: m.PermissionScope, Status: m.Status,
		Reason: "created", Actor: "owner", CreatedAt: now,
	}
	if err := repo.Create(ctx, m, badRev); err == nil {
		t.Fatal("expected foreign key failure when inserting mismatched revision")
	}
	if _, err := repo.Get(ctx, m.ID); !errors.Is(err, memory.ErrNotFound) {
		t.Fatalf("memory must be rolled back after revision failure, got %v", err)
	}

	svc := memory.NewService(repo)
	created, err := svc.Create(ctx, memory.CreateInput{Content: "Konten awal untuk rollback", Category: "fact"})
	if err != nil {
		t.Fatalf("create baseline memory: %v", err)
	}
	original, err := repo.Get(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	// Update fails when the new revision duplicates an existing (memory_id, revision).
	modified := *original
	modified.Content = "Konten gagal yang tidak boleh tersimpan"
	modified.Revision = 2
	modified.UpdatedAt = now.Add(time.Minute)
	duplicateRev := memory.Revision{
		ID: idgen.NewUUID(), MemoryID: created.ID, Revision: 1, Content: modified.Content,
		Category: modified.Category, Confidence: modified.Confidence, Importance: modified.Importance,
		Sensitivity: modified.Sensitivity, PermissionScope: modified.PermissionScope,
		Status: modified.Status, Reason: "duplicate", Actor: "owner", CreatedAt: now,
	}
	if err := repo.Update(ctx, &modified, duplicateRev); err == nil {
		t.Fatal("expected unique revision failure")
	}
	after, err := repo.Get(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.Content != "Konten awal untuk rollback" || after.Revision != 1 {
		t.Fatalf("memory update must be rolled back, got %+v", after)
	}
	revs, err := repo.ListRevisions(ctx, created.ID)
	if err != nil || len(revs) != 1 {
		t.Fatalf("expected one revision after rollback, got %d err=%v", len(revs), err)
	}
}

func TestPostgresConcurrentDuplicateMemoryAndTaskClaim(t *testing.T) {
	db := openIntegrationDB(t)
	ctx := context.Background()
	memorySvc := memory.NewService(memory.NewPostgresRepository(db.pool))

	const workers = 8
	start := make(chan struct{})
	var wg sync.WaitGroup
	results := make([]*memory.EvaluationResult, workers)
	errs := make([]error, workers)
	for i := range workers {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			<-start
			results[index], errs[index] = memorySvc.EvaluateCandidates(ctx, []memory.Candidate{{
				Content: "Owner menyukai kopi tubruk hangat", Category: "preference",
				Confidence: 0.95, Importance: 7, Explicit: true, Reason: "explicit_remember",
			}}, memory.CandidateProvenance{})
		}(i)
	}
	close(start)
	wg.Wait()

	stored, skippedDuplicate := 0, 0
	for i := range workers {
		if errs[i] != nil {
			t.Fatalf("worker %d error: %v", i, errs[i])
		}
		stored += len(results[i].Stored)
		for _, skipped := range results[i].Skipped {
			if skipped.Reason == "duplicate" {
				skippedDuplicate++
			}
		}
	}
	if stored != 1 || skippedDuplicate != workers-1 {
		t.Fatalf("expected exactly one stored and %d duplicates, got stored=%d duplicates=%d", workers-1, stored, skippedDuplicate)
	}
	active, err := memorySvc.List(ctx, memory.ListFilter{Status: "active"})
	if err != nil || len(active) != 1 {
		t.Fatalf("expected one active memory after concurrent writes, got %d err=%v", len(active), err)
	}

	taskRepo := tasks.NewPostgresRepository(db.pool)
	taskSvc := tasks.NewService(taskRepo)
	taskSvc.RegisterHandler("noop", func(context.Context, *tasks.Task) (map[string]any, error) {
		return map[string]any{"ok": true}, nil
	})
	for i := range 10 {
		if _, err := taskSvc.Create(ctx, tasks.CreateInput{Type: "noop", Payload: map[string]any{"n": i}}); err != nil {
			t.Fatalf("create task %d: %v", i, err)
		}
	}
	claimStart := make(chan struct{})
	claimedByWorker := make([][]tasks.Task, 4)
	claimErrs := make([]error, 4)
	for i := range claimedByWorker {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			<-claimStart
			claimedByWorker[index], claimErrs[index] = taskRepo.ClaimDue(ctx, time.Now().UTC().Add(time.Minute), 3)
		}(i)
	}
	close(claimStart)
	wg.Wait()

	seen := map[string]bool{}
	total := 0
	for i := range claimedByWorker {
		if claimErrs[i] != nil {
			t.Fatalf("claim worker %d error: %v", i, claimErrs[i])
		}
		for _, task := range claimedByWorker[i] {
			if seen[task.ID] {
				t.Fatalf("task %s was claimed more than once", task.ID)
			}
			seen[task.ID] = true
			total++
		}
	}
	if total != 10 {
		t.Fatalf("expected all 10 tasks claimed exactly once, got %d", total)
	}
}

func TestPostgresAuthAndRepositoryLifecycle(t *testing.T) {
	db := openIntegrationDB(t)
	ctx := context.Background()

	authSvc := auth.NewService(auth.NewPostgresRepository(db.pool), time.Hour)
	token, err := authSvc.Setup(ctx, "123456")
	if err != nil {
		t.Fatalf("setup owner PIN: %v", err)
	}
	if err := authSvc.Authenticate(ctx, token); err != nil {
		t.Fatalf("authenticate persisted session: %v", err)
	}
	// Lockout persists across a fresh service instance.
	restartedAuth := auth.NewService(auth.NewPostgresRepository(db.pool), time.Hour)
	for i := range 4 {
		if _, err := restartedAuth.Login(ctx, "000000"); !errors.Is(err, auth.ErrInvalidPIN) {
			t.Fatalf("failed login %d: got %v", i+1, err)
		}
	}
	if _, err := restartedAuth.Login(ctx, "000000"); !errors.Is(err, auth.ErrLocked) {
		t.Fatalf("fifth failed login should lock account, got %v", err)
	}
	again := auth.NewService(auth.NewPostgresRepository(db.pool), time.Hour)
	if _, err := again.Login(ctx, "123456"); !errors.Is(err, auth.ErrLocked) {
		t.Fatalf("lockout should persist across restart, got %v", err)
	}
	if err := again.Authenticate(ctx, token); err != nil {
		t.Fatalf("existing session should remain valid while PIN is locked: %v", err)
	}
	if err := again.Logout(ctx, token); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if err := auth.NewService(auth.NewPostgresRepository(db.pool), time.Hour).Authenticate(ctx, token); err == nil {
		t.Fatal("revoked session must not authenticate after restart")
	}
}
