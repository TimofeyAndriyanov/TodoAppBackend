package domain

import (
	"fmt"
	"regexp"

	core_errors "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/errors"
)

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

func (u *User) Validate() error {
	if fullnameLength := len([]rune(u.FullName)); fullnameLength < 3 || fullnameLength > 100 {
		return fmt.Errorf(
			"invalid `Fullname` len: %d: %w",
			fullnameLength,
			core_errors.ErrInvalidArgument,
		)
	}

	if u.PhoneNumber == nil {
		return nil
	}

	if phoneNumberLen := len([]rune(*u.PhoneNumber)); phoneNumberLen < 10 || phoneNumberLen > 15 {
		return fmt.Errorf(
			"invalid `PhoneNumber` len: %d: %w",
			phoneNumberLen,
			core_errors.ErrInvalidArgument,
		)
	}

	if re := regexp.MustCompile(`^\+[0-9]+$`); !re.MatchString(*u.PhoneNumber) {
		return fmt.Errorf(
			"invalid `PhoneNumber` format: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	return nil
}
