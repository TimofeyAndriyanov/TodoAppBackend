package core_http

import (
	"net/http"

	core_http_middleware "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/transport/http/middleware"
)

type Route struct {
	Method     string
	Path       string
	Handler    http.HandlerFunc
	Middleware []core_http_middleware.Middleware
}
