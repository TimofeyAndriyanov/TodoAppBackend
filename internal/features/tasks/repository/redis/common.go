package tasks_redis_repository

import (
	"fmt"
	"strconv"
	"uuid"
)

func taskKey(id uuid.UUID) string {
	return "task:" + id.String()
}

func tasksKey(id uuid.UUID) string {
	if id == uuid.Nil() {
		return "tasks:all"
	}
	return "tasks:" + id.String()
}

func tasksListField(limit, offset *int) string {
	var limitStr string
	var offsetStr string

	if limit == nil {
		limitStr = "nil"
	} else {
		limitStr = strconv.Itoa(*limit)
	}

	if offset == nil {
		offsetStr = "nil"
	} else {
		offsetStr = strconv.Itoa(*offset)
	}

	return fmt.Sprintf("%s:%s", limitStr, offsetStr)
}
