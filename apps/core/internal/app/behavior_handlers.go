package app

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/Difarft2/Falana-Ai/apps/core/internal/httpapi"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/behavior"
	"github.com/go-chi/chi/v5"
)

func (a *App) handleGetBehavior(w http.ResponseWriter, r *http.Request) {
	profile, err := a.Deps.Behavior.ActiveProfile(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "behavior_error", "failed to load behavior profile")
		return
	}
	profiles, _ := a.Deps.Behavior.Profiles(r.Context())
	state, _ := a.Deps.Behavior.GetState(r.Context())
	continuity, _ := a.Deps.Behavior.Continuity(r.Context())
	triggers, _ := a.Deps.Behavior.Triggers(r.Context(), 20)
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{
		"profile": profile, "profiles": profiles, "state": state,
		"continuity": continuity, "triggers": triggers,
	})
}

func (a *App) handleUpdateBehavior(w http.ResponseWriter, r *http.Request) {
	var req behavior.UpdateInput
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	profile, err := a.Deps.Behavior.UpdateProfile(r.Context(), req)
	if err != nil {
		if errors.Is(err, behavior.ErrInvalid) {
			writeError(w, http.StatusBadRequest, "invalid_behavior", err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "behavior_update_failed", "failed to update behavior profile")
		return
	}
	a.audit(r.Context(), "behavior.updated", "behavior_profile", profile.ID, map[string]any{"version": profile.Version, "name": profile.Name})
	httpapi.WriteJSON(w, http.StatusOK, profile)
}

func (a *App) handleEvaluateTrigger(w http.ResponseWriter, r *http.Request) {
	var req behavior.EvaluateInput
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	result, err := a.Deps.Behavior.EvaluateTrigger(r.Context(), req)
	if err != nil {
		if errors.Is(err, behavior.ErrInvalid) {
			writeError(w, http.StatusBadRequest, "invalid_trigger", err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "behavior_evaluate_failed", "failed to evaluate trigger")
		return
	}
	a.audit(r.Context(), "behavior.trigger_evaluated", "proactive_trigger", triggerID(result), map[string]any{
		"trigger_type": req.TriggerType, "allowed": result.Allowed, "reason": result.Reason,
	})
	httpapi.WriteJSON(w, http.StatusOK, result)
}

func triggerID(result *behavior.EvaluateResult) string {
	if result.Trigger != nil {
		return result.Trigger.ID
	}
	return ""
}

func (a *App) handleListTriggers(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	triggers, err := a.Deps.Behavior.Triggers(r.Context(), limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "trigger_list_failed", "failed to list triggers")
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"triggers": triggers})
}

func (a *App) handleUpdateTriggerStatus(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Status string `json:"status"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	event, err := a.Deps.Behavior.UpdateTriggerStatus(r.Context(), chi.URLParam(r, "id"), req.Status)
	if err != nil {
		switch {
		case errors.Is(err, behavior.ErrNotFound):
			writeError(w, http.StatusNotFound, "trigger_not_found", "trigger not found")
		case errors.Is(err, behavior.ErrInvalid):
			writeError(w, http.StatusConflict, "invalid_transition", err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "trigger_update_failed", "failed to update trigger")
		}
		return
	}
	a.audit(r.Context(), "behavior.trigger_status", "proactive_trigger", event.ID, map[string]any{"status": event.Status})
	httpapi.WriteJSON(w, http.StatusOK, event)
}
