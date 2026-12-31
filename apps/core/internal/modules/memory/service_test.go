package memory

import (
	"context"
	"errors"
	"testing"
	"time"
)

func newTestService(t *testing.T) (*Service, *MemoryRepository, *time.Time) {
	t.Helper()
	repo := NewMemoryRepository()
	svc := NewService(repo)
	now := time.Date(2026, 2, 1, 12, 0, 0, 0, time.UTC)
	svc.SetClock(func() time.Time { return now })
	return svc, repo, &now
}

func TestCreateRejectsSecretsAndRecordsRevision(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := newTestService(t)

	if _, err := svc.Create(ctx, CreateInput{Content: "my password is hunter2", Category: "fact"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected secret rejection, got %v", err)
	}
	m, err := svc.Create(ctx, CreateInput{Content: "Suka kopi tanpa gula", Category: "preference", Importance: 7})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if m.Revision != 1 || m.Provenance["source"] != "manual" {
		t.Fatalf("unexpected memory: %+v", m)
	}
	newContent := "Suka kopi hitam tanpa gula"
	updated, err := svc.Update(ctx, m.ID, UpdateInput{Content: &newContent, Reason: "refined"})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Revision != 2 {
		t.Fatalf("expected revision 2, got %d", updated.Revision)
	}
	revs, err := svc.Revisions(ctx, m.ID)
	if err != nil || len(revs) != 2 {
		t.Fatalf("expected 2 revisions, got %d err=%v", len(revs), err)
	}
	if revs[0].Content != "Suka kopi tanpa gula" || revs[1].Reason != "refined" {
		t.Fatalf("unexpected revision history: %+v", revs)
	}
}

func TestSensitiveMemoryAlwaysUsesRestrictedScope(t *testing.T) {
	ctx := context.Background()
	svc, repo, now := newTestService(t)

	created, err := svc.Create(ctx, CreateInput{
		Content: "Catatan sensitif yang diminta pemilik", Category: "fact",
		Sensitivity: "sensitive", PermissionScope: "owner_only",
	})
	if err != nil {
		t.Fatalf("create sensitive memory: %v", err)
	}
	if created.PermissionScope != "restricted" {
		t.Fatalf("sensitive memory scope must be restricted, got %q", created.PermissionScope)
	}

	normal, err := svc.Create(ctx, CreateInput{
		Content: "Pemilik suka teh melati hangat", Category: "preference",
	})
	if err != nil {
		t.Fatalf("create normal memory: %v", err)
	}
	sensitive := "sensitive"
	ownerOnly := "owner_only"
	updated, err := svc.Update(ctx, normal.ID, UpdateInput{
		Sensitivity: &sensitive, PermissionScope: &ownerOnly,
	})
	if err != nil {
		t.Fatalf("update sensitive memory: %v", err)
	}
	if updated.PermissionScope != "restricted" {
		t.Fatalf("update must not downgrade sensitive scope, got %q", updated.PermissionScope)
	}

	// Simulate a legacy row with an inconsistent scope to verify retrieval
	// remains safe even before that row is edited.
	legacy := &Memory{
		ID: "legacy-sensitive", Content: "Catatan sensitif lama", Category: "fact",
		Sensitivity: "sensitive", PermissionScope: "owner_only", Status: "active",
		Importance: 5, Confidence: 1, UpdatedAt: *now,
	}
	if err := repo.Create(ctx, legacy, Revision{MemoryID: legacy.ID, Revision: 1}); err != nil {
		t.Fatalf("insert legacy fixture: %v", err)
	}
	found, err := svc.Search(ctx, SearchOptions{Query: "sensitif", Limit: 10, Now: *now})
	if err != nil {
		t.Fatalf("normal search: %v", err)
	}
	for _, item := range found {
		if item.ID == created.ID || item.ID == updated.ID || item.ID == legacy.ID {
			t.Fatalf("sensitive memory leaked into normal retrieval: %+v", item)
		}
	}
}

func TestEvaluateCandidatesPolicy(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := newTestService(t)

	candidates := []Candidate{
		{Content: "Nama panggilan saya Raka", Category: "fact", Confidence: 0.95, Explicit: true},
		{Content: "Hari ini hujan deras di Bandung", Category: "other", Confidence: 0.4, Explicit: false},
		{Content: "Token API saya abcdef123", Category: "fact", Confidence: 0.99, Explicit: true},
		{Content: "Nama panggilan saya Raka", Category: "fact", Confidence: 0.95, Explicit: true},
		{Content: "Suka musik lo-fi saat kerja", Category: "preference", Confidence: 0.9, Explicit: false},
		{Content: "Punya kucing bernama Mochi", Category: "fact", Confidence: 0.9, Explicit: false},
		{Content: "Tinggal di Jakarta Selatan", Category: "fact", Confidence: 0.9, Explicit: false},
		{Content: "Target tidur jam 10 malam", Category: "goal", Confidence: 0.9, Explicit: false},
	}
	res, err := svc.EvaluateCandidates(ctx, candidates, CandidateProvenance{
		ConversationID: "c1", MessageID: "m1", Provider: "echo", Model: "echo-1",
	})
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if len(res.Stored) != 3 {
		t.Fatalf("expected 3 stored (turn limit), got %d: %+v", len(res.Stored), res.Stored)
	}
	if len(res.Skipped) != 5 {
		t.Fatalf("expected 5 skipped, got %d", len(res.Skipped))
	}
	reasons := map[string]int{}
	for _, s := range res.Skipped {
		reasons[s.Reason]++
	}
	if reasons["secret_detected"] != 1 || reasons["not_durable_enough"] != 1 || reasons["duplicate"] != 1 || reasons["turn_limit"] != 2 {
		t.Fatalf("unexpected skip reasons: %v", reasons)
	}
	if res.Stored[0].Provenance["source"] != "ai_extraction" {
		t.Fatalf("expected extraction provenance, got %+v", res.Stored[0].Provenance)
	}
	if res.Stored[0].SourceConversationID == nil || *res.Stored[0].SourceConversationID != "c1" {
		t.Fatalf("unexpected provenance link: %+v", res.Stored[0])
	}
}

func TestSensitiveExtractionRequiresOwnerApproval(t *testing.T) {
	ctx := context.Background()
	svc, _, now := newTestService(t)

	candidates := []Candidate{
		{
			Content: "Owner rutin memeriksa kesehatan di klinik", Category: "fact",
			Confidence: 0.92, Sensitivity: "sensitive", PermissionScope: "restricted",
			Explicit: false, Reason: "pattern_fact",
		},
		{
			Content: "Owner punya riwayat kesehatan yang perlu dipantau", Category: "fact",
			Confidence: 0.95, Sensitivity: "sensitive", PermissionScope: "restricted",
			Explicit: false, Reason: "pattern_fact",
		},
	}
	res, err := svc.EvaluateCandidates(ctx, candidates, CandidateProvenance{
		ConversationID: "c1", MessageID: "m1", Provider: "echo", Model: "echo-1",
	})
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if len(res.Stored) != 2 {
		t.Fatalf("expected 2 pending memories, got %+v", res)
	}
	for _, m := range res.Stored {
		if m.Status != "pending" || m.PermissionScope != "restricted" {
			t.Fatalf("expected pending restricted memory, got %+v", m)
		}
	}
	found, err := svc.Search(ctx, SearchOptions{Query: "kesehatan", Limit: 5, Now: *now})
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 0 {
		t.Fatalf("pending memory must not be retrievable, got %+v", found)
	}
	approved, err := svc.Approve(ctx, res.Stored[0].ID, "owner")
	if err != nil || approved.Status != "active" || approved.Revision != 2 {
		t.Fatalf("approve: %+v err=%v", approved, err)
	}
	found, err = svc.Search(ctx, SearchOptions{
		Query: "kesehatan", Limit: 5, Now: *now, IncludeRestricted: true,
	})
	if err != nil || len(found) != 1 || found[0].ID != approved.ID {
		t.Fatalf("approved memory should be retrievable with restricted scope: %+v err=%v", found, err)
	}
	rejected, err := svc.Reject(ctx, res.Stored[1].ID, "owner", "not needed")
	if err != nil || rejected.Status != "deleted" {
		t.Fatalf("reject: %+v err=%v", rejected, err)
	}
	if _, err := svc.Approve(ctx, rejected.ID, "owner"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected non-pending approval rejection, got %v", err)
	}
	dupe, err := svc.EvaluateCandidates(ctx, candidates[:1], CandidateProvenance{ConversationID: "c1"})
	if err != nil {
		t.Fatalf("evaluate duplicate: %v", err)
	}
	if len(dupe.Stored) != 0 || len(dupe.Skipped) != 1 || dupe.Skipped[0].Reason != "duplicate" {
		t.Fatalf("expected pending duplicate to be skipped, got %+v", dupe)
	}
}

func TestDeletedMemoryIsHiddenFromRetrievalAndKeepsHistory(t *testing.T) {
	ctx := context.Background()
	svc, _, now := newTestService(t)
	m, err := svc.Create(ctx, CreateInput{Content: "Suka teh hangat sore", Category: "preference"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	deleted := "deleted"
	if _, err := svc.Update(ctx, m.ID, UpdateInput{Status: &deleted, Reason: "owner deleted"}); err != nil {
		t.Fatalf("delete: %v", err)
	}
	found, err := svc.Search(ctx, SearchOptions{Query: "teh hangat", Limit: 5, Now: *now, IncludeRestricted: true})
	if err != nil || len(found) != 0 {
		t.Fatalf("deleted memory must not be retrievable, got %+v err=%v", found, err)
	}
	revs, err := svc.Revisions(ctx, m.ID)
	if err != nil || len(revs) != 2 {
		t.Fatalf("expected delete revision history preserved, got %+v err=%v", revs, err)
	}
	active, err := svc.List(ctx, ListFilter{Status: "active"})
	if err != nil || len(active) != 0 {
		t.Fatalf("deleted memory must not appear in active list, got %+v err=%v", active, err)
	}
}

func TestSearchRelevanceAndExpiry(t *testing.T) {
	ctx := context.Background()
	svc, _, now := newTestService(t)

	if _, err := svc.Create(ctx, CreateInput{Content: "Suka kopi tubruk pagi hari", Category: "preference", Importance: 8}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, CreateInput{Content: "Belajar bahasa Jepang setiap minggu", Category: "goal", Importance: 5}); err != nil {
		t.Fatal(err)
	}
	expired := now.Add(-time.Hour)
	if _, err := svc.Create(ctx, CreateInput{Content: "Kopi musiman sudah lewat", Category: "preference", ExpiresAt: &expired}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, CreateInput{Content: "Kopi rahasia medis", Category: "fact", Sensitivity: "sensitive"}); err != nil {
		t.Fatal(err)
	}
	results, err := svc.Search(ctx, SearchOptions{Query: "kopi", Limit: 5, Now: *now})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(results) != 1 || results[0].Content != "Suka kopi tubruk pagi hari" {
		t.Fatalf("unexpected search results: %+v", results)
	}
	if results[0].AccessCount != 1 {
		t.Fatalf("expected access count 1, got %d", results[0].AccessCount)
	}
	restricted, err := svc.Search(ctx, SearchOptions{Query: "rahasia medis", Limit: 5, Now: *now, IncludeRestricted: true})
	if err != nil {
		t.Fatalf("search restricted: %v", err)
	}
	if len(restricted) != 1 { // expired excluded, active restricted included
		t.Fatalf("expected 1 restricted result, got %d: %+v", len(restricted), restricted)
	}
	archived, err := svc.ArchiveExpired(ctx)
	if err != nil || archived != 1 {
		t.Fatalf("archive expired: count=%d err=%v", archived, err)
	}
}

func TestRelationsAndDuplicate(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := newTestService(t)
	a, _ := svc.Create(ctx, CreateInput{Content: "Suka kopi tubruk", Category: "preference"})
	b, _ := svc.Create(ctx, CreateInput{Content: "Tidak suka kopi instan", Category: "preference"})
	rel, err := svc.AddRelation(ctx, a.ID, b.ID, "contradicts")
	if err != nil {
		t.Fatalf("add relation: %v", err)
	}
	if rel.RelationType != "contradicts" {
		t.Fatalf("unexpected relation: %+v", rel)
	}
	if _, err := svc.AddRelation(ctx, a.ID, b.ID, "contradicts"); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}
	if _, err := svc.AddRelation(ctx, a.ID, a.ID, "related_to"); !errors.Is(err, ErrInvalidType) {
		t.Fatalf("expected self-relation rejection, got %v", err)
	}
	rels, err := svc.Relations(ctx, b.ID)
	if err != nil || len(rels) != 1 {
		t.Fatalf("expected 1 relation from target side, got %d err=%v", len(rels), err)
	}
}

func TestExplicitSensitiveExtractionRemainsActiveButRestricted(t *testing.T) {
	ctx := context.Background()
	svc, _, now := newTestService(t)
	res, err := svc.EvaluateCandidates(ctx, []Candidate{{
		Content: "Owner punya riwayat asma sejak kecil", Category: "fact",
		Confidence: 0.95, Sensitivity: "sensitive", PermissionScope: "restricted",
		Explicit: true, Reason: "explicit_remember",
	}}, CandidateProvenance{ConversationID: "c1"})
	if err != nil || len(res.Stored) != 1 {
		t.Fatalf("explicit sensitive candidate should be stored: %+v err=%v", res, err)
	}
	m := res.Stored[0]
	if m.Status != "active" || m.PermissionScope != "restricted" {
		t.Fatalf("explicit sensitive memory should be active/restricted, got %+v", m)
	}
	hidden, err := svc.Search(ctx, SearchOptions{Query: "asma", Limit: 5, Now: *now})
	if err != nil || len(hidden) != 0 {
		t.Fatalf("restricted memory must be hidden from normal retrieval: %+v err=%v", hidden, err)
	}
	visible, err := svc.Search(ctx, SearchOptions{Query: "asma", Limit: 5, Now: *now, IncludeRestricted: true})
	if err != nil || len(visible) != 1 || visible[0].ID != m.ID {
		t.Fatalf("restricted memory should be retrievable with include_restricted: %+v err=%v", visible, err)
	}
}

func TestDurableCategoriesContextAndDuplicateUpdateConflict(t *testing.T) {
	ctx := context.Background()
	svc, _, now := newTestService(t)
	res, err := svc.EvaluateCandidates(ctx, []Candidate{
		{Content: "Owner ingin belajar bahasa Jepang tahun ini", Category: "goal", Confidence: 0.9, Explicit: false, Reason: "pattern_goal"},
		{Content: "Owner tidak suka makanan pedas", Category: "boundary", Confidence: 0.92, Explicit: false, Reason: "pattern_dislike"},
		{Content: "Owner biasanya jogging setiap pagi", Category: "routine", Confidence: 0.92, Explicit: false, Reason: "pattern_routine"},
		{Content: "Owner suka kopi tubruk", Category: "preference", Confidence: 0.9, Explicit: false, Reason: "pattern_preference"},
	}, CandidateProvenance{ConversationID: "c1", MessageID: "m1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Stored) != 3 || len(res.Skipped) != 1 || res.Skipped[0].Reason != "not_durable_enough" {
		t.Fatalf("expected goal/boundary/preference stored and routine skipped, got stored=%d skipped=%+v", len(res.Stored), res.Skipped)
	}
	preference, err := svc.Search(ctx, SearchOptions{
		Query: "kopi", Categories: []string{"preference"}, Limit: 5, Now: *now,
	})
	if err != nil || len(preference) != 1 {
		t.Fatalf("category-filtered contextual retrieval failed: %+v err=%v", preference, err)
	}
	goal, err := svc.Search(ctx, SearchOptions{Query: "Jepang", Limit: 5, Now: *now})
	if err != nil || len(goal) != 1 || goal[0].Content != "Owner ingin belajar bahasa Jepang tahun ini" {
		t.Fatalf("goal retrieval failed: %+v err=%v", goal, err)
	}

	first, err := svc.Create(ctx, CreateInput{Content: "Suka teh hijau hangat", Category: "preference"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.Create(ctx, CreateInput{Content: "Suka teh hitam hangat", Category: "preference"})
	if err != nil {
		t.Fatal(err)
	}
	dup := "  suka teh hijau hangat  "
	if _, err := svc.Update(ctx, second.ID, UpdateInput{Content: &dup}); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("updating to duplicate content should return ErrDuplicate, got %v", err)
	}
	unchanged, err := svc.Get(ctx, second.ID)
	if err != nil || unchanged.Revision != 1 || unchanged.Content != "Suka teh hitam hangat" {
		t.Fatalf("failed duplicate update must not mutate memory: %+v err=%v", unchanged, err)
	}
	// Soft deletion frees the content for a future memory while preserving history.
	deleted := "deleted"
	if _, err := svc.Update(ctx, first.ID, UpdateInput{Status: &deleted}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, CreateInput{Content: "Suka teh hijau hangat", Category: "preference"}); err != nil {
		t.Fatalf("recreating soft-deleted content should be allowed: %v", err)
	}
	revs, err := svc.Revisions(ctx, first.ID)
	if err != nil || len(revs) != 2 {
		t.Fatalf("soft-deleted memory history must remain intact: %+v err=%v", revs, err)
	}
}

func TestMemoryPersistsAcrossServiceRestartWithSharedRepository(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepository()
	svc := NewService(repo)
	created, err := svc.Create(ctx, CreateInput{Content: "Owner suka kopi tubruk", Category: "preference"})
	if err != nil {
		t.Fatal(err)
	}
	restarted := NewService(repo)
	loaded, err := restarted.Get(ctx, created.ID)
	if err != nil || loaded.Content != created.Content {
		t.Fatalf("memory should survive service restart: %+v err=%v", loaded, err)
	}
	revs, err := restarted.Revisions(ctx, created.ID)
	if err != nil || len(revs) != 1 {
		t.Fatalf("revision should survive service restart: %+v err=%v", revs, err)
	}
}
