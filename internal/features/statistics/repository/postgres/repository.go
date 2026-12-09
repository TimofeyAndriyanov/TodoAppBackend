package statistics_postgres_repository

import (
	core_postgres_pool "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/repository/postgres/pool"
	statistics_service "github.com/TimofeyAndriyanov/TodoAppBackend/internal/features/statistics/service"
)

type statisticsRepository struct {
	pool core_postgres_pool.Pool
}

func NewStatisticsRepository(
	pool core_postgres_pool.Pool,
) statistics_service.StatisticsRepository {
	return &statisticsRepository{
		pool: pool,
	}
}
