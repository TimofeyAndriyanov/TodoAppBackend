package tasks_redis_repository

import (
	"fmt"
	"uuid"
)

func taskKey(id uuid.UUID) string {
	if id == uuid.Nil() {
		return "tasks:all"
	}
	return "tasks:" + id.String()
}

func tasksListField(limit, offset *int) string {
	return fmt.Sprintf("%d:%d", limit, offset)
}
