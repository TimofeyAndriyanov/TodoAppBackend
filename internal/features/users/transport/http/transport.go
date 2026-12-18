package users_transport_http

import (
	"context"
	"net/http"
	"uuid"

	"github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/domain"
	core_http_middleware "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/transport/http/middleware"
	core_http_server "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/transport/http/server"
)

type UsersHTTPHandler struct {
	usersService UserService
}

type UserService interface {
	CreateUser(
		ctx context.Context,
		user domain.User,
	) (domain.User, error)

	GetUsers(
		ctx context.Context,
		limit, offset *int,
	) ([]domain.User, error)

	GetUser(
		ctx context.Context,
		id uuid.UUID,
	) (domain.User, error)

	DeleteUser(
		ctx context.Context,
		id uuid.UUID,
	) error

	PatchUser(
		ctx context.Context,
		id uuid.UUID,
		patch domain.UserPatch,
	) (domain.User, error)
}

func NewUsersHTTPHandler(
	service UserService,
) *UsersHTTPHandler {
	return &UsersHTTPHandler{
		usersService: service,
	}
}

func (h *UsersHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/users",
			Handler: h.CreateUser,
			Middleware: []core_http_middleware.Middleware{
				core_http_middleware.JsonMiddleware(),
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/users",
			Handler: h.GetUsers,
			Middleware: []core_http_middleware.Middleware{
				core_http_middleware.JsonMiddleware(),
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/users/{id}",
			Handler: h.GetUser,
			Middleware: []core_http_middleware.Middleware{
				core_http_middleware.JsonMiddleware(),
			},
		},
		{
			Method:  http.MethodPatch,
			Path:    "/users/{id}",
			Handler: h.PatchUser,
			Middleware: []core_http_middleware.Middleware{
				core_http_middleware.JsonMiddleware(),
			},
		},
		{
			Method:  http.MethodDelete,
			Path:    "/users/{id}",
			Handler: h.DeleteUser,
			Middleware: []core_http_middleware.Middleware{
				core_http_middleware.JsonMiddleware(),
			},
		},
	}
}
