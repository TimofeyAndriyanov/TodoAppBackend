package tasks_decorator_repository

import (
	"context"
	"fmt"
	"uuid"

	"github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/domain"
	core_logger "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/logger"
	tasks_redis_repository "github.com/TimofeyAndriyanov/TodoAppBackend/internal/features/tasks/repository/redis"
	tasks_service "github.com/TimofeyAndriyanov/TodoAppBackend/internal/features/tasks/service"
)

type CachedRepository struct {
	redis    tasks_redis_repository.TasksRepository
	postgres tasks_service.TasksRepository
	logger   *core_logger.Logger
}

func NewCachedRepository(
	redis tasks_redis_repository.TasksRepository,
	postgres tasks_service.TasksRepository,
	logger *core_logger.Logger,
) tasks_service.TasksRepository {
	return &CachedRepository{
		redis:    redis,
		postgres: postgres,
		logger:   logger,
	}
}

func (r *CachedRepository) CreateTask(
	ctx context.Context,
	task domain.Task,
) (domain.Task, error) {
	task, err := r.postgres.CreateTask(ctx, task)
	if err != nil {
		return domain.Task{}, err
	}

	r.redis.CacheTask(ctx, task)
	r.redis.InvalidateTasks(ctx, task.AuthorUserId, uuid.Nil())

	return task, nil
}

func (r *CachedRepository) GetTasks(
	ctx context.Context,
	userId *uuid.UUID,
	limit, offset *int,
) ([]domain.Task, error) {
	if tasks, ok := r.redis.GetTasksFromCache(ctx, limit, offset, userId); ok {
		return tasks, nil
	}

	tasks, err := r.postgres.GetTasks(ctx, userId, limit, offset)
	if err != nil {
		return []domain.Task{}, fmt.Errorf(
			"failed to get tasks from postgres: %w",
			err,
		)
	}

	r.redis.CacheTasks(ctx, limit, offset, userId, tasks)

	return tasks, nil
}

func (r *CachedRepository) GetTask(
	ctx context.Context,
	id uuid.UUID,
) (domain.Task, error) {
	if task, ok := r.redis.GetTaskFromCache(ctx, id); ok {
		return task, nil
	}

	task, err := r.postgres.GetTask(ctx, id)
	if err != nil {
		return domain.Task{}, fmt.Errorf(
			"failed to get task from postgres: %w",
			err,
		)
	}

	r.redis.CacheTask(ctx, task)

	return task, nil
}

func (r *CachedRepository) DeleteTask(
	ctx context.Context,
	id uuid.UUID,
) error {
	task, err := r.GetTask(ctx, id)
	if err != nil {
		return err
	}

	if err := r.postgres.DeleteTask(ctx, id); err != nil {
		return err
	}

	r.redis.InvalidateTasks(ctx, task.AuthorUserId, id)

	return nil
}

func (r *CachedRepository) PatchTask(
	ctx context.Context,
	id uuid.UUID,
	task domain.Task,
) (domain.Task, error) {
	task, err := r.postgres.PatchTask(ctx, id, task)
	if err != nil {
		return domain.Task{}, err
	}

	r.redis.CacheTask(ctx, task)
	r.redis.InvalidateTasks(ctx, task.AuthorUserId, uuid.Nil())

	return task, nil
}
