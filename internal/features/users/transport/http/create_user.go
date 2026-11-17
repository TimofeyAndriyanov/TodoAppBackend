package users_transport_http

import (
	"encoding/json"
	"net/http"
	"uuid"

	core_logger "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/logger"
)

type CreateUserRequestDTO struct {
	FullName    string  `json:"full_name"`
	PhoneNumber *string `json:"phone_number"`
}

type CreateUserResponseDTO struct {
	ID          uuid.UUID `json:"id"`
	Version     int64     `json:"version"`
	FullName    string    `json:"full_name"`
	PhoneNumber *string   `json:"phone_number"`
}

func (h *UsersHTTPHandler) CreateUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)

	log.Debug("invoke CreateUser handler")

	var request CreateUserRequestDTO

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		return
	}

	rw.WriteHeader(http.StatusOK)

}
