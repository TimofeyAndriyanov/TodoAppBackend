package tasks_postgres_repository

import "time"

type TaskModel struct {
	ID           int64      `sql:"id"`
	Version      int64      `sql:"version"`
	Title        string     `sql:"title"`
	Description  *string    `sql:"description"`
	Completed    bool       `sql:"completed"`
	CreatedAt    time.Time  `sql:"created_at"`
	CompletedAt  *time.Time `sql:"completed_at"`
	AuthorUserId int64      `sql:"author_user_id"`
}
