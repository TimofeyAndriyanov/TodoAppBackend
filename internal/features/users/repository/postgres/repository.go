package users_postgres_repository

import (
	core_postgres_pool "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/repository/postgres/pool"
	users_service "github.com/TimofeyAndriyanov/TodoAppBackend/internal/features/users/service"
)

type usersRepository struct {
	pool core_postgres_pool.Pool
}

func NewUsersRepository(
	pool core_postgres_pool.Pool,
) users_service.UsersRepository {
	return &usersRepository{
		pool: pool,
	}
}
