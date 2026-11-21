package domain

type User struct {
	ID          int64
	Version     int64
	FullName    string
	PhoneNumber *string
}

func NewUser(
	id, version int64,
	fullname string,
	phoneNumber *string,
) User {
	return User{
		ID:      id,
		Version: version,

		FullName:    fullname,
		PhoneNumber: phoneNumber,
	}
}

func NewUserUninitialized(
	fullname string,
	phoneNumber *string,
) User {
	return NewUser(
		UninitializedID,
		UninitializedVersion,
		fullname,
		phoneNumber,
	)
}
