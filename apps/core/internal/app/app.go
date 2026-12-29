// Package app wires FALA core domain modules into the HTTP API and orchestration flows.
package app

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/Difarft2/Falana-Ai/apps/core/internal/httpapi"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/audit"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/auth"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/behavior"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/conversation"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/memory"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/orchestration"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/personality"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/tasks"
	"github.com/go-chi/chi/v5"
)

const sessionCookieName = "fala_session"

// Dependencies are all services required by the application layer.
type Dependencies struct {
	Logger          *slog.Logger
	Version         string
	DatabaseCheck   httpapi.Pinger
	Auth            *auth.Service
	Conversations   *conversation.Service
	Memory          *memory.Service
	Personality     *personality.Service
	Behavior        *behavior.Service
	Orchestration   *orchestration.Service
	Tasks           *tasks.Service
	Audit           *audit.Service
	InternalToken   string
	SecureCookies   bool
	SessionTTL      time.Duration
	TaskWorkerReady bool
}

// App is the core application HTTP integration layer.
type App struct {
	Deps Dependencies
	now  func() time.Time
}

// New constructs the application layer and registers default task handlers.
func New(deps Dependencies) *App {
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}
	if deps.SessionTTL <= 0 {
		deps.SessionTTL = 24 * time.Hour
	}
	a := &App{Deps: deps, now: time.Now}
	a.registerTaskHandlers()
	return a
}

// Register mounts the application API onto the platform router.
func (a *App) Register(r chi.Router) {
	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/setup", a.handleAuthSetup)
		r.Post("/auth/login", a.handleAuthLogin)
		r.Post("/auth/logout", a.handleAuthLogout)
		r.Get("/auth/status", a.handleAuthStatus)

		r.Group(func(r chi.Router) {
			r.Use(a.requireOwner)
			r.Get("/owner/status", a.handleOwnerStatus)

			r.Get("/conversations", a.handleListConversations)
			r.Post("/conversations", a.handleCreateConversation)
			r.Get("/conversations/{id}", a.handleGetConversation)
			r.Patch("/conversations/{id}", a.handleRenameConversation)
			r.Post("/conversations/{id}/archive", a.handleArchiveConversation)
			r.Delete("/conversations/{id}", a.handleDeleteConversation)
			r.Post("/conversations/{id}/messages", a.handleSendMessage)

			r.Get("/memories", a.handleListMemories)
			r.Post("/memories", a.handleCreateMemory)
			r.Post("/memories/search", a.handleSearchMemories)
			r.Get("/memories/{id}", a.handleGetMemory)
			r.Patch("/memories/{id}", a.handleUpdateMemory)
			r.Delete("/memories/{id}", a.handleDeleteMemory)
			r.Post("/memories/{id}/approve", a.handleApproveMemory)
			r.Post("/memories/{id}/reject", a.handleRejectMemory)
			r.Post("/memories/{id}/relations", a.handleAddMemoryRelation)

			r.Get("/personality", a.handleGetPersonality)
			r.Put("/personality", a.handleUpdatePersonality)
			r.Get("/personality/versions", a.handleListPersonalityVersions)
			r.Post("/personality/activate", a.handleActivatePersonality)

			r.Get("/behavior", a.handleGetBehavior)
			r.Put("/behavior", a.handleUpdateBehavior)
			r.Post("/behavior/evaluate", a.handleEvaluateTrigger)
			r.Get("/behavior/triggers", a.handleListTriggers)
			r.Post("/behavior/triggers/{id}/status", a.handleUpdateTriggerStatus)

			r.Get("/providers", a.handleListProviders)
			r.Post("/providers", a.handleUpsertProvider)
			r.Delete("/providers/{id}", a.handleDeleteProvider)

			r.Get("/ai-tasks", a.handleListAITasks)
			r.Get("/ai-tasks/{id}", a.handleGetAITask)

			r.Get("/tasks", a.handleListTasks)
			r.Post("/tasks", a.handleCreateTask)
			r.Get("/tasks/{id}", a.handleGetTask)
			r.Post("/tasks/{id}/cancel", a.handleCancelTask)
			r.Post("/tasks/{id}/retry", a.handleRetryTask)

			r.Get("/system/status", a.handleSystemStatus)
			r.Get("/audit", a.handleListAudit)
		})
	})

	r.Route("/internal", func(r chi.Router) {
		r.Use(a.requireInternalToken)
		r.Get("/status", a.handleInternalStatus)
		r.Post("/tasks", a.handleInternalCreateTask)
		r.Get("/tasks/{id}", a.handleInternalGetTask)
		r.Post("/tasks/{id}/cancel", a.handleInternalCancelTask)
	})
}

func (a *App) audit(ctx context.Context, action, resourceType, resourceID string, metadata map[string]any) {
	if a.Deps.Audit != nil {
		a.Deps.Audit.Record(ctx, "owner", action, resourceType, resourceID, metadata)
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return errors.New("request body is required")
		}
		return errors.New("invalid JSON request body")
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain a single JSON object")
	}
	return nil
}

func writeError(w http.ResponseWriter, status int, code, detail string) {
	httpapi.WriteError(w, status, code, detail)
}

