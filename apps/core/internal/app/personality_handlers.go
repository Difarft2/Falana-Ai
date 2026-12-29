package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/Difarft2/Falana-Ai/apps/core/internal/httpapi"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/personality"
)

func (a *App) handleGetPersonality(w http.ResponseWriter, r *http.Request) {
	effective, err := a.Deps.Personality.Resolve(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "personality_error", "failed to resolve personality")
		return
	}
	versions, err := a.Deps.Personality.ListVersions(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "personality_error", "failed to list personality versions")
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{
		"fixed_core_identity": personality.CoreIdentity(),
		"effective":           effective,
		"versions":            versions,
	})
}

func (a *App) handleListPersonalityVersions(w http.ResponseWriter, r *http.Request) {
	versions, err := a.Deps.Personality.ListVersions(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "personality_error", "failed to list personality versions")
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"versions": versions})
}

func (a *App) handleUpdatePersonality(w http.ResponseWriter, r *http.Request) {
	var raw map[string]any
	if err := decodeJSON(w, r, &raw); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if raw == nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "request body is required")
		return
	}
	adaptiveRaw := raw
	if nested, ok := raw["adaptive"]; ok {
		delete(raw, "adaptive")
		if len(raw) > 0 {
			writeError(w, http.StatusUnprocessableEntity, "immutable_core_identity", "only adaptive traits may be updated")
			return
		}
		encoded, err := json.Marshal(nested)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_request", "invalid adaptive profile")
			return
		}
		adaptiveRaw = map[string]any{}
		if err := json.Unmarshal(encoded, &adaptiveRaw); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_request", "adaptive profile must be an object")
			return
		}
	}
	profile, err := a.Deps.Personality.UpdateAdaptive(r.Context(), adaptiveRaw, "owner")
	if err != nil {
		if errors.Is(err, personality.ErrImmutable) {
			writeError(w, http.StatusUnprocessableEntity, "immutable_core_identity", err.Error())
			return
		}
		if errors.Is(err, personality.ErrInvalid) {
			writeError(w, http.StatusBadRequest, "invalid_personality", err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "personality_update_failed", "failed to update personality")
		return
	}
	a.audit(r.Context(), "personality.updated", "personality_profile", profile.ID, map[string]any{"version": profile.Version})
	httpapi.WriteJSON(w, http.StatusOK, profile)
}

func (a *App) handleActivatePersonality(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Version int `json:"version"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if req.Version <= 0 {
		writeError(w, http.StatusBadRequest, "invalid_version", "version must be positive")
		return
	}
	profile, err := a.Deps.Personality.ActivateVersion(r.Context(), req.Version)
	if err != nil {
		if errors.Is(err, personality.ErrNotFound) {
			writeError(w, http.StatusNotFound, "personality_not_found", fmt.Sprintf("personality version %d not found", req.Version))
			return
		}
		if errors.Is(err, personality.ErrInvalid) {
			writeError(w, http.StatusBadRequest, "invalid_version", "invalid personality version")
			return
		}
		writeError(w, http.StatusInternalServerError, "personality_activate_failed", "failed to activate personality version")
		return
	}
	a.audit(r.Context(), "personality.activated", "personality_profile", profile.ID, map[string]any{"version": profile.Version})
	httpapi.WriteJSON(w, http.StatusOK, profile)
}
