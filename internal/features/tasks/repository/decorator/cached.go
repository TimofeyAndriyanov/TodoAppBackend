package tasks_decorator_repository

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/domain"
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
) tasks_service.TasksRepository {
	return &CachedRepository{
		redis:    redis,
		postgres: postgres,
	}
}

func (r *CachedRepository) CreateTask(
	ctx context.Context,
	task domain.Task,
) (domain.Task, error) {
	task, err := r.postgres.CreateTask(ctx, task)
	if err != nil {
		return domain.Task{}, fmt.Errorf("", err)
	}

	if err := r.redis.CacheTask(ctx, task); err != nil {
		return task, fmt.Errorf("", err)
	}

	return task, nil
}

func (r *CachedRepository) GetTasks(
	ctx context.Context,
	userId uuid.UUID,
	limit, offset *int,
) ([]domain.Task, error) {
	panic("no implemented")
}

func (r *CachedRepository) GetTask(
	ctx context.Context,
	id uuid.UUID,
) (domain.Task, error) {
	var errs []error

	if task, err := r.redis.GetTaskFromCache(ctx, id); err == nil {
		return task, nil
	} else {
		errs = append(errs, err)
	}

	if task, err := r.postgres.GetTask(ctx, id); err == nil {
		return task, nil
	} else {
		errs = append(errs, err)
	}

	return domain.Task{}, errors.Join(errs...)
}

func (r *CachedRepository) DeleteTask(
	ctx context.Context,
	id uuid.UUID,
) error {
	if err := r.redis.InvalidateTasks(ctx, uuid.Nil(), id); err != nil {
		return err
	}

	if err := r.postgres.DeleteTask(ctx, id); err != nil {
		return err
	}

	return nil
}

func (r *CachedRepository) PatchTask(
	ctx context.Context,
	id uuid.UUID,
	task domain.Task,
) (domain.Task, error) {
	panic("no implemented")
}
