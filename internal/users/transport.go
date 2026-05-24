package users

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
	routeUsers  = "/api/v1/users"
	routeUserID = "/api/v1/users/{id}"

	codeDuplicateUser = "duplicate_user"
	codeInvalidUser   = "invalid_user"
	codeUserNotFound  = "user_not_found"

	messageDuplicateUser           = "username or email already exists"
	messageInvalidJSON             = "request body must be valid JSON"
	messageRepositoryNotConfigured = "user repository is not configured"
	messageUserNotFound            = "user was not found"
)

func NewHandler(usecase UseCase) *Handler {
	return &Handler{usecase: usecase}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET "+routeUsers, h.listUsers)
	mux.HandleFunc("POST "+routeUsers, h.createUser)
	mux.HandleFunc("GET "+routeUserID, h.getUser)
	mux.HandleFunc("PUT "+routeUserID, h.updateUser)
	mux.HandleFunc("DELETE "+routeUserID, h.deleteUser)
}

func (h *Handler) listUsers(w http.ResponseWriter, r *http.Request) {
	if h.usecase == nil {
		response.Error(w, http.StatusInternalServerError, response.CodeRepositoryNotConfigured, messageRepositoryNotConfigured)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	users, err := h.usecase.ListUsers(ctx)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, response.CodeDatabaseError, "could not list users")
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{"data": users})
}

func (h *Handler) getUser(w http.ResponseWriter, r *http.Request) {
	if h.usecase == nil {
		response.Error(w, http.StatusInternalServerError, response.CodeRepositoryNotConfigured, messageRepositoryNotConfigured)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	user, err := h.usecase.GetUser(ctx, r.PathValue("id"))
	if errors.Is(err, ErrNotFound) {
		response.Error(w, http.StatusNotFound, codeUserNotFound, messageUserNotFound)
		return
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, response.CodeDatabaseError, "could not get user")
		return
	}

	response.JSON(w, http.StatusOK, user)
}

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {
	if h.usecase == nil {
		response.Error(w, http.StatusInternalServerError, response.CodeRepositoryNotConfigured, messageRepositoryNotConfigured)
		return
	}

	var req WriteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, response.CodeInvalidJSON, messageInvalidJSON)
		return
	}
	if err := validateWrite(req, true); err != nil {
		response.Error(w, http.StatusBadRequest, codeInvalidUser, err.Error())
		return
	}

	actor, ok := auth.RequireActor(w, r)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	user, err := h.usecase.CreateUser(ctx, req, actor.UserID)
	if errors.Is(err, ErrDuplicate) {
		response.Error(w, http.StatusConflict, codeDuplicateUser, messageDuplicateUser)
		return
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, response.CodeDatabaseError, "could not create user")
		return
	}

	response.JSON(w, http.StatusCreated, user)
}

func (h *Handler) updateUser(w http.ResponseWriter, r *http.Request) {
	if h.usecase == nil {
		response.Error(w, http.StatusInternalServerError, response.CodeRepositoryNotConfigured, messageRepositoryNotConfigured)
		return
	}

	var req WriteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, response.CodeInvalidJSON, messageInvalidJSON)
		return
	}
	if err := validateWrite(req, false); err != nil {
		response.Error(w, http.StatusBadRequest, codeInvalidUser, err.Error())
		return
	}

	actor, ok := auth.RequireActor(w, r)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	user, err := h.usecase.UpdateUser(ctx, r.PathValue("id"), req, actor.UserID)
	if errors.Is(err, ErrNotFound) {
		response.Error(w, http.StatusNotFound, codeUserNotFound, messageUserNotFound)
		return
	}
	if errors.Is(err, ErrDuplicate) {
		response.Error(w, http.StatusConflict, codeDuplicateUser, messageDuplicateUser)
		return
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, response.CodeDatabaseError, "could not update user")
		return
	}

	response.JSON(w, http.StatusOK, user)
}

func (h *Handler) deleteUser(w http.ResponseWriter, r *http.Request) {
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

	if err := h.usecase.DeleteUser(ctx, r.PathValue("id"), actor.UserID); errors.Is(err, ErrNotFound) {
		response.Error(w, http.StatusNotFound, codeUserNotFound, messageUserNotFound)
		return
	} else if err != nil {
		response.Error(w, http.StatusInternalServerError, response.CodeDatabaseError, "could not delete user")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func validateWrite(req WriteRequest, requirePassword bool) error {
	req.Normalize()
	switch {
	case req.FirstName == "":
		return errors.New("first_name is required")
	case req.LastName == "":
		return errors.New("last_name is required")
	case req.Username == "":
		return errors.New("username is required")
	case req.Email == "":
		return errors.New("email is required")
	case req.PhoneNumber == "":
		return errors.New("phone_number is required")
	case req.RoleName == "":
		return errors.New("role_name is required")
	case req.Status != "active" && req.Status != "inactive" && req.Status != "locked":
		return errors.New("status must be active, inactive, or locked")
	case requirePassword && req.Password == "":
		return errors.New("password is required")
	case req.Password != "" && len(req.Password) < 8:
		return errors.New("password must be at least 8 characters")
	}
	return nil
}
