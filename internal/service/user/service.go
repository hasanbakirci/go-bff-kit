package user

import (
	"context"

	"go-bff-kit/internal/client/user_api"
)

type Service struct {
	client *user_api.Client
}

func NewService(client *user_api.Client) *Service {
	return &Service{
		client: client,
	}
}

func (s *Service) GetUser(ctx context.Context, id int) (*User, error) {
	u, err := s.client.GetUser(ctx, id)
	if err != nil {
		return nil, err
	}
	return mapUser(u), nil
}

func (s *Service) ListUsers(ctx context.Context) ([]User, error) {
	users, err := s.client.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	var res []User
	for _, u := range users {
		res = append(res, *mapUser(&u))
	}
	return res, nil
}
