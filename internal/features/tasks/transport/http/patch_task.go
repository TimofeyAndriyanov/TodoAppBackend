package tasks_transport_http

import (
	"fmt"
	"net/http"

	"github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/domain"
	core_errors "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/errors"
	core_logger "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/logger"
	core_http_request "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/transport/http/request"
	core_http_response "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/transport/http/response"
	core_http_types "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/transport/http/types"
)

type PatchTaskRequest struct {
	Title       core_http_types.Nullable[string] `json:"title"       swaggertype:"string"  example:"Прочитать книгу"`
	Description core_http_types.Nullable[string] `json:"description" swaggertype:"string"  example:"Прочитать капитал Карла Маркса"`
	Completed   core_http_types.Nullable[bool]   `json:"completed"   swaggertype:"boolean" example:"true"`
}

func (r *PatchTaskRequest) Validate() error {
	if r.Title.Set {
		if r.Title.Value == nil {
			return fmt.Errorf(
				"`Title` can't be NULL: %w",
				core_errors.ErrInvalidArgument,
			)
		}

		if len := len([]rune(*r.Title.Value)); len < 1 || len > 100 {
			return fmt.Errorf(
				"`Title` must be between 1 and 100 symbols: %w",
				core_errors.ErrInvalidArgument,
			)
		}
	}

	if r.Description.Set {
		if r.Description.Value != nil {
			if len := len([]rune(*r.Description.Value)); len < 1 || len > 1000 {
				return fmt.Errorf(
					"`Description` must be between 1 and 1000 symbols: %w",
					core_errors.ErrInvalidArgument,
				)
			}
		}
	}

	if r.Completed.Set {
		if r.Completed.Value == nil {
			return fmt.Errorf(
				"`Completed` can't be NULL: %w",
				core_errors.ErrInvalidArgument,
			)
		}
	}

	return nil
}

type PatchTaskResponse TaskDTOResponse

// PatchTask    godoc
// @Summary     Обновить задачу
// @Description Обновить конкретную задачу по его ID
// @Tags        tasks
// @Accept      json
// @Produce     json
// @Param       id path string true                           "ID обновляемой задачи"
// @Param       request body PatchTaskRequest true            "PatchTask тело запроса"
// @Success     200 {object} PatchTaskResponse                "Задача успешно обновлена"
// @Failure     400 {object} core_http_response.ErrorResponse "Bad request"
// @Failure     404 {object} core_http_response.ErrorResponse "Not found"
// @Failure     409 {object} core_http_response.ErrorResponse "Conflict"
// @Failure     500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router      /tasks/{id} [patch]
func (h *TasksHTTPHandler) PatchTask(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	taskID, err := core_http_request.GetUuidPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get task id path value",
		)
		return
	}

	var request PatchTaskRequest

	if err := core_http_request.DecodeAndValidationRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to decode and validate HTTP request",
		)
		return
	}

	taskPatch := taskPatchFromRequest(request)

	taskDomain, err := h.tasksService.PatchTask(ctx, taskID, taskPatch)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to patch task",
		)
		return
	}

	responseHandler.JSONResponse(
		PatchTaskResponse(taskDTOFromDomain(taskDomain)),
		http.StatusOK,
	)
}

func taskPatchFromRequest(request PatchTaskRequest) domain.TaskPatch {
	return domain.NewTaskPatch(
		request.Title.ToDomain(),
		request.Description.ToDomain(),
		request.Completed.ToDomain(),
	)
}
