package tasks_redis_repository

import (
	core_redis_pool "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/repository/redis/pool"
	tasks_service "github.com/TimofeyAndriyanov/TodoAppBackend/internal/features/tasks/service"
)

type CachedRepository struct {
	pool           core_redis_pool.Pool
	mainRepository tasks_service.TasksRepository
}

func NewCachedRepository(
	pool core_redis_pool.Pool,
	mainRepository tasks_service.TasksRepository,
) *CachedRepository {
	return &CachedRepository{
		pool:           pool,
		mainRepository: mainRepository,
	}
}
