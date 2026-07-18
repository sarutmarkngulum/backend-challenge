// internal/core/services/user.go
package services

import (
	"context"
	"time"

	"backend-challenge/internal/core/apperrors"
	"backend-challenge/internal/core/domain"
	"backend-challenge/internal/core/ports"
	"backend-challenge/internal/middleware"

	"golang.org/x/crypto/bcrypt"
)

// UserService คือตัวจัดการ Business Logic
type UserService struct {
	repo ports.UserRepository // คุยกับ Database ผ่าน Interface (Port) เท่านั้น
}

// NewUserService คือ Constructor ไว้สำหรับ Inject Dependency เข้ามา
func NewUserService(repo ports.UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

func (s *UserService) RegisterUser(ctx context.Context, input RegisterUserInput) (*UserOutput, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, apperrors.ErrHashPassword
	}

	user := &domain.User{
		Name:      input.Name,
		Email:     input.Email,
		Password:  string(hashedPassword),
		CreatedAt: time.Now(),
	}

	err = s.repo.Save(ctx, user)
	if err != nil {
		return nil, err
	}

	return &UserOutput{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}, nil
}

func (s *UserService) LoginUser(ctx context.Context, input LoginUserInput) (*LoginUserOutput, error) {
	user, err := s.repo.GetUserByEmail(ctx, input.Email)
	if err != nil {
		return nil, apperrors.ErrInvalidCredentials
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password))
	if err != nil {
		return nil, apperrors.ErrInvalidCredentials
	}

	token, err := middleware.GenerateAccessToken(user.ID)
	if err != nil {
		return nil, apperrors.ErrGenerateToken
	}

	return &LoginUserOutput{
		AccessToken: token,
	}, nil
}
func (s *UserService) FindAll(ctx context.Context) ([]*UserOutput, error) {
	users, err := s.repo.GetUser(ctx)
	if err != nil {
		return nil, err
	}

	var outputs []*UserOutput
	for _, u := range users {
		outputs = append(outputs, &UserOutput{
			ID:        u.ID,
			Name:      u.Name,
			Email:     u.Email,
			CreatedAt: u.CreatedAt,
		})
	}

	return outputs, nil
}

func (s *UserService) FindByID(ctx context.Context, id string) (*UserOutput, error) {
	user, err := s.repo.GetUserById(ctx, id)
	if err != nil {
		return nil, err
	}

	return &UserOutput{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}, nil
}

func (s *UserService) UpdateByID(ctx context.Context, id string, input UpdateUserInput) (*UserOutput, error) {
	req := &domain.User{
		ID:    id,
		Name:  input.Name,
		Email: input.Email,
	}

	err := s.repo.UpdateUser(ctx, req)
	if err != nil {
		return nil, err
	}

	user, err := s.repo.GetUserById(ctx, id)
	if err != nil {
		return nil, err
	}

	return &UserOutput{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}, nil
}

func (s *UserService) DeleteByID(ctx context.Context, id string) error {

	err := s.repo.DeleteUser(ctx, id)
	if err != nil {
		return err
	}

	return nil
}
