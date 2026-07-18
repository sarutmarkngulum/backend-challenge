package grpc

import (
	"context"
	"strconv"
	"testing"
	"time"

	"backend-challenge/internal/adapters/handler/grpc/pb"
	"backend-challenge/internal/core/apperrors"
	"backend-challenge/internal/core/domain"
	"backend-challenge/internal/core/services"

	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Test that CreateUser maps a valid gRPC request to the service and returns user data.
func TestUserServer_CreateUser_Success(t *testing.T) {
	repo := newMockUserRepository()
	server := NewUserServer(services.NewUserService(repo))

	response, err := server.CreateUser(context.Background(), &userpb.CreateUserRequest{
		Name:     "Sarut Markngulaum",
		Email:    "sarutmarkngulaum@gamil.com",
		Password: "mysecretpassword",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if response.GetId() == "" {
		t.Fatal("expected generated user id")
	}
	if response.GetName() != "Sarut Markngulaum" {
		t.Fatalf("expected name Sarut Markngulaum, got %q", response.GetName())
	}
	if response.GetEmail() != "sarutmarkngulaum@gamil.com" {
		t.Fatalf("expected email sarutmarkngulaum@gamil.com, got %q", response.GetEmail())
	}
	if response.GetCreatedAt() == nil {
		t.Fatal("expected created_at timestamp")
	}
}

// Test that CreateUser returns InvalidArgument when required request data is invalid.
func TestUserServer_CreateUser_InvalidEmail(t *testing.T) {
	repo := newMockUserRepository()
	server := NewUserServer(services.NewUserService(repo))

	_, err := server.CreateUser(context.Background(), &userpb.CreateUserRequest{
		Name:     "Sarut Markngulaum",
		Email:    "invalid-email",
		Password: "mysecretpassword",
	})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected InvalidArgument, got %v", err)
	}
}

// Test that GetUser returns the matching user as a gRPC response.
func TestUserServer_GetUser_Success(t *testing.T) {
	repo := newMockUserRepository()
	repo.seedUser(t, "user-1", "Sarut Markngulaum", "sarutmarkngulaum@gamil.com", "mysecretpassword")
	server := NewUserServer(services.NewUserService(repo))

	response, err := server.GetUser(context.Background(), &userpb.GetUserRequest{
		Id: "user-1",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if response.GetId() != "user-1" {
		t.Fatalf("expected id user-1, got %q", response.GetId())
	}
	if response.GetEmail() != "sarutmarkngulaum@gamil.com" {
		t.Fatalf("expected email sarutmarkngulaum@gamil.com, got %q", response.GetEmail())
	}
}

// Test that GetUser converts missing users to a NotFound gRPC status.
func TestUserServer_GetUser_NotFound(t *testing.T) {
	repo := newMockUserRepository()
	server := NewUserServer(services.NewUserService(repo))

	_, err := server.GetUser(context.Background(), &userpb.GetUserRequest{
		Id: "missing-user",
	})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("expected NotFound, got %v", err)
	}
}

type mockUserRepository struct {
	usersByID    map[string]*domain.User
	usersByEmail map[string]*domain.User
	nextID       int
}

func newMockUserRepository() *mockUserRepository {
	return &mockUserRepository{
		usersByID:    make(map[string]*domain.User),
		usersByEmail: make(map[string]*domain.User),
		nextID:       1,
	}
}

func (r *mockUserRepository) seedUser(t *testing.T, id, name, email, password string) {
	t.Helper()

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	user := &domain.User{
		ID:        id,
		Name:      name,
		Email:     email,
		Password:  string(hashedPassword),
		CreatedAt: time.Now(),
	}
	r.usersByID[id] = user
	r.usersByEmail[email] = user
}

func (r *mockUserRepository) Save(ctx context.Context, user *domain.User) error {
	if _, exists := r.usersByEmail[user.Email]; exists {
		return apperrors.ErrEmailAlreadyExists
	}

	user.ID = "user-" + strconv.Itoa(r.nextID)
	r.nextID++
	savedUser := *user
	r.usersByID[user.ID] = &savedUser
	r.usersByEmail[user.Email] = &savedUser

	return nil
}

func (r *mockUserRepository) GetUser(ctx context.Context) ([]*domain.User, error) {
	users := make([]*domain.User, 0, len(r.usersByID))
	for _, user := range r.usersByID {
		users = append(users, user)
	}

	return users, nil
}

func (r *mockUserRepository) GetUserById(ctx context.Context, id string) (*domain.User, error) {
	user, ok := r.usersByID[id]
	if !ok {
		return nil, apperrors.ErrUserNotFound
	}

	return user, nil
}

func (r *mockUserRepository) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	user, ok := r.usersByEmail[email]
	if !ok {
		return nil, apperrors.ErrUserNotFound
	}

	return user, nil
}

func (r *mockUserRepository) UpdateUser(ctx context.Context, user *domain.User) error {
	existingUser, ok := r.usersByID[user.ID]
	if !ok {
		return apperrors.ErrUserNotFound
	}

	if user.Name != "" {
		existingUser.Name = user.Name
	}
	if user.Email != "" {
		delete(r.usersByEmail, existingUser.Email)
		existingUser.Email = user.Email
		r.usersByEmail[user.Email] = existingUser
	}

	return nil
}

func (r *mockUserRepository) DeleteUser(ctx context.Context, id string) error {
	user, ok := r.usersByID[id]
	if !ok {
		return apperrors.ErrUserNotFound
	}

	delete(r.usersByID, id)
	delete(r.usersByEmail, user.Email)

	return nil
}

func (r *mockUserRepository) CountUsers(ctx context.Context) (int64, error) {
	return int64(len(r.usersByID)), nil
}
