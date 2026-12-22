package tasks_redis_repository

import (
	"context"
	"encoding/json"
	"errors"
	"uuid"

	"github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/domain"
	core_logger "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/logger"
	core_redis_pool "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/repository/redis/pool"
	"go.uber.org/zap"
)

type TasksRepository interface {
	GetTaskFromCache(
		ctx context.Context,
		id uuid.UUID,
	) (domain.Task, bool)

	GetTasksFromCache(
		ctx context.Context,
		limit, offset *int,
		userID uuid.UUID,
	) ([]domain.Task, bool)

	CacheTask(
		ctx context.Context,
		task domain.Task,
	)

	CacheTasks(
		ctx context.Context,
		limit, offset *int,
		userID uuid.UUID,
		tasks []domain.Task,
	)

	InvalidateTasks(
		ctx context.Context,
		userID, taskID uuid.UUID,
	)
}

type repository struct {
	pool   core_redis_pool.Pool
	logger *core_logger.Logger
}

func NewTasksRepository(
	pool core_redis_pool.Pool,
	logger *core_logger.Logger,
) TasksRepository {
	return &repository{
		pool:   pool,
		logger: logger,
	}
}

func (r *repository) GetTaskFromCache(
	ctx context.Context,
	id uuid.UUID,
) (domain.Task, bool) {
	value, err := r.pool.Get(ctx, taskKey(id)).Bytes()
	if errors.Is(err, core_redis_pool.NotFound) {
		return domain.Task{}, false
	}
	if err != nil {
		r.logger.Warn("failed to get task", zap.Error(err))
		return domain.Task{}, false
	}

	var model TaskModel

	if err := json.Unmarshal(value, &model); err != nil {
		r.logger.Warn("failed to unmarshal task", zap.Error(err))
		return domain.Task{}, false
	}

	return taskDomainFromModel(model), true
}

func (r *repository) GetTasksFromCache(
	ctx context.Context,
	limit, offset *int,
	userID uuid.UUID,
) ([]domain.Task, bool) {
	key := tasksKey(userID)
	field := tasksListField(limit, offset)

	value, err := r.pool.HGet(ctx, key, field).Bytes()
	if errors.Is(err, core_redis_pool.NotFound) {
		return []domain.Task{}, false
	}
	if err != nil {
		r.logger.Warn("failed to get tasks", zap.Error(err))
		return []domain.Task{}, false
	}

	var tasksModels []TaskModel

	if err := json.Unmarshal(value, &tasksModels); err != nil {
		r.logger.Warn("failed to unmarshal cached tasks", zap.Error(err))
		return []domain.Task{}, false
	}

	return taskDomainsFromModels(tasksModels), true
}

func (r *repository) CacheTask(
	ctx context.Context,
	task domain.Task,
) {
	model := taskModelFromDomain(task)
	bytes, err := json.Marshal(model)
	if err != nil {
		r.logger.Warn("failed to marshal task", zap.Error(err))
		return
	}

	if err := r.pool.Set(
		ctx,
		taskKey(task.ID),
		bytes,
		r.pool.TTL(),
	).Err(); err != nil {
		r.logger.Warn("failed to cache task", zap.Error(err))
	}
}

func (r *repository) CacheTasks(
	ctx context.Context,
	limit, offset *int,
	userID uuid.UUID,
	tasks []domain.Task,
) {
	models := taskModelsFromDomains(tasks)
	bytes, err := json.Marshal(models)
	if err != nil {
		r.logger.Warn("failed to marshal tasks", zap.Error(err))
		return
	}

	key := tasksKey(userID)
	field := tasksListField(limit, offset)

	if err := r.pool.HSet(
		ctx,
		key,
		field,
		bytes,
	).Err(); err != nil {
		r.logger.Warn("failed to cache tasks", zap.Error(err))
	}
}

func (r *repository) InvalidateTasks(
	ctx context.Context,
	userID, taskID uuid.UUID,
) {
	keys := []string{tasksKey(uuid.Nil()), tasksKey(userID)}
	if taskID != uuid.Nil() {
		keys = append(keys, taskKey(taskID))
	}

	if err := r.pool.Del(ctx, keys...).Err(); err != nil {
		r.logger.Warn("failed to delete task from cache", zap.Error(err))
	}
}
