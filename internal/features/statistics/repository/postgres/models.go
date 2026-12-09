package statistics_postgres_repository

import (
	"time"
	"uuid"

	"github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/domain"
)

type TaskModel struct {
	ID           uuid.UUID  `sql:"id"`
	Version      int64      `sql:"version"`
	Title        string     `sql:"title"`
	Description  *string    `sql:"description"`
	Completed    bool       `sql:"completed"`
	CreatedAt    time.Time  `sql:"created_at"`
	CompletedAt  *time.Time `sql:"completed_at"`
	AuthorUserId uuid.UUID  `sql:"author_user_id"`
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

func taskDomainsFromModels(tasks []TaskModel) []domain.Task {
	tasksDomains := make([]domain.Task, len(tasks))

	for i, task := range tasks {
		tasksDomains[i] = taskDomainFromModel(task)
	}

	return tasksDomains
}
