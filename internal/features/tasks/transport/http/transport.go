package tasks_transport_http

import (
	"context"
	"net/http"
	"uuid"

	"github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/domain"
	core_http_middleware "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/transport/http/middleware"
	core_http_server "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/transport/http/server"
)

type TasksHTTPHandler struct {
	tasksService TasksService
}

type TasksService interface {
	CreateTask(
		ctx context.Context,
		task domain.Task,
	) (domain.Task, error)

	GetTasks(
		ctx context.Context,
		userId uuid.UUID,
		limit, offset *int,
	) ([]domain.Task, error)

	GetTask(
		ctx context.Context,
		id uuid.UUID,
	) (domain.Task, error)

	DeleteTask(
		ctx context.Context,
		id uuid.UUID,
	) error

	PatchTask(
		ctx context.Context,
		id uuid.UUID,
		patch domain.TaskPatch,
	) (domain.Task, error)
}

func NewTasksHTTPHandler(
	service TasksService,
) *TasksHTTPHandler {
	return &TasksHTTPHandler{
		tasksService: service,
	}
}

func (h *TasksHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/tasks",
			Handler: h.CreateTask,
			Middleware: []core_http_middleware.Middleware{
				core_http_middleware.JsonMiddleware(),
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/tasks",
			Handler: h.GetTasks,
			Middleware: []core_http_middleware.Middleware{
				core_http_middleware.JsonMiddleware(),
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/tasks/{id}",
			Handler: h.GetTask,
			Middleware: []core_http_middleware.Middleware{
				core_http_middleware.JsonMiddleware(),
			},
		},
		{
			Method:  http.MethodDelete,
			Path:    "/tasks/{id}",
			Handler: h.DeleteTask,
			Middleware: []core_http_middleware.Middleware{
				core_http_middleware.JsonMiddleware(),
			},
		},
		{
			Method:  http.MethodPatch,
			Path:    "/tasks/{id}",
			Handler: h.PatchTask,
			Middleware: []core_http_middleware.Middleware{
				core_http_middleware.JsonMiddleware(),
			},
		},
	}
}
