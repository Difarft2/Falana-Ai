package app

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/Difarft2/Falana-Ai/apps/core/internal/httpapi"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/memory"
	"github.com/go-chi/chi/v5"
)

func (a *App) handleListMemories(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := a.Deps.Memory.List(r.Context(), memory.ListFilter{
		Category: r.URL.Query().Get("category"),
		Status:   r.URL.Query().Get("status"),
		Limit:    limit,
	})
	if err != nil {
		if errors.Is(err, memory.ErrInvalid) {
			writeError(w, http.StatusBadRequest, "invalid_filter", "invalid memory filter")
			return
		}
		writeError(w, http.StatusInternalServerError, "memory_list_failed", "failed to list memories")
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"memories": items})
}

func (a *App) handleCreateMemory(w http.ResponseWriter, r *http.Request) {
	var req memory.CreateInput
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	m, err := a.Deps.Memory.Create(r.Context(), req)
	if err != nil {
		if errors.Is(err, memory.ErrInvalid) {
			writeError(w, http.StatusBadRequest, "invalid_memory", "invalid memory input or content looks like a secret")
			return
		}
		if errors.Is(err, memory.ErrDuplicate) {
			writeError(w, http.StatusConflict, "memory_duplicate", "an active or pending memory with this content already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "memory_create_failed", "failed to create memory")
		return
	}
	a.audit(r.Context(), "memory.created", "memory", m.ID, map[string]any{"category": m.Category})
	httpapi.WriteJSON(w, http.StatusCreated, m)
}

func (a *App) handleSearchMemories(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Query             string   `json:"query"`
		Categories        []string `json:"categories"`
		Limit             int      `json:"limit"`
		IncludeRestricted bool     `json:"include_restricted"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	items, err := a.Deps.Memory.Search(r.Context(), memory.SearchOptions{
		Query: req.Query, Categories: req.Categories, Limit: req.Limit,
		IncludeRestricted: req.IncludeRestricted, Now: a.now(),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "memory_search_failed", "failed to search memories")
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"memories": items})
}

func (a *App) handleGetMemory(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	m, err := a.Deps.Memory.Get(r.Context(), id)
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	revisions, err := a.Deps.Memory.Revisions(r.Context(), id)
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	relations, err := a.Deps.Memory.Relations(r.Context(), id)
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{
		"memory": m, "revisions": revisions, "relations": relations,
	})
}

func (a *App) handleUpdateMemory(w http.ResponseWriter, r *http.Request) {
	var req memory.UpdateInput
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if req.Actor == "" {
		req.Actor = "owner"
	}
	m, err := a.Deps.Memory.Update(r.Context(), chi.URLParam(r, "id"), req)
	if err != nil {
		if errors.Is(err, memory.ErrInvalid) {
			writeError(w, http.StatusBadRequest, "invalid_memory", "invalid memory update")
			return
		}
		if errors.Is(err, memory.ErrDuplicate) {
			writeError(w, http.StatusConflict, "memory_duplicate", "an active or pending memory with this content already exists")
			return
		}
		writeMemoryError(w, err)
		return
	}
	a.audit(r.Context(), "memory.updated", "memory", m.ID, map[string]any{"revision": m.Revision})
	httpapi.WriteJSON(w, http.StatusOK, m)
}

func (a *App) handleDeleteMemory(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	status := "deleted"
	m, err := a.Deps.Memory.Update(r.Context(), id, memory.UpdateInput{
		Status: &status, Reason: "owner deleted memory", Actor: "owner",
	})
	if err != nil {
		if errors.Is(err, memory.ErrInvalid) {
			writeError(w, http.StatusBadRequest, "invalid_memory", "invalid memory lifecycle update")
			return
		}
		writeMemoryError(w, err)
		return
	}
	a.audit(r.Context(), "memory.deleted", "memory", id, nil)
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": m.ID})
}

func (a *App) handleApproveMemory(w http.ResponseWriter, r *http.Request) {
	m, err := a.Deps.Memory.Approve(r.Context(), chi.URLParam(r, "id"), "owner")
	if err != nil {
		if errors.Is(err, memory.ErrInvalid) {
			writeError(w, http.StatusConflict, "memory_not_pending", "memory is not pending approval")
			return
		}
		writeMemoryError(w, err)
		return
	}
	a.audit(r.Context(), "memory.approved", "memory", m.ID, map[string]any{"revision": m.Revision})
	httpapi.WriteJSON(w, http.StatusOK, m)
}

func (a *App) handleRejectMemory(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Reason string `json:"reason"`
	}
	if r.ContentLength > 0 {
		if err := decodeJSON(w, r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
			return
		}
	}
	m, err := a.Deps.Memory.Reject(r.Context(), chi.URLParam(r, "id"), "owner", req.Reason)
	if err != nil {
		if errors.Is(err, memory.ErrInvalid) {
			writeError(w, http.StatusConflict, "memory_not_pending", "memory is not pending approval")
			return
		}
		writeMemoryError(w, err)
		return
	}
	a.audit(r.Context(), "memory.rejected", "memory", m.ID, map[string]any{"revision": m.Revision})
	httpapi.WriteJSON(w, http.StatusOK, m)
}

func (a *App) handleAddMemoryRelation(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ToMemoryID   string `json:"to_memory_id"`
		RelationType string `json:"relation_type"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	rel, err := a.Deps.Memory.AddRelation(r.Context(), chi.URLParam(r, "id"), req.ToMemoryID, req.RelationType)
	if err != nil {
		switch {
		case errors.Is(err, memory.ErrInvalidType):
			writeError(w, http.StatusBadRequest, "invalid_relation", "invalid relation type or self relation")
		case errors.Is(err, memory.ErrConflict):
			writeError(w, http.StatusConflict, "relation_exists", "memory relation already exists")
		case errors.Is(err, memory.ErrNotFound):
			writeError(w, http.StatusNotFound, "memory_not_found", "memory not found")
		default:
			writeError(w, http.StatusInternalServerError, "relation_failed", "failed to add memory relation")
		}
		return
	}
	a.audit(r.Context(), "memory.relation_added", "memory", rel.FromMemoryID, map[string]any{"to": rel.ToMemoryID, "type": rel.RelationType})
	httpapi.WriteJSON(w, http.StatusCreated, rel)
}

func writeMemoryError(w http.ResponseWriter, err error) {
	if errors.Is(err, memory.ErrNotFound) {
		writeError(w, http.StatusNotFound, "memory_not_found", "memory not found")
		return
	}
	writeError(w, http.StatusInternalServerError, "memory_error", "memory operation failed")
}
