package app

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/Difarft2/Falana-Ai/apps/core/internal/httpapi"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/behavior"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/memory"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/tasks"
	"github.com/go-chi/chi/v5"
)

func queryInt(r *http.Request, key string) int {
	v, _ := strconv.Atoi(r.URL.Query().Get(key))
	return v
}

// registerTaskHandlers binds the built-in background task handlers.
func (a *App) registerTaskHandlers() {
	if a.Deps.Tasks == nil {
		return
	}
	a.Deps.Tasks.SetAudit(func(ctx context.Context, action, resourceID string, metadata map[string]any) {
		a.audit(ctx, action, "background_task", resourceID, metadata)
	})
	a.Deps.Tasks.RegisterHandler("noop", func(_ context.Context, task *tasks.Task) (map[string]any, error) {
		return map[string]any{"ok": true, "echo": task.Payload}, nil
	})
	a.Deps.Tasks.RegisterHandler("memory_maintenance", func(ctx context.Context, _ *tasks.Task) (map[string]any, error) {
		if a.Deps.Memory == nil {
			return nil, errors.New("memory service is unavailable")
		}
		archived, err := a.Deps.Memory.ArchiveExpired(ctx)
		if err != nil {
			return nil, err
		}
		return map[string]any{"archived_expired": archived}, nil
	})
	a.Deps.Tasks.RegisterHandler("proactive_check", func(ctx context.Context, task *tasks.Task) (map[string]any, error) {
		if a.Deps.Behavior == nil {
			return nil, errors.New("behavior service is unavailable")
		}
		triggerType := "proactive_initiation"
		if raw, ok := task.Payload["trigger_type"].(string); ok && raw != "" {
			triggerType = raw
		}
		payload := map[string]any{}
		if raw, ok := task.Payload["context"].(map[string]any); ok {
			payload = raw
		}
		consent, _ := task.Payload["consent"].(bool)
		result, err := a.Deps.Behavior.EvaluateTrigger(ctx, behavior.EvaluateInput{
			TriggerType: triggerType,
			Context:     payload,
			Consent:     consent,
		})
		if err != nil {
			return nil, err
		}
		out := map[string]any{
			"trigger_type": triggerType,
			"allowed":      result.Allowed,
			"status":       result.Status,
			"reason":       result.Reason,
		}
		if result.Trigger != nil {
			out["trigger_id"] = result.Trigger.ID
		}
		return out, nil
	})
}

func (a *App) handleListTasks(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit")
	items, err := a.Deps.Tasks.List(r.Context(), tasks.Filter{
		Status: r.URL.Query().Get("status"),
		Type:   r.URL.Query().Get("type"),
		Limit:  limit,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "task_list_failed", "failed to list tasks")
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"tasks": items})
}

func (a *App) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	var req tasks.CreateInput
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	req.CreatedBy = "owner"
	task, err := a.Deps.Tasks.Create(r.Context(), req)
	if err != nil {
		if errors.Is(err, tasks.ErrInvalid) {
			writeError(w, http.StatusBadRequest, "invalid_task", err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "task_create_failed", "failed to create task")
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, task)
}

func (a *App) handleGetTask(w http.ResponseWriter, r *http.Request) {
	detail, err := a.Deps.Tasks.Get(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeTaskError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, detail)
}

func (a *App) handleCancelTask(w http.ResponseWriter, r *http.Request) {
	task, err := a.Deps.Tasks.Cancel(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeTaskError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, task)
}

func (a *App) handleRetryTask(w http.ResponseWriter, r *http.Request) {
	task, err := a.Deps.Tasks.Retry(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeTaskError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, task)
}

func writeTaskError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, tasks.ErrNotFound):
		writeError(w, http.StatusNotFound, "task_not_found", "task not found")
	case errors.Is(err, tasks.ErrInvalid):
		writeError(w, http.StatusBadRequest, "invalid_task", err.Error())
	case errors.Is(err, tasks.ErrState):
		writeError(w, http.StatusConflict, "invalid_task_state", err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "task_error", "task operation failed")
	}
}

func (a *App) handleSystemStatus(w http.ResponseWriter, r *http.Request) {
	dbStatus := "not_configured"
	if a.Deps.DatabaseCheck != nil {
		checkCtx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := a.Deps.DatabaseCheck.Ping(checkCtx); err != nil {
			dbStatus = "unavailable"
		} else {
			dbStatus = "ok"
		}
	}
	runtimeStatus := "unavailable"
	if a.Deps.Orchestration != nil && a.Deps.Orchestration.Health(r.Context()) == nil {
		runtimeStatus = "ok"
	}
	providerCount := 0
	if providers, err := a.Deps.Orchestration.ListProviders(r.Context()); err == nil {
		providerCount = len(providers)
	}
	taskCounts := map[string]int{}
	if a.Deps.Tasks != nil {
		if all, err := a.Deps.Tasks.List(r.Context(), tasks.Filter{Status: "all", Limit: 200}); err == nil {
			for _, t := range all {
				taskCounts[t.Status]++
			}
		}
	}
	memoryCount := 0
	if a.Deps.Memory != nil {
		if all, err := a.Deps.Memory.List(r.Context(), memory.ListFilter{Status: "active", Limit: 200}); err == nil {
			memoryCount = len(all)
		}
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{
		"service":         "fala-core",
		"version":         a.Deps.Version,
		"database":        dbStatus,
		"ai_runtime":      runtimeStatus,
		"providers":       providerCount,
		"task_worker":     a.Deps.TaskWorkerReady,
		"tasks":           taskCounts,
		"active_memories": memoryCount,
		"time":            a.now().UTC(),
	})
}

func (a *App) handleInternalStatus(w http.ResponseWriter, r *http.Request) {
	a.handleSystemStatus(w, r)
}

func (a *App) handleInternalCreateTask(w http.ResponseWriter, r *http.Request) {
	var req tasks.CreateInput
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if req.CreatedBy == "" {
		req.CreatedBy = "ai_runtime"
	}
	task, err := a.Deps.Tasks.Create(r.Context(), req)
	if err != nil {
		if errors.Is(err, tasks.ErrInvalid) {
			writeError(w, http.StatusBadRequest, "invalid_task", err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "task_create_failed", "failed to create task")
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, task)
}

func (a *App) handleInternalGetTask(w http.ResponseWriter, r *http.Request) {
	a.handleGetTask(w, r)
}

func (a *App) handleInternalCancelTask(w http.ResponseWriter, r *http.Request) {
	a.handleCancelTask(w, r)
}

func (a *App) handleListAudit(w http.ResponseWriter, r *http.Request) {
	events, err := a.Deps.Audit.List(r.Context(), queryInt(r, "limit"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "audit_list_failed", "failed to list audit events")
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"events": events})
}
