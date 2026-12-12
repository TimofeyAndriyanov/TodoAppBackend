package users_transport_http

import (
	"net/http"

	"github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/domain"
	core_logger "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/logger"
	core_http_request "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/transport/http/request"
	core_http_response "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/transport/http/response"
)

type CreateUserRequestDTO struct {
	FullName    string  `json:"full_name"    validate:"required,min=3,max=100"               example:"Ivan Ivanov"`
	PhoneNumber *string `json:"phone_number" validate:"omitempty,min=10,max=15,startswith=+" example:"+79998887766"`
}

type CreateUserResponseDTO UserDTOResponse

// CreateUser   godoc
// @Summary     Создать пользователя
// @Description Создать нового пользователя в системе
// @Tags        users
// @Accept      json
// @Produce     json
// @Param       request body CreateUserRequestDTO true        "CreateUser тело запроса"
// @Success     201 {object} CreateUserResponseDTO            "Успешно созданный пользователь"
// @Failure     400 {object} core_http_response.ErrorResponse "Bad request"
// @Failure     500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router      /users [post]
func (h *UsersHTTPHandler) CreateUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)

	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	var request CreateUserRequestDTO

	if err := core_http_request.DecodeAndValidationRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	userDomain := domainFromDTO(request)

	userDomain, err := h.usersService.CreateUser(ctx, userDomain)

	if err != nil {
		responseHandler.ErrorResponse(err, "failed to create user")
		return
	}

	response := CreateUserResponseDTO(userDTOFromDomain(userDomain))

	responseHandler.JSONResponse(response, http.StatusCreated)
}

func domainFromDTO(dto CreateUserRequestDTO) domain.User {
	return domain.NewUserUninitialized(dto.FullName, dto.PhoneNumber)
}
