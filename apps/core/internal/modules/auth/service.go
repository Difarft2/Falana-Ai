// Package auth owns owner PIN credentials and session tokens.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	argon2 "golang.org/x/crypto/argon2"
)

var (
	ErrAlreadyConfigured = errors.New("owner PIN is already configured")
	ErrInvalidPIN        = errors.New("invalid PIN")
	ErrLocked            = errors.New("owner PIN is temporarily locked")
	ErrExpired           = errors.New("owner PIN has expired")
	ErrUnauthenticated   = errors.New("authentication required")
	ErrNotFound          = errors.New("not found")
	ErrInvalidPINFormat  = errors.New("PIN must be between 4 and 64 characters")
)

const (
	argonTime    = 3
	argonMemory  = 64 * 1024
	argonThreads = 2
	argonKeyLen  = 32
	MaxFailures  = 5
	LockDuration = 30 * time.Minute
	PINLifetime  = 365 * 24 * time.Hour
)

// Credentials is the persisted owner PIN record.
type Credentials struct {
	ID          int64
	Salt        string
	Hash        string
	MaxFailures int
	Failures    int
	LockUntil   *time.Time
	ExpiresAt   *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Session is an authenticated owner browser/API session.
type Session struct {
	ID         string
	TokenHash  string
	CreatedAt  time.Time
	ExpiresAt  time.Time
	LastUsedAt time.Time
	RevokedAt  *time.Time
}

// Repository is the persistence boundary for auth.
type Repository interface {
	GetCredentials(ctx context.Context) (*Credentials, error)
	SaveCredentials(ctx context.Context, salt, hash string, maxFailures int, expiresAt time.Time) error
	UpdateFailures(ctx context.Context, id int64, failures int, lockUntil *time.Time) error
	CreateSession(ctx context.Context, tokenHash string, expiresAt time.Time) (*Session, error)
	FindSession(ctx context.Context, tokenHash string) (*Session, error)
	TouchSession(ctx context.Context, tokenHash string, usedAt time.Time) error
	RevokeSession(ctx context.Context, tokenHash string, revokedAt time.Time) error
	DeleteExpiredSessions(ctx context.Context, now time.Time) error
}

// Service implements PIN setup, login, lockout and session validation.
type Service struct {
	repo       Repository
	sessionTTL time.Duration
	now        func() time.Time
}

// NewService builds the auth service.
func NewService(repo Repository, sessionTTL time.Duration) *Service {
	if sessionTTL <= 0 {
		sessionTTL = 24 * time.Hour
	}
	return &Service{repo: repo, sessionTTL: sessionTTL, now: time.Now}
}

// SetClock overrides the clock for tests.
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// HashPIN derives an Argon2id hash with a cryptographically random salt.
func HashPIN(pin string) (saltB64, hashB64 string, err error) {
	if n := utf8.RuneCountInString(pin); n < 4 || n > 64 {
		return "", "", ErrInvalidPINFormat
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", "", fmt.Errorf("generate PIN salt: %w", err)
	}
	derived := argon2.IDKey([]byte(pin), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return base64.StdEncoding.EncodeToString(salt), base64.StdEncoding.EncodeToString(derived), nil
}

// VerifyPIN performs a constant-time Argon2id verification.
func VerifyPIN(pin, saltB64, hashB64 string) bool {
	salt, err := base64.StdEncoding.DecodeString(saltB64)
	if err != nil || len(salt) == 0 {
		return false
	}
	expected, err := base64.StdEncoding.DecodeString(hashB64)
	if err != nil || len(expected) == 0 {
		return false
	}
	derived := argon2.IDKey([]byte(pin), salt, argonTime, argonMemory, argonThreads, uint32(len(expected)))
	return subtle.ConstantTimeCompare(derived, expected) == 1
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// Status reports whether an owner PIN has been configured.
func (s *Service) Status(ctx context.Context) (bool, error) {
	_, err := s.repo.GetCredentials(ctx)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// Setup creates the owner PIN and returns a session token.
func (s *Service) Setup(ctx context.Context, pin string) (string, error) {
	if _, err := s.repo.GetCredentials(ctx); err == nil {
		return "", ErrAlreadyConfigured
	} else if !errors.Is(err, ErrNotFound) {
		return "", err
	}

	salt, hash, err := HashPIN(pin)
	if err != nil {
		return "", err
	}
	expiresAt := s.now().Add(PINLifetime)
	if err := s.repo.SaveCredentials(ctx, salt, hash, MaxFailures, expiresAt); err != nil {
		return "", err
	}
	return s.createSession(ctx)
}

// Login verifies the PIN with persisted lockout and creates a session token.
func (s *Service) Login(ctx context.Context, pin string) (string, error) {
	creds, err := s.repo.GetCredentials(ctx)
	if errors.Is(err, ErrNotFound) {
		return "", ErrInvalidPIN
	}
	if err != nil {
		return "", err
	}

	now := s.now()
	if creds.LockUntil != nil && now.Before(*creds.LockUntil) {
		return "", ErrLocked
	}
	if creds.LockUntil != nil && !now.Before(*creds.LockUntil) {
		if err := s.repo.UpdateFailures(ctx, creds.ID, 0, nil); err != nil {
			return "", fmt.Errorf("reset expired PIN lockout: %w", err)
		}
		creds.LockUntil = nil
		creds.Failures = 0
	}
	if creds.ExpiresAt != nil && now.After(*creds.ExpiresAt) {
		return "", ErrExpired
	}

	if !VerifyPIN(pin, creds.Salt, creds.Hash) {
		failures := creds.Failures + 1
		// The repository increments failures atomically. Pass a lock deadline
		// on every failed attempt; persistence applies it only at the threshold.
		lockUntil := now.Add(LockDuration)
		if err := s.repo.UpdateFailures(ctx, creds.ID, failures, &lockUntil); err != nil {
			return "", fmt.Errorf("record failed PIN attempt: %w", err)
		}
		if failures >= creds.MaxFailures {
			return "", ErrLocked
		}
		return "", ErrInvalidPIN
	}

	if creds.Failures != 0 || creds.LockUntil != nil {
		if err := s.repo.UpdateFailures(ctx, creds.ID, 0, nil); err != nil {
			return "", err
		}
	}
	return s.createSession(ctx)
}

func (s *Service) createSession(ctx context.Context) (string, error) {
	token := base64.RawURLEncoding.EncodeToString(randomBytes(32))
	expiresAt := s.now().Add(s.sessionTTL)
	_, err := s.repo.CreateSession(ctx, hashToken(token), expiresAt)
	if err != nil {
		return "", err
	}
	_ = s.repo.DeleteExpiredSessions(ctx, s.now())
	return token, nil
}

// Authenticate validates a session token.
func (s *Service) Authenticate(ctx context.Context, token string) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return ErrUnauthenticated
	}
	tokenHash := hashToken(token)
	session, err := s.repo.FindSession(ctx, tokenHash)
	if errors.Is(err, ErrNotFound) {
		return ErrUnauthenticated
	}
	if err != nil {
		return err
	}
	now := s.now()
	if session.RevokedAt != nil || !now.Before(session.ExpiresAt) {
		return ErrUnauthenticated
	}
	_ = s.repo.TouchSession(ctx, tokenHash, now)
	return nil
}

// Logout revokes the session token. Unknown tokens are ignored.
func (s *Service) Logout(ctx context.Context, token string) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil
	}
	return s.repo.RevokeSession(ctx, hashToken(token), s.now())
}

func randomBytes(n int) []byte {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(fmt.Sprintf("auth: crypto/rand failed: %v", err))
	}
	return b
}
