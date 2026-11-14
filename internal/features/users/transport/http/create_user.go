package users_transport_http

import (
	"encoding/json"
	"net/http"
	"uuid"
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

func (h *UsersHTTPHandler) CreateUser(_ http.ResponseWriter, r *http.Request) {
	var request CreateUserRequestDTO

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		return
	}

}
