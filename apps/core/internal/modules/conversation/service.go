// Package conversation owns conversation and message lifecycle persistence.
package conversation

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrNotFound       = errors.New("conversation not found")
	ErrInvalidInput   = errors.New("invalid conversation input")
	ErrInvalidMessage = errors.New("invalid message input")
)

const (
	RoleUser      = "user"
	RoleAssistant = "assistant"
	RoleSystem    = "system"
)

// Conversation is a persistent chat thread. Conversation history is NOT long-term memory.
type Conversation struct {
	ID           string    `json:"id"`
	Title        string    `json:"title"`
	Status       string    `json:"status"`
	MessageCount int       `json:"message_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Message is a single turn in a conversation.
type Message struct {
	ID              string         `json:"id"`
	ConversationID  string         `json:"conversation_id"`
	Role            string         `json:"role"`
	Content         string         `json:"content"`
	Metadata        map[string]any `json:"metadata,omitempty"`
	ParentMessageID *string        `json:"parent_message_id,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
}

// Repository is the persistence boundary for conversations.
type Repository interface {
	Create(ctx context.Context, title string) (*Conversation, error)
	Get(ctx context.Context, id string) (*Conversation, error)
	List(ctx context.Context, includeArchived bool, limit int) ([]Conversation, error)
	UpdateTitle(ctx context.Context, id, title string) (*Conversation, error)
	Archive(ctx context.Context, id string) error
	Delete(ctx context.Context, id string) error
	AddMessage(ctx context.Context, conversationID, role, content string, metadata map[string]any, parentID *string) (*Message, error)
	ListMessages(ctx context.Context, conversationID string, limit int) ([]Message, error)
}

// Service applies validation and lifecycle rules for conversations.
type Service struct {
	repo Repository
}

// NewService constructs a conversation service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func validateTitle(title string) (string, error) {
	title = strings.TrimSpace(title)
	if utf8.RuneCountInString(title) > 200 {
		return "", ErrInvalidInput
	}
	if title == "" {
		title = "Percakapan baru"
	}
	return title, nil
}

// Create starts a new conversation.
func (s *Service) Create(ctx context.Context, title string) (*Conversation, error) {
	clean, err := validateTitle(title)
	if err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, clean)
}

// Get returns one non-deleted conversation.
func (s *Service) Get(ctx context.Context, id string) (*Conversation, error) {
	if strings.TrimSpace(id) == "" {
		return nil, ErrNotFound
	}
	return s.repo.Get(ctx, id)
}

// List returns conversations, newest first.
func (s *Service) List(ctx context.Context, includeArchived bool, limit int) ([]Conversation, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	return s.repo.List(ctx, includeArchived, limit)
}

// Rename updates a conversation title.
func (s *Service) Rename(ctx context.Context, id, title string) (*Conversation, error) {
	clean, err := validateTitle(title)
	if err != nil {
		return nil, err
	}
	return s.repo.UpdateTitle(ctx, id, clean)
}

// Archive hides a conversation without deleting its history.
func (s *Service) Archive(ctx context.Context, id string) error {
	return s.repo.Archive(ctx, id)
}

// Delete marks a conversation deleted.
func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

// AddMessage validates and appends a message.
func (s *Service) AddMessage(ctx context.Context, conversationID, role, content string, metadata map[string]any, parentID *string) (*Message, error) {
	switch role {
	case RoleUser, RoleAssistant, RoleSystem:
	default:
		return nil, ErrInvalidMessage
	}
	if strings.TrimSpace(content) == "" || utf8.RuneCountInString(content) > 32000 {
		return nil, ErrInvalidMessage
	}
	if _, err := s.repo.Get(ctx, conversationID); err != nil {
		return nil, err
	}
	return s.repo.AddMessage(ctx, conversationID, role, content, metadata, parentID)
}

// Messages returns recent messages in chronological order.
func (s *Service) Messages(ctx context.Context, conversationID string, limit int) ([]Message, error) {
	if _, err := s.repo.Get(ctx, conversationID); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 200 {
		limit = 40
	}
	return s.repo.ListMessages(ctx, conversationID, limit)
}
