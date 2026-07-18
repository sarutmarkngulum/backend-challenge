package services

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"backend-challenge/internal/core/apperrors"
	"backend-challenge/internal/core/domain"

	"golang.org/x/crypto/bcrypt"
)

// Test that RegisterUser hashes the password, saves the user, and returns public user data.
func TestRegisterUser_Success(t *testing.T) {
	repo := newMockUserRepository()
	service := NewUserService(repo)

	user, err := service.RegisterUser(context.Background(), RegisterUserInput{
		Name:     "Sarut Markngulaum",
		Email:    "sarutmarkngulaum@gamil.com",
		Password: "secret",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if user.ID == "" {
		t.Fatal("expected generated user id")
	}
	if user.Name != "Sarut Markngulaum" {
		t.Fatalf("expected name Sarut Markngulaum, got %q", user.Name)
	}
	if user.Email != "sarutmarkngulaum@gamil.com" {
		t.Fatalf("expected email sarutmarkngulaum@gamil.com, got %q", user.Email)
	}

	savedUser := repo.usersByEmail["sarutmarkngulaum@gamil.com"]
	if savedUser == nil {
		t.Fatal("expected user to be saved")
	}
	if savedUser.Password == "secret" {
		t.Fatal("expected password to be hashed")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(savedUser.Password), []byte("secret")); err != nil {
		t.Fatalf("expected saved password hash to match original password: %v", err)
	}
}

// Test that RegisterUser returns duplicate email errors from the repository.
func TestRegisterUser_DuplicateEmail(t *testing.T) {
	repo := newMockUserRepository()
	service := NewUserService(repo)

	_, err := service.RegisterUser(context.Background(), RegisterUserInput{
		Name:     "Sarut Markngulaum",
		Email:    "sarutmarkngulaum@gamil.com",
		Password: "secret",
	})
	if err != nil {
		t.Fatalf("expected first register no error, got %v", err)
	}

	_, err = service.RegisterUser(context.Background(), RegisterUserInput{
		Name:     "Sarut Markngulaum",
		Email:    "sarutmarkngulaum@gamil.com",
		Password: "secret",
	})
	if !errors.Is(err, apperrors.ErrEmailAlreadyExists) {
		t.Fatalf("expected ErrEmailAlreadyExists, got %v", err)
	}
}

// Test that LoginUser returns an access token when email and password are correct.
func TestLogin_Success(t *testing.T) {
	repo := newMockUserRepository()
	repo.seedUser(t, "user-1", "Sarut Markngulaum", "sarutmarkngulaum@gamil.com", "secret")

	service := NewUserService(repo)
	output, err := service.LoginUser(context.Background(), LoginUserInput{
		Email:    "sarutmarkngulaum@gamil.com",
		Password: "secret",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if output.AccessToken == "" {
		t.Fatal("expected access token")
	}
}

// Test that LoginUser rejects a valid email with the wrong password.
func TestLogin_WrongPassword(t *testing.T) {
	repo := newMockUserRepository()
	repo.seedUser(t, "user-1", "Sarut Markngulaum", "sarutmarkngulaum@gamil.com", "secret")

	service := NewUserService(repo)
	_, err := service.LoginUser(context.Background(), LoginUserInput{
		Email:    "sarutmarkngulaum@gamil.com",
		Password: "wrong-password",
	})
	if !errors.Is(err, apperrors.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

// Test that FindAll returns all users from the repository as public user data.
func TestFindAll_Success(t *testing.T) {
	repo := newMockUserRepository()
	repo.seedUser(t, "user-1", "Sarut Markngulaum", "sarutmarkngulaum@gamil.com", "secret")
	repo.seedUser(t, "user-2", "Sarut Markngulaum", "sarutmarkngulaum@gamil.com", "secret")

	service := NewUserService(repo)
	users, err := service.FindAll(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}
}

// Test that FindByID returns the matching user from the repository.
func TestFindByID_Success(t *testing.T) {
	repo := newMockUserRepository()
	repo.seedUser(t, "user-1", "Sarut Markngulaum", "sarutmarkngulaum@gamil.com", "secret")

	service := NewUserService(repo)
	user, err := service.FindByID(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if user.ID != "user-1" {
		t.Fatalf("expected id user-1, got %q", user.ID)
	}
	if user.Email != "sarutmarkngulaum@gamil.com" {
		t.Fatalf("expected email sarutmarkngulaum@gamil.com, got %q", user.Email)
	}
}

// Test that FindByID returns ErrUserNotFound when the repository has no matching user.
func TestFindByID_NotFound(t *testing.T) {
	repo := newMockUserRepository()
	service := NewUserService(repo)

	_, err := service.FindByID(context.Background(), "missing-user")
	if !errors.Is(err, apperrors.ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

// Test that UpdateByID updates name/email and returns the latest user data.
func TestUpdateByID_Success(t *testing.T) {
	repo := newMockUserRepository()
	repo.seedUser(t, "user-1", "Sarut Markngulaum", "sarutmarkngulaum@gamil.com", "secret")

	service := NewUserService(repo)
	user, err := service.UpdateByID(context.Background(), "user-1", UpdateUserInput{
		Name:  "Sarut Markngulaum Updated",
		Email: "sarutmarkngulaum.updated@gamil.com",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if user.Name != "Sarut Markngulaum Updated" {
		t.Fatalf("expected updated name, got %q", user.Name)
	}
	if user.Email != "sarutmarkngulaum.updated@gamil.com" {
		t.Fatalf("expected updated email, got %q", user.Email)
	}
}

// Test that UpdateByID returns ErrUserNotFound when the repository has no matching user.
func TestUpdateByID_NotFound(t *testing.T) {
	repo := newMockUserRepository()
	service := NewUserService(repo)

	_, err := service.UpdateByID(context.Background(), "missing-user", UpdateUserInput{
		Name: "Sarut Markngulaum Updated",
	})
	if !errors.Is(err, apperrors.ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

// Test that DeleteByID removes a user from the repository.
func TestDeleteByID_Success(t *testing.T) {
	repo := newMockUserRepository()
	repo.seedUser(t, "user-1", "Sarut Markngulaum", "sarutmarkngulaum@gamil.com", "secret")

	service := NewUserService(repo)
	err := service.DeleteByID(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if _, exists := repo.usersByID["user-1"]; exists {
		t.Fatal("expected user to be deleted")
	}
	if _, exists := repo.usersByEmail["sarutmarkngulaum@gamil.com"]; exists {
		t.Fatal("expected user email index to be deleted")
	}
}

// Test that DeleteByID returns ErrUserNotFound when the repository has no matching user.
func TestDeleteByID_NotFound(t *testing.T) {
	repo := newMockUserRepository()
	service := NewUserService(repo)

	err := service.DeleteByID(context.Background(), "missing-user")
	if !errors.Is(err, apperrors.ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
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
