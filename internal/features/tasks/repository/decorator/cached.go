package tasks_decorator_repository

import (
	tasks_redis_repository "github.com/TimofeyAndriyanov/TodoAppBackend/internal/features/tasks/repository/redis"
	tasks_service "github.com/TimofeyAndriyanov/TodoAppBackend/internal/features/tasks/service"
)

type CachedRepository struct {
	redis    tasks_redis_repository.TasksRepository
	postgres tasks_service.TasksRepository
}

func NewCachedRepository(
	redis tasks_redis_repository.TasksRepository,
	postgres tasks_service.TasksRepository,
) *CachedRepository {
	return &CachedRepository{
		redis:    redis,
		postgres: postgres,
	}
}
