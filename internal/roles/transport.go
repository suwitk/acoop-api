package roles

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"acoop-api/internal/auth"
	"acoop-api/internal/platform/response"
)

type Handler struct {
	usecase UseCase
}

const (
	routeMenus  = "/api/v1/menus"
	routeRoles  = "/api/v1/roles"
	routeRoleID = "/api/v1/roles/{id}"

	codeDuplicateRole = "duplicate_role"
	codeInvalidRole   = "invalid_role"
	codeMenuNotFound  = "menu_not_found"
	codeRoleNotFound  = "role_not_found"

	messageDuplicateRole           = "role name already exists"
	messageInvalidJSON             = "request body must be valid JSON"
	messageMenuNotFound            = "one or more menus were not found"
	messageRepositoryNotConfigured = "role repository is not configured"
	messageRoleNotFound            = "role was not found"
)

func NewHandler(usecase UseCase) *Handler {
	return &Handler{usecase: usecase}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET "+routeMenus, h.listMenus)
	mux.HandleFunc("GET "+routeRoles, h.listRoles)
	mux.HandleFunc("POST "+routeRoles, h.createRole)
	mux.HandleFunc("GET "+routeRoleID, h.getRole)
	mux.HandleFunc("PUT "+routeRoleID, h.updateRole)
	mux.HandleFunc("DELETE "+routeRoleID, h.deleteRole)
}

func (h *Handler) listMenus(w http.ResponseWriter, r *http.Request) {
	if h.usecase == nil {
		response.Error(w, http.StatusInternalServerError, response.CodeRepositoryNotConfigured, messageRepositoryNotConfigured)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	menus, err := h.usecase.ListMenus(ctx)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, response.CodeDatabaseError, "could not list menus")
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{"data": menus})
}

func (h *Handler) listRoles(w http.ResponseWriter, r *http.Request) {
	if h.usecase == nil {
		response.Error(w, http.StatusInternalServerError, response.CodeRepositoryNotConfigured, messageRepositoryNotConfigured)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	roles, err := h.usecase.ListRoles(ctx)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, response.CodeDatabaseError, "could not list roles")
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{"data": roles})
}

func (h *Handler) getRole(w http.ResponseWriter, r *http.Request) {
	if h.usecase == nil {
		response.Error(w, http.StatusInternalServerError, response.CodeRepositoryNotConfigured, messageRepositoryNotConfigured)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	role, err := h.usecase.GetRole(ctx, r.PathValue("id"))
	if errors.Is(err, ErrNotFound) {
		response.Error(w, http.StatusNotFound, codeRoleNotFound, messageRoleNotFound)
		return
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, response.CodeDatabaseError, "could not get role")
		return
	}

	response.JSON(w, http.StatusOK, role)
}

func (h *Handler) createRole(w http.ResponseWriter, r *http.Request) {
	if h.usecase == nil {
		response.Error(w, http.StatusInternalServerError, response.CodeRepositoryNotConfigured, messageRepositoryNotConfigured)
		return
	}

	var req WriteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, response.CodeInvalidJSON, messageInvalidJSON)
		return
	}
	if err := validateWrite(req); err != nil {
		response.Error(w, http.StatusBadRequest, codeInvalidRole, err.Error())
		return
	}

	actor, ok := auth.RequireActor(w, r)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	role, err := h.usecase.CreateRole(ctx, req, actor.UserID)
	if errors.Is(err, ErrDuplicate) {
		response.Error(w, http.StatusConflict, codeDuplicateRole, messageDuplicateRole)
		return
	}
	if errors.Is(err, ErrMenuNotFound) {
		response.Error(w, http.StatusBadRequest, codeMenuNotFound, messageMenuNotFound)
		return
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, response.CodeDatabaseError, "could not create role")
		return
	}

	response.JSON(w, http.StatusCreated, role)
}

func (h *Handler) updateRole(w http.ResponseWriter, r *http.Request) {
	if h.usecase == nil {
		response.Error(w, http.StatusInternalServerError, response.CodeRepositoryNotConfigured, messageRepositoryNotConfigured)
		return
	}

	var req WriteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, response.CodeInvalidJSON, messageInvalidJSON)
		return
	}
	if err := validateWrite(req); err != nil {
		response.Error(w, http.StatusBadRequest, codeInvalidRole, err.Error())
		return
	}

	actor, ok := auth.RequireActor(w, r)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	role, err := h.usecase.UpdateRole(ctx, r.PathValue("id"), req, actor.UserID)
	if errors.Is(err, ErrNotFound) {
		response.Error(w, http.StatusNotFound, codeRoleNotFound, messageRoleNotFound)
		return
	}
	if errors.Is(err, ErrDuplicate) {
		response.Error(w, http.StatusConflict, codeDuplicateRole, messageDuplicateRole)
		return
	}
	if errors.Is(err, ErrMenuNotFound) {
		response.Error(w, http.StatusBadRequest, codeMenuNotFound, messageMenuNotFound)
		return
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, response.CodeDatabaseError, "could not update role")
		return
	}

	response.JSON(w, http.StatusOK, role)
}

func (h *Handler) deleteRole(w http.ResponseWriter, r *http.Request) {
	if h.usecase == nil {
		response.Error(w, http.StatusInternalServerError, response.CodeRepositoryNotConfigured, messageRepositoryNotConfigured)
		return
	}

	actor, ok := auth.RequireActor(w, r)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := h.usecase.DeleteRole(ctx, r.PathValue("id"), actor.UserID); errors.Is(err, ErrNotFound) {
		response.Error(w, http.StatusNotFound, codeRoleNotFound, messageRoleNotFound)
		return
	} else if err != nil {
		response.Error(w, http.StatusInternalServerError, response.CodeDatabaseError, "could not delete role")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func validateWrite(req WriteRequest) error {
	req.Normalize()
	switch {
	case req.Name == "":
		return errors.New("name is required")
	case req.Status != "active" && req.Status != "inactive":
		return errors.New("status must be active or inactive")
	}
	return nil
}
