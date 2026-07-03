package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/lj-soares-eng/go-api/internal/dto"
	"github.com/lj-soares-eng/go-api/internal/repository"
	"github.com/lj-soares-eng/go-api/internal/service"
)

type UserService interface {
	List(r *http.Request) ([]dto.UserResponse, error)
	GetByID(r *http.Request, id int64) (dto.UserResponse, error)
	Create(r *http.Request, req dto.CreateUserRequest) (dto.UserResponse, error)
	Update(r *http.Request, id int64, req dto.UpdateUserRequest) (dto.UserResponse, error)
	Delete(r *http.Request, id int64) error
}

type userServiceAdapter struct {
	svc *service.UserService
}

func (a *userServiceAdapter) List(r *http.Request) ([]dto.UserResponse, error) {
	return a.svc.List(r.Context())
}

func (a *userServiceAdapter) GetByID(r *http.Request, id int64) (dto.UserResponse, error) {
	return a.svc.GetByID(r.Context(), id)
}

func (a *userServiceAdapter) Create(r *http.Request, req dto.CreateUserRequest) (dto.UserResponse, error) {
	return a.svc.Create(r.Context(), req)
}

func (a *userServiceAdapter) Update(r *http.Request, id int64, req dto.UpdateUserRequest) (dto.UserResponse, error) {
	return a.svc.Update(r.Context(), id, req)
}

func (a *userServiceAdapter) Delete(r *http.Request, id int64) error {
	return a.svc.Delete(r.Context(), id)
}

func NewRouter(svc *service.UserService) http.Handler {
	return NewRouterWithService(&userServiceAdapter{svc: svc})
}

func NewRouterWithService(svc UserService) http.Handler {
	h := &UserHandler{svc: svc}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Route("/api/users", func(r chi.Router) {
		r.Get("/", h.List)
		r.Post("/", h.Create)
		r.Get("/{id}", h.GetByID)
		r.Put("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)
	})

	return r
}

type UserHandler struct {
	svc UserService
}

func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	users, err := h.svc.List(r)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list users")
		return
	}
	if users == nil {
		users = []dto.UserResponse{}
	}
	writeJSON(w, http.StatusOK, users)
}

func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	user, err := h.svc.GetByID(r, id)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	user, err := h.svc.Create(r, req)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, user)
}

func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	var req dto.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	user, err := h.svc.Update(r, id, req)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	if err := h.svc.Delete(r, id); err != nil {
		handleServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return 0, false
	}
	return id, true
}

func handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		writeError(w, http.StatusNotFound, "user not found")
	case errors.Is(err, repository.ErrDuplicateEmail):
		writeError(w, http.StatusConflict, "email already exists")
	case errors.Is(err, service.ErrValidation):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, dto.ErrorResponse{Error: message})
}
