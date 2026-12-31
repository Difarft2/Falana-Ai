package auth

import (
	"context"
	"sync"
	"time"

	"github.com/Difarft2/Falana-Ai/apps/core/internal/idgen"
)

// MemoryRepository is an in-memory auth repository for unit/integration tests.
type MemoryRepository struct {
	mu          sync.Mutex
	credentials *Credentials
	sessions    map[string]*Session
}

// NewMemoryRepository constructs an empty in-memory auth repository.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{sessions: make(map[string]*Session)}
}

func (r *MemoryRepository) GetCredentials(context.Context) (*Credentials, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.credentials == nil {
		return nil, ErrNotFound
	}
	clone := *r.credentials
	return &clone, nil
}

func (r *MemoryRepository) SaveCredentials(_ context.Context, salt, hash string, maxFailures int, expiresAt time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.credentials != nil {
		return ErrAlreadyConfigured
	}
	now := time.Now().UTC()
	r.credentials = &Credentials{
		ID:          1,
		Salt:        salt,
		Hash:        hash,
		MaxFailures: maxFailures,
		ExpiresAt:   &expiresAt,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	return nil
}

func (r *MemoryRepository) UpdateFailures(_ context.Context, _ int64, failures int, lockUntil *time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.credentials == nil {
		return ErrNotFound
	}
	if failures == 0 {
		r.credentials.Failures = 0
		r.credentials.LockUntil = nil
	} else {
		r.credentials.Failures++
		if r.credentials.Failures >= r.credentials.MaxFailures {
			r.credentials.LockUntil = lockUntil
		} else {
			r.credentials.LockUntil = nil
		}
	}
	r.credentials.UpdatedAt = time.Now().UTC()
	return nil
}

func (r *MemoryRepository) CreateSession(_ context.Context, tokenHash string, expiresAt time.Time) (*Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().UTC()
	s := &Session{ID: idgen.NewUUID(), TokenHash: tokenHash, CreatedAt: now, ExpiresAt: expiresAt, LastUsedAt: now}
	r.sessions[tokenHash] = s
	clone := *s
	return &clone, nil
}

func (r *MemoryRepository) FindSession(_ context.Context, tokenHash string) (*Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.sessions[tokenHash]
	if !ok {
		return nil, ErrNotFound
	}
	clone := *s
	return &clone, nil
}

func (r *MemoryRepository) TouchSession(_ context.Context, tokenHash string, usedAt time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if s, ok := r.sessions[tokenHash]; ok {
		s.LastUsedAt = usedAt
	}
	return nil
}

func (r *MemoryRepository) RevokeSession(_ context.Context, tokenHash string, revokedAt time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if s, ok := r.sessions[tokenHash]; ok {
		t := revokedAt
		s.RevokedAt = &t
	}
	return nil
}

func (r *MemoryRepository) DeleteExpiredSessions(_ context.Context, now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for key, s := range r.sessions {
		if !now.Before(s.ExpiresAt) || s.RevokedAt != nil {
			delete(r.sessions, key)
		}
	}
	return nil
}
