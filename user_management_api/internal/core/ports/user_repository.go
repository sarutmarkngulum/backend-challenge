package ports

import (
	"backend-challenge/internal/core/domain"
	"context"
)

type UserRepository interface {
	Save(ctx context.Context, user *domain.User) error
	GetUser(ctx context.Context) ([]*domain.User, error)
	GetUserById(ctx context.Context, id string) (*domain.User, error)
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	UpdateUser(ctx context.Context, user *domain.User) error
	DeleteUser(ctx context.Context, id string) error
	CountUsers(ctx context.Context) (int64, error)
}
