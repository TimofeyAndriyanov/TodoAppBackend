package tasks_transport_http

import (
	"net/http"
	"uuid"

	"github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/domain"
	core_logger "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/logger"
	core_http_request "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/transport/http/request"
	core_http_response "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/transport/http/response"
)

type CreateTaskRequestDTO struct {
	Title        string    `json:"title" validate:"required,min=1,max=100"         example:"Прочитать книгу"`
	Description  *string   `json:"description" validate:"omitempty,min=1,max=1000" example:"Прочитать капитал Карла Маркса"`
	AuthorUserId uuid.UUID `json:"author_user_id" validate:"required"              example:"e19f3c27-15f5-4295-a107-e8acd26e77d4"`
}

type CreateTaskResponseDTO TaskDTOResponse

// CreateTask   godoc
// @Summary     Создать задачу
// @Description Создать новую задачу в системе
// @Tags        tasks
// @Accept      json
// @Produce     json
// @Param       request body CreateTaskRequestDTO true        "CreateTask тело запроса"
// @Success     201 {object} CreateTaskResponseDTO            "Успешно созданная задача"
// @Failure     400 {object} core_http_response.ErrorResponse "Bad request"
// @Failure     500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router      /tasks [post]
func (h *TasksHTTPHandler) CreateTask(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)

	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	var request CreateTaskRequestDTO

	if err := core_http_request.DecodeAndValidationRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	taskDomain := domainFromDTO(request)

	taskDomain, err := h.tasksService.CreateTask(ctx, taskDomain)

	if err != nil {
		responseHandler.ErrorResponse(err, "failed to create task")
		return
	}

	response := CreateTaskResponseDTO(taskDTOFromDomain(taskDomain))

	responseHandler.JSONResponse(response, http.StatusCreated)
}

func domainFromDTO(dto CreateTaskRequestDTO) domain.Task {
	return domain.NewTaskUninitialized(
		dto.Title,
		dto.Description,
		dto.AuthorUserId,
	)
}
