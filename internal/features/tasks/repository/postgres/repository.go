package tasks_postgres_repository

import (
	core_postgres_pool "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/repository/postgres/pool"
	tasks_service "github.com/TimofeyAndriyanov/TodoAppBackend/internal/features/tasks/service"
)

type tasksRepository struct {
	pool core_postgres_pool.Pool
}

func NewTasksRepository(
	pool core_postgres_pool.Pool,
) tasks_service.TasksRepository {
	return &tasksRepository{
		pool: pool,
	}
}
