package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lj-soares-eng/go-api/internal/dto"
	"github.com/lj-soares-eng/go-api/internal/repository"
)

type mockHandlerService struct {
	users map[int64]dto.UserResponse
	next  int64
}

func newMockHandlerService() *mockHandlerService {
	return &mockHandlerService{users: make(map[int64]dto.UserResponse), next: 1}
}

func (m *mockHandlerService) List(_ *http.Request) ([]dto.UserResponse, error) {
	out := make([]dto.UserResponse, 0, len(m.users))
	for _, u := range m.users {
		out = append(out, u)
	}
	return out, nil
}

func (m *mockHandlerService) GetByID(_ *http.Request, id int64) (dto.UserResponse, error) {
	u, ok := m.users[id]
	if !ok {
		return dto.UserResponse{}, repository.ErrNotFound
	}
	return u, nil
}

func (m *mockHandlerService) Create(_ *http.Request, req dto.CreateUserRequest) (dto.UserResponse, error) {
	if req.Name == "" {
		return dto.UserResponse{}, errors.New("validation error: name is required")
	}
	u := dto.UserResponse{
		ID:           m.next,
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: "$2a$10$hash",
		Role:         "USER",
		CreatedAt:    time.Now().UTC(),
	}
	m.next++
	m.users[u.ID] = u
	return u, nil
}

func (m *mockHandlerService) Update(_ *http.Request, id int64, req dto.UpdateUserRequest) (dto.UserResponse, error) {
	u, ok := m.users[id]
	if !ok {
		return dto.UserResponse{}, repository.ErrNotFound
	}
	if req.Name != nil {
		u.Name = *req.Name
	}
	m.users[id] = u
	return u, nil
}

func (m *mockHandlerService) Delete(_ *http.Request, id int64) error {
	if _, ok := m.users[id]; !ok {
		return repository.ErrNotFound
	}
	delete(m.users, id)
	return nil
}

func TestHealthEndpoint(t *testing.T) {
	router := NewRouterWithService(newMockHandlerService())

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "ok")
}

func TestUserHandler_CRUD(t *testing.T) {
	router := NewRouterWithService(newMockHandlerService())

	body := map[string]string{
		"name":     "Jane Doe",
		"email":    "jane@example.com",
		"password": "secure-password",
		"role":     "USER",
	}
	payload, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/users", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusCreated, rec.Code)

	var created dto.UserResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
	assert.Equal(t, "Jane Doe", created.Name)
	assert.NotContains(t, rec.Body.String(), `"password"`)

	req = httptest.NewRequest(http.MethodGet, "/api/users/"+itoa(created.ID), nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	req = httptest.NewRequest(http.MethodGet, "/api/users", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	req = httptest.NewRequest(http.MethodDelete, "/api/users/"+itoa(created.ID), nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusNoContent, rec.Code)
}

func itoa(n int64) string {
	return jsonNumber(n)
}

func jsonNumber(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}
