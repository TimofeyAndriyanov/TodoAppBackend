package tasks_transport_http

import (
	"fmt"
	"net/http"
	"uuid"

	core_logger "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/logger"
	core_http_request "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/transport/http/request"
	core_http_response "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/transport/http/response"
)

type GetTasksResponse []TaskDTOResponse

// GetUsers     godoc
// @Summary     Получить список задач
// @Description Получить список всех задач с опциональной пагинацией и фильтрацией по пользователю
// @Tags        tasks
// @Accept      json
// @Produce     json
// @Param       limit query int false                         "Размер страницы с пользователями"
// @Param       offset query int false                        "Смещение страницы с пользователями"
// @Param       user_id query string false                    "id пользователя"
// @Success     200 {object} GetTasksResponse                 "Задачи успешно получены"
// @Failure     400 {object} core_http_response.ErrorResponse "Bad request"
// @Failure     500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router      /tasks [get]
func (h *TasksHTTPHandler) GetTasks(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)

	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	userId, limit, offset, err := getUserIdLimitOffsetQueryParams(r)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get 'user_id'/'limit'/'offset' query param",
		)
		return
	}

	taskDomains, err := h.tasksService.GetTasks(ctx, userId, limit, offset)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get tasks",
		)
		return
	}

	responseHandler.JSONResponse(
		GetTasksResponse(tasksDTOFromDomains(taskDomains)),
		http.StatusOK,
	)
}

func getUserIdLimitOffsetQueryParams(r *http.Request) (uuid.UUID, *int, *int, error) {
	const (
		userIdQueryParamKey = "user_id"
		limitQueryParamKey  = "limit"
		offsetQueryParamKey = "offset"
	)

	userId, err := core_http_request.GetUuidQueryParam(r, userIdQueryParamKey)

	if err != nil {
		return uuid.Nil(), nil, nil, fmt.Errorf("get 'user_id' query param: %w", err)
	}

	limit, err := core_http_request.GetIntQueryParam(r, limitQueryParamKey)

	if err != nil {
		return uuid.Nil(), nil, nil, fmt.Errorf("get 'limit' query param: %w", err)
	}

	offset, err := core_http_request.GetIntQueryParam(r, offsetQueryParamKey)

	if err != nil {
		return uuid.Nil(), nil, nil, fmt.Errorf("get 'offset' query param: %w", err)
	}

	return userId, limit, offset, nil
}
