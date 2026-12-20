package tasks_redis_repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"uuid"

	"github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/domain"
	core_errors "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/errors"
	core_redis_pool "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/repository/redis/pool"
)

type TasksRepository interface {
	GetTaskFromCache(
		ctx context.Context,
		id uuid.UUID,
	) (domain.Task, error)

	GetTasksFromCache(
		ctx context.Context,
		limit, offset *int,
		userID uuid.UUID,
	) ([]domain.Task, error)

	CacheTask(
		ctx context.Context,
		task domain.Task,
	) error

	InvalidateTasks(
		ctx context.Context,
		userID, taskID uuid.UUID,
	) error
}

type repository struct {
	pool core_redis_pool.Pool
}

func NewTasksRepository(pool core_redis_pool.Pool) TasksRepository {
	return &repository{
		pool: pool,
	}
}

func (r *repository) GetTaskFromCache(
	ctx context.Context,
	id uuid.UUID,
) (domain.Task, error) {
	value, err := r.pool.Get(ctx, taskKey(id)).Result()
	if err != nil {
		if errors.Is(err, core_redis_pool.NotFound) {
			return domain.Task{}, fmt.Errorf(
				"task not found in cache: %w",
				core_errors.ErrNotFound,
			)
		}

		return domain.Task{}, fmt.Errorf(
			"failed to get task from cache: %w",
			err,
		)
	}

	var model TaskModel

	if err := json.Unmarshal([]byte(value), &model); err != nil {
		return domain.Task{}, fmt.Errorf(
			"failed to unmarshal task: %w",
			err,
		)
	}

	return taskDomainFromModel(model), nil
}

func (r *repository) GetTasksFromCache(
	ctx context.Context,
	limit, offset *int,
	userID uuid.UUID,
) ([]domain.Task, error) {
	key := taskKey(userID)
	field := tasksListField(limit, offset)

	value, err := r.pool.HGet(ctx, key, field).Result()
	if err != nil {
		return []domain.Task{}, fmt.Errorf(
			"failed to get tasks from cache: %w",
			err,
		)
	}

	var tasksModels []TaskModel

	if err := json.Unmarshal([]byte(value), &tasksModels); err != nil {
		return []domain.Task{}, fmt.Errorf(
			"failed to unmarshal cached tasks: %w",
			err,
		)
	}

	return taskDomainsFromModels(tasksModels), nil
}

func (r *repository) CacheTask(
	ctx context.Context,
	task domain.Task,
) error {
	model := taskModelFromDomain(task)
	bytes, err := json.Marshal(model)
	if err != nil {
		return fmt.Errorf("failed to marshal task: %w", err)
	}

	if err := r.pool.Set(
		ctx,
		taskKey(task.ID),
		bytes,
		r.pool.TTL(),
	).Err(); err != nil {
		return fmt.Errorf("failed to cache task: %w", err)
	}

	return nil
}

func (r *repository) InvalidateTasks(
	ctx context.Context,
	userID, taskID uuid.UUID,
) error {
	keys := []string{taskKey(uuid.Nil()), taskKey(userID)}
	if taskID != uuid.Nil() {
		keys = append(keys, taskKey(taskID))
	}

	if err := r.pool.Del(ctx, keys...).Err(); err != nil {
		return fmt.Errorf("failed to delete task from cache: %w", err)
	}

	return nil
}
