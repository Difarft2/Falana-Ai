package app

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/Difarft2/Falana-Ai/apps/core/internal/httpapi"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/conversation"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/memory"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/orchestration"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (a *App) handleListConversations(w http.ResponseWriter, r *http.Request) {
	includeArchived := r.URL.Query().Get("include_archived") == "true"
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := a.Deps.Conversations.List(r.Context(), includeArchived, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "conversation_list_failed", "failed to list conversations")
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"conversations": items})
}

func (a *App) handleCreateConversation(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title string `json:"title"`
	}
	if err := decodeJSON(w, r, &req); err != nil && !strings.Contains(err.Error(), "required") {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	conv, err := a.Deps.Conversations.Create(r.Context(), req.Title)
	if err != nil {
		if errors.Is(err, conversation.ErrInvalidInput) {
			writeError(w, http.StatusBadRequest, "invalid_title", "conversation title is too long")
			return
		}
		writeError(w, http.StatusInternalServerError, "conversation_create_failed", "failed to create conversation")
		return
	}
	a.audit(r.Context(), "conversation.created", "conversation", conv.ID, nil)
	httpapi.WriteJSON(w, http.StatusCreated, conv)
}

func (a *App) handleGetConversation(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	conv, err := a.Deps.Conversations.Get(r.Context(), id)
	if err != nil {
		writeConversationError(w, err)
		return
	}
	messages, err := a.Deps.Conversations.Messages(r.Context(), id, 200)
	if err != nil {
		writeConversationError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"conversation": conv, "messages": messages})
}

