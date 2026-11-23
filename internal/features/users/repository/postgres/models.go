package users_postgres_repository

import "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/domain"

type UserModel struct {
	ID          int64   `sql:"id"`
	Version     int64   `sql:"version"`
	FullName    string  `sql:"full_name"`
	PhoneNumber *string `sql:"phone_number"`
}

func userDomainsFromModels(users []UserModel) []domain.User {
	usersDomains := make([]domain.User, len(users))

	for i, user := range users {
		usersDomains[i] = domain.NewUser(
			user.ID,
			user.Version,
			user.FullName,
			user.PhoneNumber,
		)
	}

	return usersDomains
}
