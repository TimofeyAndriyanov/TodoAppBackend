package tasks_service

import (
	"context"
	"uuid"

	"github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/domain"
)

type TasksRepository interface {
	CreateTask(
		ctx context.Context,
		task domain.Task,
	) (domain.Task, error)

	GetTasks(
		ctx context.Context,
		userId *uuid.UUID,
		limit, offset *int,
	) ([]domain.Task, error)

	GetTask(
		ctx context.Context,
		id uuid.UUID,
	) (domain.Task, error)

	DeleteTask(
		ctx context.Context,
		id uuid.UUID,
	) error

	PatchTask(
		ctx context.Context,
		id uuid.UUID,
		task domain.Task,
	) (domain.Task, error)
}

type TasksService struct {
	tasksRepository TasksRepository
}

func NewTasksService(
	tasksRepository TasksRepository,
) *TasksService {
	return &TasksService{
		tasksRepository: tasksRepository,
	}
}
