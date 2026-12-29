package app

import (
	"errors"
	"net/http"

	"github.com/Difarft2/Falana-Ai/apps/core/internal/httpapi"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/orchestration"
	"github.com/go-chi/chi/v5"
)

func (a *App) handleListProviders(w http.ResponseWriter, r *http.Request) {
	providers, err := a.Deps.Orchestration.ListProviders(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "provider_list_failed", "failed to list providers")
		return
	}
	routing, _ := a.Deps.Orchestration.BuildRouting(r.Context())
	runtimeHealth := "unreachable"
	if a.Deps.Orchestration.Health(r.Context()) == nil {
		runtimeHealth = "ok"
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{
		"providers": providers, "routing": routing, "runtime_health": runtimeHealth,
	})
}

func (a *App) handleUpsertProvider(w http.ResponseWriter, r *http.Request) {
	var req orchestration.ProviderConfig
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	provider, err := a.Deps.Orchestration.UpsertProvider(r.Context(), req)
	if err != nil {
		if errors.Is(err, orchestration.ErrInvalid) {
			writeError(w, http.StatusBadRequest, "invalid_provider", err.Error())
			return
		}
		if errors.Is(err, orchestration.ErrNotFound) {
			writeError(w, http.StatusNotFound, "provider_not_found", "provider not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "provider_save_failed", "failed to save provider")
		return
	}
	a.audit(r.Context(), "provider.upserted", "provider_config", provider.ID, map[string]any{
		"name": provider.Name, "kind": provider.Kind, "enabled": provider.Enabled,
	})
	httpapi.WriteJSON(w, http.StatusOK, provider)
}

func (a *App) handleDeleteProvider(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := a.Deps.Orchestration.DeleteProvider(r.Context(), id); err != nil {
		if errors.Is(err, orchestration.ErrNotFound) {
			writeError(w, http.StatusNotFound, "provider_not_found", "provider not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "provider_delete_failed", "failed to delete provider")
		return
	}
	a.audit(r.Context(), "provider.deleted", "provider_config", id, nil)
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

func (a *App) handleListAITasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := a.Deps.Orchestration.ListTasks(r.Context(),
		r.URL.Query().Get("conversation_id"), r.URL.Query().Get("status"), queryInt(r, "limit"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ai_task_list_failed", "failed to list AI tasks")
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"tasks": tasks})
}

func (a *App) handleGetAITask(w http.ResponseWriter, r *http.Request) {
	detail, err := a.Deps.Orchestration.GetTask(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		if errors.Is(err, orchestration.ErrNotFound) {
			writeError(w, http.StatusNotFound, "ai_task_not_found", "AI task not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "ai_task_load_failed", "failed to load AI task")
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, detail)
}