func bearerOrCookieToken(r *http.Request) string {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(header), "bearer ") {
		return strings.TrimSpace(header[7:])
	}
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		return strings.TrimSpace(cookie.Value)
	}
	return ""
}

type tokenContextKey struct{}

func tokenFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(tokenContextKey{}).(string); ok {
		return v
	}
	return ""
}

func (a *App) requireOwner(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.Deps.Auth == nil {
			writeError(w, http.StatusServiceUnavailable, "auth_unavailable", "authentication service is unavailable")
			return
		}
		token := bearerOrCookieToken(r)
		if err := a.Deps.Auth.Authenticate(r.Context(), token); err != nil {
			writeError(w, http.StatusUnauthorized, "unauthorized", "owner authentication required")
			return
		}
		ctx := context.WithValue(r.Context(), tokenContextKey{}, token)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (a *App) requireInternalToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expected := strings.TrimSpace(a.Deps.InternalToken)
		presented := strings.TrimSpace(r.Header.Get("X-Internal-Service-Token"))
		if expected == "" || presented == "" || subtle.ConstantTimeCompare([]byte(presented), []byte(expected)) != 1 {
			writeError(w, http.StatusUnauthorized, "internal_auth_required", "valid internal service token required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *App) setSessionCookie(w http.ResponseWriter, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		MaxAge:   int(time.Until(expires).Seconds()),
		HttpOnly: true,
		Secure:   a.Deps.SecureCookies,
		SameSite: http.SameSiteLaxMode,
	})
}

func (a *App) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   a.Deps.SecureCookies,
		SameSite: http.SameSiteLaxMode,
	})
}

func (a *App) handleAuthStatus(w http.ResponseWriter, r *http.Request) {
	if a.Deps.Auth == nil {
		writeError(w, http.StatusServiceUnavailable, "auth_unavailable", "authentication service is unavailable")
		return
	}
	configured, err := a.Deps.Auth.Status(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "auth_error", "failed to read authentication status")
		return
	}
	authenticated := false
	if token := bearerOrCookieToken(r); token != "" {
		authenticated = a.Deps.Auth.Authenticate(r.Context(), token) == nil
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{
		"pin_configured": configured,
		"authenticated":  authenticated,
	})
}

func (a *App) handleAuthSetup(w http.ResponseWriter, r *http.Request) {
	if a.Deps.Auth == nil {
		writeError(w, http.StatusServiceUnavailable, "auth_unavailable", "authentication service is unavailable")
		return
	}
	var req struct {
		PIN string `json:"pin"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	token, err := a.Deps.Auth.Setup(r.Context(), req.PIN)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrAlreadyConfigured):
			writeError(w, http.StatusConflict, "pin_already_configured", "owner PIN is already configured")
		case errors.Is(err, auth.ErrInvalidPINFormat):
			writeError(w, http.StatusBadRequest, "invalid_pin", "PIN must be between 4 and 64 characters")
		default:
			writeError(w, http.StatusInternalServerError, "setup_failed", "failed to set owner PIN")
		}
		return
	}
	a.setSessionCookie(w, token, a.now().Add(a.Deps.SessionTTL))
	a.audit(r.Context(), "auth.setup", "owner", "owner", nil)
	httpapi.WriteJSON(w, http.StatusCreated, map[string]any{
		"authenticated":  true,
		"pin_configured": true,
		"expires_in":     int(a.Deps.SessionTTL.Seconds()),
	})
}

func (a *App) handleAuthLogin(w http.ResponseWriter, r *http.Request) {
	if a.Deps.Auth == nil {
		writeError(w, http.StatusServiceUnavailable, "auth_unavailable", "authentication service is unavailable")
		return
	}
	var req struct {
		PIN string `json:"pin"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	token, err := a.Deps.Auth.Login(r.Context(), req.PIN)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrLocked):
			a.audit(r.Context(), "auth.login_locked", "owner", "owner", nil)
			writeError(w, http.StatusLocked, "pin_locked", "too many failed attempts; try again later")
		case errors.Is(err, auth.ErrExpired):
			a.audit(r.Context(), "auth.login_expired", "owner", "owner", nil)
			writeError(w, http.StatusUnauthorized, "pin_expired", "owner PIN has expired")
		default:
			a.audit(r.Context(), "auth.login_failed", "owner", "owner", nil)
			writeError(w, http.StatusUnauthorized, "invalid_pin", "invalid PIN")
		}
		return
	}
	a.setSessionCookie(w, token, a.now().Add(a.Deps.SessionTTL))
	a.audit(r.Context(), "auth.login", "owner", "owner", nil)
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{
		"authenticated": true,
		"expires_in":    int(a.Deps.SessionTTL.Seconds()),
	})
}

func (a *App) handleAuthLogout(w http.ResponseWriter, r *http.Request) {
	token := bearerOrCookieToken(r)
	if a.Deps.Auth != nil && token != "" {
		_ = a.Deps.Auth.Logout(r.Context(), token)
		a.audit(r.Context(), "auth.logout", "owner", "owner", nil)
	}
	a.clearSessionCookie(w)
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"authenticated": false})
}

func (a *App) handleOwnerStatus(w http.ResponseWriter, _ *http.Request) {
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"status": "owner_authenticated"})
}
