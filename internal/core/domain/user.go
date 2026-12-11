package domain

import (
	"fmt"
	"regexp"
	"uuid"

	core_errors "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/errors"
)

type User struct {
	ID          uuid.UUID
	Version     int64
	FullName    string
	PhoneNumber *string
}

func NewUser(
	id uuid.UUID,
	version int64,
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
	if len := len([]rune(u.FullName)); len < 3 || len > 100 {
		return fmt.Errorf(
			"invalid `Fullname` len: %d: %w",
			len,
			core_errors.ErrInvalidArgument,
		)
	}

	if u.PhoneNumber == nil {
		return nil
	}

	if len := len([]rune(*u.PhoneNumber)); len < 10 || len > 15 {
		return fmt.Errorf(
			"invalid `PhoneNumber` len: %d: %w",
			len,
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

type UserPatch struct {
	FullName    Nullable[string]
	PhoneNumber Nullable[string]
}

func NewUserPatch(
	fullName,
	phoneNumber Nullable[string],
) UserPatch {
	return UserPatch{
		FullName:    fullName,
		PhoneNumber: phoneNumber,
	}
}

func (p *UserPatch) Validate() error {
	if p.FullName.Set && p.FullName.Value == nil {
		return fmt.Errorf(
			"`FullName` can't be patched to NULL: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	return nil
}

func (u *User) ApplyPatch(patch UserPatch) error {
	if err := patch.Validate(); err != nil {
		return fmt.Errorf("validate user patch: %w", err)
	}

	tmp := *u

	if patch.FullName.Set {
		tmp.FullName = *patch.FullName.Value
	}

	if patch.PhoneNumber.Set {
		tmp.PhoneNumber = patch.PhoneNumber.Value
	}

	if err := tmp.Validate(); err != nil {
		return fmt.Errorf("validate patched user: %w", err)
	}

	*u = tmp

	return nil
}
