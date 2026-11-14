package domain

import "uuid"

type User struct {
	ID          uuid.UUID
	Version     int
	FullName    string
	PhoneNumber *string
}
