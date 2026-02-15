package user

import (
	"go-bff-kit/internal/client/user_api"
)

func mapUser(u *user_api.User) *User {
	return &User{
		ID:       u.ID,
		Name:     u.Name,
		Username: u.Username,
		Email:    u.Email,
	}
}
