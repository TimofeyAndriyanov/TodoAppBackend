package tasks_service

import (
	"context"
	"fmt"
	"uuid"
)

func (s *TasksService) DeleteTask(
	ctx context.Context,
	id uuid.UUID,
) error {
	if err := s.tasksRepository.DeleteTask(ctx, id); err != nil {
		return fmt.Errorf("delete task: %w", err)
	}

	return nil
}
