package conversation

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/Difarft2/Falana-Ai/apps/core/internal/idgen"
)

// MemoryRepository is an in-memory conversation repository for tests.
type MemoryRepository struct {
	mu            sync.Mutex
	conversations map[string]*Conversation
	messages      map[string][]Message
}

// NewMemoryRepository constructs an empty in-memory repository.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		conversations: make(map[string]*Conversation),
		messages:      make(map[string][]Message),
	}
}

func cloneConversation(c *Conversation) *Conversation {
	out := *c
	return &out
}

func (r *MemoryRepository) Create(_ context.Context, title string) (*Conversation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().UTC()
	c := &Conversation{ID: idgen.NewUUID(), Title: title, Status: "active", CreatedAt: now, UpdatedAt: now}
	r.conversations[c.ID] = c
	return cloneConversation(c), nil
}

func (r *MemoryRepository) Get(_ context.Context, id string) (*Conversation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.conversations[id]
	if !ok || c.Status == "deleted" {
		return nil, ErrNotFound
	}
	out := cloneConversation(c)
	out.MessageCount = len(r.messages[id])
	return out, nil
}

func (r *MemoryRepository) List(_ context.Context, includeArchived bool, limit int) ([]Conversation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Conversation, 0, len(r.conversations))
	for id, c := range r.conversations {
		if c.Status == "deleted" || (!includeArchived && c.Status == "archived") {
			continue
		}
		item := *c
		item.MessageCount = len(r.messages[id])
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (r *MemoryRepository) UpdateTitle(_ context.Context, id, title string) (*Conversation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.conversations[id]
	if !ok || c.Status == "deleted" {
		return nil, ErrNotFound
	}
	c.Title = title
	c.UpdatedAt = time.Now().UTC()
	return cloneConversation(c), nil
}

func (r *MemoryRepository) Archive(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.conversations[id]
	if !ok || c.Status == "deleted" {
		return ErrNotFound
	}
	c.Status = "archived"
	c.UpdatedAt = time.Now().UTC()
	return nil
}

func (r *MemoryRepository) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.conversations[id]
	if !ok || c.Status == "deleted" {
		return ErrNotFound
	}
	c.Status = "deleted"
	c.UpdatedAt = time.Now().UTC()
	return nil
}

func (r *MemoryRepository) AddMessage(_ context.Context, conversationID, role, content string, metadata map[string]any, parentID *string) (*Message, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.conversations[conversationID]
	if !ok || c.Status == "deleted" {
		return nil, ErrNotFound
	}
	now := time.Now().UTC()
	msg := Message{
		ID:              idgen.NewUUID(),
		ConversationID:  conversationID,
		Role:            role,
		Content:         content,
		Metadata:        cloneMap(metadata),
		ParentMessageID: parentID,
		CreatedAt:       now,
	}
	r.messages[conversationID] = append(r.messages[conversationID], msg)
	c.UpdatedAt = now
	out := msg
	out.Metadata = cloneMap(msg.Metadata)
	return &out, nil
}

func (r *MemoryRepository) ListMessages(_ context.Context, conversationID string, limit int) ([]Message, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	msgs := r.messages[conversationID]
	if limit > 0 && len(msgs) > limit {
		msgs = msgs[len(msgs)-limit:]
	}
	out := make([]Message, len(msgs))
	for i, m := range msgs {
		out[i] = m
		out[i].Metadata = cloneMap(m.Metadata)
	}
	return out, nil
}

func cloneMap(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
