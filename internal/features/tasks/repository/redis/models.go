package tasks_redis_repository

import (
	"time"
	"uuid"

	"github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/domain"
)

type TaskModel struct {
	ID           uuid.UUID  `json:"id"`
	Version      int64      `json:"version"`
	Title        string     `json:"title"`
	Description  *string    `json:"description"`
	Completed    bool       `json:"completed"`
	CreatedAt    time.Time  `json:"created_at"`
	CompletedAt  *time.Time `json:"completed_at"`
	AuthorUserId uuid.UUID  `json:"author_user_id"`
}

func taskDomainFromModel(task TaskModel) domain.Task {
	return domain.NewTask(
		task.ID,
		task.Version,
		task.Title,
		task.Description,
		task.Completed,
		task.CreatedAt,
		task.CompletedAt,
		task.AuthorUserId,
	)
}

func taskModelFromDomain(task domain.Task) TaskModel {
	return TaskModel{
		ID:           task.ID,
		Version:      task.Version,
		Title:        task.Title,
		Description:  task.Description,
		Completed:    task.Completed,
		CreatedAt:    task.CreatedAt,
		CompletedAt:  task.CompletedAt,
		AuthorUserId: task.AuthorUserId,
	}
}

func taskModelsFromDomains(tasks []domain.Task) []TaskModel {
	tasksModels := make([]TaskModel, len(tasks))

	for i, task := range tasks {
		tasksModels[i] = taskModelFromDomain(task)
	}

	return tasksModels
}

func taskDomainsFromModels(tasks []TaskModel) []domain.Task {
	tasksDomains := make([]domain.Task, len(tasks))

	for i, task := range tasks {
		tasksDomains[i] = taskDomainFromModel(task)
	}

	return tasksDomains
}
