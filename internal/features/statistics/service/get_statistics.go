package statistics_service

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/domain"
	core_errors "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/errors"
)

func (s *StatisticsService) GetStatistics(
	ctx context.Context,
	userId *uuid.UUID,
	from,
	to *time.Time,
) (domain.Statistics, error) {
	if from != nil && to != nil {
		if to.Before(*from) || to.Equal(*from) {
			return domain.Statistics{}, fmt.Errorf(
				"`to` must be after `from`: %w",
				core_errors.ErrInvalidArgument,
			)
		}
	}

	statistics, err := s.statisticsRepository.GetTasks(ctx, userId, from, to)
	if err != nil {
		return domain.Statistics{}, fmt.Errorf(
			"get tasks from repository: %w",
			err,
		)
	}

	return domain.CalcStatistics(statistics), nil
}
