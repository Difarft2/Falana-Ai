package personality

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/Difarft2/Falana-Ai/apps/core/internal/idgen"
)

// MemoryRepository is an in-memory personality repository for tests.
type MemoryRepository struct {
	mu       sync.Mutex
	profiles []*Profile
	now      func() time.Time
}

// NewMemoryRepository creates a memory repo seeded with the default profile.
func NewMemoryRepository() *MemoryRepository {
	now := time.Now().UTC()
	return &MemoryRepository{profiles: []*Profile{NewDefaultProfile(now)}, now: time.Now}
}

func (r *MemoryRepository) GetActive(context.Context) (*Profile, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := len(r.profiles) - 1; i >= 0; i-- {
		if r.profiles[i].Active {
			out := *r.profiles[i]
			return &out, nil
		}
	}
	return nil, ErrNotFound
}

func (r *MemoryRepository) ListVersions(context.Context) ([]Profile, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Profile, 0, len(r.profiles))
	for _, p := range r.profiles {
		out = append(out, *p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version > out[j].Version })
	return out, nil
}

func (r *MemoryRepository) CreateVersion(_ context.Context, adaptive AdaptiveProfile, createdBy string) (*Profile, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	maxVersion := 0
	for _, p := range r.profiles {
		p.Active = false
		if p.Version > maxVersion {
			maxVersion = p.Version
		}
	}
	p := &Profile{
		ID: idgen.NewUUID(), Version: maxVersion + 1, Adaptive: adaptive, Active: true,
		CreatedBy: createdBy, CreatedAt: r.now().UTC(),
	}
	r.profiles = append(r.profiles, p)
	out := *p
	return &out, nil
}

func (r *MemoryRepository) Activate(_ context.Context, version int) (*Profile, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var target *Profile
	for _, p := range r.profiles {
		if p.Version == version {
			target = p
		}
	}
	if target == nil {
		return nil, ErrNotFound
	}
	for _, p := range r.profiles {
		p.Active = p.Version == version
	}
	out := *target
	return &out, nil
}
