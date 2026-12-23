package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	core_config "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/config"
	core_logger "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/logger"
	core_pgx_pool "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/repository/postgres/pool/pgx"
	core_goredis_pool "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/repository/redis/pool/goredis"
	core_http_middleware "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/transport/http/middleware"
	core_http_server "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/transport/http/server"
	statistics_postgres_repository "github.com/TimofeyAndriyanov/TodoAppBackend/internal/features/statistics/repository/postgres"
	statistics_service "github.com/TimofeyAndriyanov/TodoAppBackend/internal/features/statistics/service"
	statistics_transport_http "github.com/TimofeyAndriyanov/TodoAppBackend/internal/features/statistics/transport/http"
	tasks_decorator_repository "github.com/TimofeyAndriyanov/TodoAppBackend/internal/features/tasks/repository/decorator"
	tasks_postgres_repository "github.com/TimofeyAndriyanov/TodoAppBackend/internal/features/tasks/repository/postgres"
	tasks_redis_repository "github.com/TimofeyAndriyanov/TodoAppBackend/internal/features/tasks/repository/redis"
	tasks_service "github.com/TimofeyAndriyanov/TodoAppBackend/internal/features/tasks/service"
	tasks_transport_http "github.com/TimofeyAndriyanov/TodoAppBackend/internal/features/tasks/transport/http"
	users_postgres_repository "github.com/TimofeyAndriyanov/TodoAppBackend/internal/features/users/repository/postgres"
	users_service "github.com/TimofeyAndriyanov/TodoAppBackend/internal/features/users/service"
	users_transport_http "github.com/TimofeyAndriyanov/TodoAppBackend/internal/features/users/transport/http"
	"go.uber.org/zap"

	_ "github.com/TimofeyAndriyanov/TodoAppBackend/docs"
)

// @title       TodoApp
// @version     1.0.0
// @description TodoApp REST API
// @host        localhost:5050
// @BasePath    /api/v1
func main() {
	cfg := core_config.NewConfigMust()

	time.Local = cfg.TimeZone

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	logger, err := core_logger.NewLogger(
		core_logger.NewConfigMust(),
	)
	if err != nil {
		fmt.Println("failed to init application logger:", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.Debug("application time zone", zap.Any("zone", time.Local))

	logger.Debug("initiazling postgres connection pool")
	postgresPool, err := core_pgx_pool.NewPool(
		ctx,
		core_pgx_pool.NewConfigMust(),
	)

	if err != nil {
		logger.Fatal("failed to init postgres connection pool", zap.Error(err))
	}

	defer postgresPool.Close()

	logger.Debug("initiazling feature", zap.String("feature", "users"))

	usersPostgres := users_postgres_repository.NewUsersRepository(postgresPool)
	usersService := users_service.NewUsersService(usersPostgres)

	usersTransportHTTP := users_transport_http.NewUsersHTTPHandler(usersService)

	logger.Debug("initiazling feature", zap.String("feature", "tasks"))

	tasksPostgres := tasks_postgres_repository.NewTasksRepository(postgresPool)

	redisPool, err := core_goredis_pool.NewPool(
		ctx,
		core_goredis_pool.NewConfigMust(),
	)
	if err != nil {
		logger.Fatal("failed to init redis connection pool", zap.Error(err))
	}

	defer redisPool.Close()

	tasksRedis := tasks_redis_repository.NewTasksRepository(redisPool, logger)
	tasksDecorator := tasks_decorator_repository.NewCachedRepository(tasksRedis, tasksPostgres, logger)

	tasksService := tasks_service.NewTasksService(tasksDecorator)

	tasksTransportHTTP := tasks_transport_http.NewTasksHTTPHandler(tasksService)

	logger.Debug("initiazling feature", zap.String("feature", "statistics"))

	statisticsPostgres := statistics_postgres_repository.NewStatisticsRepository(postgresPool)
	statisticsService := statistics_service.NewStatisticsService(statisticsPostgres)

	statisticsTransportHTTP := statistics_transport_http.NewStatisticsHTTPHandler(statisticsService)

	logger.Debug("initiazling HTTP server")

	apiVersionRouter := core_http_server.NewAPIVersionRouter(core_http_server.ApiVersion1)
	apiVersionRouter.RegisterRouters(usersTransportHTTP.Routes()...)
	apiVersionRouter.RegisterRouters(tasksTransportHTTP.Routes()...)
	apiVersionRouter.RegisterRouters(statisticsTransportHTTP.Routes()...)

	origins := strings.Split(
		os.Getenv("CORS_ALLOWED_ORIGINS"),
		",",
	)

	httpServer := core_http_server.NewHTTPServer(
		core_http_server.NewConfigMust(),
		logger,
		core_http_middleware.CORS(origins),
		core_http_middleware.RequestID(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Trace(),
		core_http_middleware.Painc(),
	)
	httpServer.RegisterAPIRouters(apiVersionRouter)
	httpServer.RegisterSwagger()

	if err := httpServer.Run(ctx); err != nil {
		logger.Error("HTTP server run error", zap.Error(err))
	}
}
