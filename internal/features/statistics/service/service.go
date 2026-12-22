package statistics_service

import (
	"context"
	"time"
	"uuid"

	"github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/domain"
)

type StatisticsRepository interface {
	GetTasks(
		ctx context.Context,
		userId *uuid.UUID,
		from,
		to *time.Time,
	) ([]domain.Task, error)
}

type StatisticsService struct {
	statisticsRepository StatisticsRepository
}

func NewStatisticsService(
	statisticsRepository StatisticsRepository,
) *StatisticsService {
	return &StatisticsService{
		statisticsRepository: statisticsRepository,
	}
}
