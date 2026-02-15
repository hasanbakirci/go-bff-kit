package user_api

import (
	"context"
	"fmt"
	"go-bff-kit/internal/config"
	"net/http"

	"go-bff-kit/internal/client"
)

type Client struct {
	*client.BaseClient
	config config.UserService
}

func NewClient(base *client.BaseClient, cfg config.UserService) *Client {
	return &Client{
		BaseClient: base,
		config:     cfg,
	}
}

func (c *Client) GetUser(ctx context.Context, id int) (*User, error) {
	url := fmt.Sprintf("%s/%d", c.config.URL, id)
	var user User
	err := c.Request(ctx, http.MethodGet, url, nil, &user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (c *Client) ListUsers(ctx context.Context) ([]User, error) {
	url := c.config.URL
	var users []User
	err := c.Request(ctx, http.MethodGet, url, nil, &users)
	if err != nil {
		return nil, err
	}
	return users, nil
}
