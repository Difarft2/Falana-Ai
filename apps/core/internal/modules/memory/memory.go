package memory

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"
)

// MemoryRepository is an in-memory memory repository for tests.
type MemoryRepository struct {
	mu        sync.Mutex
	memories  map[string]*Memory
	revisions map[string][]Revision
	relations []Relation
}

// NewMemoryRepository constructs an empty in-memory memory repository.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		memories:  make(map[string]*Memory),
		revisions: make(map[string][]Revision),
	}
}

func cloneMemory(m *Memory) *Memory {
	out := *m
	if m.Provenance != nil {
		out.Provenance = make(map[string]any, len(m.Provenance))
		for k, v := range m.Provenance {
			out.Provenance[k] = v
		}
	}
	if m.ExpiresAt != nil {
		t := *m.ExpiresAt
		out.ExpiresAt = &t
	}
	if m.LastAccessedAt != nil {
		t := *m.LastAccessedAt
		out.LastAccessedAt = &t
	}
	return &out
}

func (r *MemoryRepository) Create(_ context.Context, m *Memory, rev Revision) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if (m.Status == "active" || m.Status == "pending") && r.hasActiveDuplicate(m.Content, m.ID) {
		return ErrDuplicate
	}
	r.memories[m.ID] = cloneMemory(m)
	r.revisions[m.ID] = append(r.revisions[m.ID], rev)
	return nil
}

func (r *MemoryRepository) Get(_ context.Context, id string) (*Memory, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	m, ok := r.memories[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneMemory(m), nil
}

func (r *MemoryRepository) List(_ context.Context, filter ListFilter) ([]Memory, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Memory, 0)
	for _, m := range r.memories {
		if filter.Status != "" && filter.Status != "all" && m.Status != filter.Status {
			continue
		}
		if filter.Category != "" && m.Category != filter.Category {
			continue
		}
		out = append(out, *cloneMemory(m))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	if len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, nil
}

func (r *MemoryRepository) Update(_ context.Context, m *Memory, rev Revision) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.memories[m.ID]; !ok {
		return ErrNotFound
	}
	if (m.Status == "active" || m.Status == "pending") && r.hasActiveDuplicate(m.Content, m.ID) {
		return ErrDuplicate
	}
	r.memories[m.ID] = cloneMemory(m)
	r.revisions[m.ID] = append(r.revisions[m.ID], rev)
	return nil
}

func (r *MemoryRepository) ListRevisions(_ context.Context, memoryID string) ([]Revision, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := append([]Revision(nil), r.revisions[memoryID]...)
	return out, nil
}

func (r *MemoryRepository) AddRelation(_ context.Context, rel *Relation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.relations {
		if existing.FromMemoryID == rel.FromMemoryID && existing.ToMemoryID == rel.ToMemoryID && existing.RelationType == rel.RelationType {
			return ErrConflict
		}
	}
	r.relations = append(r.relations, *rel)
	return nil
}

func (r *MemoryRepository) ListRelations(_ context.Context, memoryID string) ([]Relation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Relation, 0)
	for _, rel := range r.relations {
		if rel.FromMemoryID == memoryID || rel.ToMemoryID == memoryID {
			out = append(out, rel)
		}
	}
	return out, nil
}

func (r *MemoryRepository) FindDuplicate(_ context.Context, content string) (*Memory, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := strings.ToLower(strings.TrimSpace(content))
	for _, m := range r.memories {
		if (m.Status == "active" || m.Status == "pending") &&
			strings.ToLower(strings.TrimSpace(m.Content)) == key {
			return cloneMemory(m), nil
		}
	}
	return nil, nil
}

func (r *MemoryRepository) ListActive(_ context.Context, includeRestricted bool, categories []string, limit int) ([]Memory, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	allowed := map[string]bool{}
	for _, c := range categories {
		allowed[c] = true
	}
	out := make([]Memory, 0)
	for _, m := range r.memories {
		if m.Status != "active" {
			continue
		}
		if !includeRestricted && m.PermissionScope == "restricted" {
			continue
		}
		if len(allowed) > 0 && !allowed[m.Category] {
			continue
		}
		out = append(out, *cloneMemory(m))
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (r *MemoryRepository) TouchAccess(_ context.Context, ids []string, now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, id := range ids {
		if m, ok := r.memories[id]; ok {
			m.AccessCount++
			t := now
			m.LastAccessedAt = &t
		}
	}
	return nil
}

func (r *MemoryRepository) ArchiveExpired(_ context.Context, now time.Time) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	count := 0
	for _, m := range r.memories {
		if m.Status == "active" && m.ExpiresAt != nil && !now.Before(*m.ExpiresAt) {
			m.Status = "archived"
			m.UpdatedAt = now
			count++
		}
	}
	return count, nil
}

func (r *MemoryRepository) hasActiveDuplicate(content, excludeID string) bool {
	key := strings.ToLower(strings.TrimSpace(content))
	for id, existing := range r.memories {
		if id == excludeID || (existing.Status != "active" && existing.Status != "pending") {
			continue
		}
		if strings.ToLower(strings.TrimSpace(existing.Content)) == key {
			return true
		}
	}
	return false
}
