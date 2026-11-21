package users_service

import (
	"context"
	"uuid"

	"github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/domain"
)

type UsersRepository interface {
	SaveUser(ctx context.Context, user domain.User) error
	GetUser(ctx context.Context, id uuid.UUID) (domain.User, error)
	UpdateUser(ctx context.Context, user domain.User) error
	DeleteUser(ctx context.Context, id uuid.UUID) error
	GetUsers(ctx context.Context, limit, offset *int) ([]domain.User, error)
}

type UsersService struct {
	usersRepository UsersRepository
}

func NewUsersService(
	usersRepository UsersRepository,
) *UsersService {
	return &UsersService{
		usersRepository: usersRepository,
	}
}
