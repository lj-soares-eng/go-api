package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/lj-soares-eng/go-api/internal/dto"
	"github.com/lj-soares-eng/go-api/internal/model"
	"github.com/lj-soares-eng/go-api/internal/repository"
)

type mockUserStore struct {
	users map[int64]model.User
	next  int64
}

func newMockUserStore() *mockUserStore {
	return &mockUserStore{users: make(map[int64]model.User), next: 1}
}

func (m *mockUserStore) List(_ context.Context) ([]model.User, error) {
	out := make([]model.User, 0, len(m.users))
	for _, u := range m.users {
		out = append(out, u)
	}
	return out, nil
}

func (m *mockUserStore) GetByID(_ context.Context, id int64) (model.User, error) {
	u, ok := m.users[id]
	if !ok {
		return model.User{}, repository.ErrNotFound
	}
	return u, nil
}

func (m *mockUserStore) Create(_ context.Context, user model.User) (model.User, error) {
	for _, u := range m.users {
		if u.Email == user.Email {
			return model.User{}, repository.ErrDuplicateEmail
		}
	}
	user.ID = m.next
	user.CreatedAt = time.Now().UTC()
	m.next++
	m.users[user.ID] = user
	return user, nil
}

func (m *mockUserStore) Update(_ context.Context, user model.User) (model.User, error) {
	if _, ok := m.users[user.ID]; !ok {
		return model.User{}, repository.ErrNotFound
	}
	for id, u := range m.users {
		if id != user.ID && u.Email == user.Email {
			return model.User{}, repository.ErrDuplicateEmail
		}
	}
	m.users[user.ID] = user
	return user, nil
}

func (m *mockUserStore) Delete(_ context.Context, id int64) error {
	if _, ok := m.users[id]; !ok {
		return repository.ErrNotFound
	}
	delete(m.users, id)
	return nil
}

func TestUserService_CreateAndGet(t *testing.T) {
	svc := NewUserService(newMockUserStore())

	created, err := svc.Create(context.Background(), dto.CreateUserRequest{
		Name:     "Jane Doe",
		Email:    "jane@example.com",
		Password: "secure-password",
		Role:     "USER",
	})
	require.NoError(t, err)
	assert.Equal(t, "Jane Doe", created.Name)
	assert.Equal(t, "jane@example.com", created.Email)
	assert.Equal(t, "USER", created.Role)
	assert.NotEmpty(t, created.PasswordHash)

	err = bcrypt.CompareHashAndPassword([]byte(created.PasswordHash), []byte("secure-password"))
	assert.NoError(t, err)

	got, err := svc.GetByID(context.Background(), created.ID)
	require.NoError(t, err)
	assert.Equal(t, created.ID, got.ID)
}

func TestUserService_CreateValidation(t *testing.T) {
	svc := NewUserService(newMockUserStore())

	_, err := svc.Create(context.Background(), dto.CreateUserRequest{
		Name:     "",
		Email:    "bad",
		Password: "short",
	})
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrValidation)
}

func TestUserService_UpdateAndDelete(t *testing.T) {
	svc := NewUserService(newMockUserStore())

	created, err := svc.Create(context.Background(), dto.CreateUserRequest{
		Name:     "Jane Doe",
		Email:    "jane@example.com",
		Password: "secure-password",
		Role:     "USER",
	})
	require.NoError(t, err)

	newName := "Jane Smith"
	updated, err := svc.Update(context.Background(), created.ID, dto.UpdateUserRequest{
		Name: &newName,
	})
	require.NoError(t, err)
	assert.Equal(t, "Jane Smith", updated.Name)

	err = svc.Delete(context.Background(), created.ID)
	require.NoError(t, err)

	_, err = svc.GetByID(context.Background(), created.ID)
	assert.ErrorIs(t, err, repository.ErrNotFound)
}