func (a *App) handleRenameConversation(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title string `json:"title"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	conv, err := a.Deps.Conversations.Rename(r.Context(), chi.URLParam(r, "id"), req.Title)
	if err != nil {
		if errors.Is(err, conversation.ErrInvalidInput) {
			writeError(w, http.StatusBadRequest, "invalid_title", "invalid conversation title")
			return
		}
		writeConversationError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, conv)
}

func (a *App) handleArchiveConversation(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := a.Deps.Conversations.Archive(r.Context(), id); err != nil {
		writeConversationError(w, err)
		return
	}
	a.audit(r.Context(), "conversation.archived", "conversation", id, nil)
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"archived": true})
}

func (a *App) handleDeleteConversation(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := a.Deps.Conversations.Delete(r.Context(), id); err != nil {
		writeConversationError(w, err)
		return
	}
	a.audit(r.Context(), "conversation.deleted", "conversation", id, nil)
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

func writeConversationError(w http.ResponseWriter, err error) {
	if errors.Is(err, conversation.ErrNotFound) {
		writeError(w, http.StatusNotFound, "conversation_not_found", "conversation not found")
		return
	}
	if errors.Is(err, conversation.ErrInvalidMessage) || errors.Is(err, conversation.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, "invalid_input", "invalid conversation input")
		return
	}
	writeError(w, http.StatusInternalServerError, "conversation_error", "conversation operation failed")
}

func (a *App) handleSendMessage(w http.ResponseWriter, r *http.Request) {
	convID := chi.URLParam(r, "id")
	var req struct {
		Content string `json:"content"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if strings.TrimSpace(req.Content) == "" {
		writeError(w, http.StatusBadRequest, "invalid_message", "message content is required")
		return
	}
	ctx := r.Context()
	if _, err := a.Deps.Conversations.Get(ctx, convID); err != nil {
		writeConversationError(w, err)
		return
	}
	userMsg, err := a.Deps.Conversations.AddMessage(ctx, convID, conversation.RoleUser, req.Content, nil, nil)
	if err != nil {
		writeConversationError(w, err)
		return
	}
	if a.Deps.Behavior != nil {
		_ = a.Deps.Behavior.RecordInteraction(ctx, convID)
	}

	// Build conversation context (excluding current user message, sent separately).
	history, err := a.Deps.Conversations.Messages(ctx, convID, 20)
	if err != nil {
		writeConversationError(w, err)
		return
	}
	runtimeMessages := make([]orchestration.RuntimeMessage, 0, len(history))
	for i, m := range history {
		if i == len(history)-1 && m.ID == userMsg.ID {
			continue
		}
		if m.Role != conversation.RoleUser && m.Role != conversation.RoleAssistant {
			continue
		}
		runtimeMessages = append(runtimeMessages, orchestration.RuntimeMessage{Role: m.Role, Content: m.Content})
	}

	// Retrieve relevant long-term memories (never the full history).
	memories := make([]orchestration.RuntimeMemory, 0)
	if a.Deps.Memory != nil {
		results, memErr := a.Deps.Memory.Search(ctx, memory.SearchOptions{
			Query: req.Content, Limit: 5, Now: a.now(),
		})
		if memErr == nil {
			for _, m := range results {
				memories = append(memories, orchestration.RuntimeMemory{
					ID: m.ID, Content: m.Content, Category: m.Category, Confidence: m.Confidence,
				})
			}
		} else {
			a.Deps.Logger.Warn("memory retrieval failed", "error", memErr)
		}
	}

	personalityPayload := map[string]any{}
	if a.Deps.Personality != nil {
		effective, perErr := a.Deps.Personality.Resolve(ctx)
		if perErr != nil {
			writeError(w, http.StatusInternalServerError, "personality_error", "failed to resolve personality")
			return
		}
		personalityPayload = map[string]any{
			"fixed_core": effective.FixedCore,
			"adaptive":   effective.Adaptive,
			"version":    effective.Version,
		}
	}
	behaviorPayload := map[string]any{}
	if a.Deps.Behavior != nil {
		profile, bErr := a.Deps.Behavior.ActiveProfile(ctx)
		if bErr == nil {
			continuity, _ := a.Deps.Behavior.Continuity(ctx)
			behaviorPayload = map[string]any{
				"profile_name": profile.Name, "profile_version": profile.Version,
				"settings": profile.Settings, "quiet_hours": profile.QuietHours,
				"cooldown_seconds":      profile.CooldownSeconds,
				"max_proactive_per_day": profile.MaxProactivePerDay,
				"continuity":            continuity,
			}
		}
	}

	routing, err := a.Deps.Orchestration.BuildRouting(ctx)
	if err != nil {
		a.Deps.Logger.Warn("build provider routing failed", "error", err)
	}
	providers, err := a.Deps.Orchestration.RuntimeProviders(ctx)
	if err != nil {
		a.Deps.Logger.Warn("load provider policy failed", "error", err)
	}
	convPtr := convID
	requestID := middleware.GetReqID(r.Context())
	output, chatErr := a.Deps.Orchestration.Chat(ctx, orchestration.ChatInput{
		ConversationID: &convPtr, Kind: "chat", Messages: runtimeMessages,
		UserMessage: req.Content, Personality: personalityPayload, Behavior: behaviorPayload,
		Memories: memories, RoutingPreferences: routing, Providers: providers,
		Metadata: map[string]any{"request_id": requestID},
	})
	if chatErr != nil {
		taskID := ""
		if output != nil && output.Task != nil {
			taskID = output.Task.ID
		}
		httpapi.WriteJSON(w, http.StatusBadGateway, map[string]any{
			"error":      map[string]string{"code": "ai_unavailable", "detail": "AI runtime could not produce a response"},
			"ai_task_id": taskID,
		})
		return
	}
	resp := output.Response
	content := strings.TrimSpace(resp.Content)
	if content == "" {
		writeError(w, http.StatusBadGateway, "ai_empty_response", "AI runtime returned an empty response")
		return
	}
	assistantMeta := map[string]any{
		"provider": resp.Provider, "model": resp.Model, "ai_task_id": output.Task.ID,
		"latency_ms": resp.LatencyMS, "fallbacks": resp.Fallbacks, "behavior_hint": resp.BehaviorHint,
	}
	parentID := userMsg.ID
	assistantMsg, err := a.Deps.Conversations.AddMessage(ctx, convID, conversation.RoleAssistant, content, assistantMeta, &parentID)
	if err != nil {
		writeConversationError(w, err)
		return
	}

	memoryResult := &memory.EvaluationResult{Stored: []*memory.Memory{}, Skipped: []memory.SkippedCandidate{}}
	if a.Deps.Memory != nil && len(resp.MemoryCandidates) > 0 {
		candidates := make([]memory.Candidate, 0, len(resp.MemoryCandidates))
		for _, c := range resp.MemoryCandidates {
			candidates = append(candidates, memory.Candidate{
				Content: c.Content, Category: c.Category, Confidence: c.Confidence,
				Importance: c.Importance, Sensitivity: c.Sensitivity,
				PermissionScope: c.PermissionScope, Explicit: c.Explicit, Reason: c.Reason,
			})
		}
		evaluated, evalErr := a.Deps.Memory.EvaluateCandidates(ctx, candidates, memory.CandidateProvenance{
			ConversationID: convID, MessageID: userMsg.ID,
			Provider: resp.Provider, Model: resp.Model,
		})
		if evalErr != nil {
			a.Deps.Logger.Warn("memory candidate evaluation failed", "error", evalErr)
		} else {
			memoryResult = evaluated
			if len(evaluated.Stored) > 0 {
				ids := make([]string, 0, len(evaluated.Stored))
				for _, m := range evaluated.Stored {
					ids = append(ids, m.ID)
				}
				a.audit(ctx, "memory.extracted", "conversation", convID, map[string]any{"memory_ids": ids})
			}
		}
	}
	a.audit(ctx, "chat.message", "conversation", convID, map[string]any{
		"ai_task_id": output.Task.ID, "provider": resp.Provider, "model": resp.Model,
	})

	httpapi.WriteJSON(w, http.StatusCreated, map[string]any{
		"conversation_id":   convID,
		"user_message":      userMsg,
		"assistant_message": assistantMsg,
		"ai_task": map[string]any{
			"id": output.Task.ID, "status": output.Task.Status, "attempts": output.Task.Attempts,
			"provider": resp.Provider, "model": resp.Model, "latency_ms": resp.LatencyMS,
			"fallbacks": resp.Fallbacks, "behavior_hint": resp.BehaviorHint,
		},
		"memory": map[string]any{
			"stored": memoryResult.Stored, "skipped": memoryResult.Skipped,
		},
	})
}
