package user_api

import (
	"context"
	"fmt"
	"net/http"

	"go-bff-kit/internal/client"
)

type Client struct {
	*client.BaseClient
	config client.UserConfig
}

func NewClient(base *client.BaseClient, cfg client.UserConfig) *Client {
	return &Client{
		BaseClient: base,
		config:     cfg,
	}
}

func (c *Client) GetUser(ctx context.Context, id int) (*User, error) {
	url := fmt.Sprintf("%s/%d", c.config.BaseURL, id)
	var user User
	err := c.Request(ctx, http.MethodGet, url, nil, &user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (c *Client) ListUsers(ctx context.Context) ([]User, error) {
	url := c.config.BaseURL
	var users []User
	err := c.Request(ctx, http.MethodGet, url, nil, &users)
	if err != nil {
		return nil, err
	}
	return users, nil
}
