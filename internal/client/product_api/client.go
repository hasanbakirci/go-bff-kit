package product_api

import (
	"context"
	"fmt"
	"go-bff-kit/internal/config"
	"net/http"

	"go-bff-kit/internal/client"
)

type Client struct {
	*client.BaseClient
	config config.ProductService
}

func NewClient(base *client.BaseClient, cfg config.ProductService) *Client {
	return &Client{
		BaseClient: base,
		config:     cfg,
	}
}

func (c *Client) GetProduct(ctx context.Context, id int) (*Product, error) {
	url := fmt.Sprintf("%s/%d", c.config.URL, id)
	var product Product
	err := c.Request(ctx, http.MethodGet, url, nil, &product)
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (c *Client) ListProducts(ctx context.Context) ([]Product, error) {
	url := c.config.URL
	var response struct {
		Products []Product `json:"products"`
	}
	err := c.Request(ctx, http.MethodGet, url, nil, &response)
	if err != nil {
		return nil, err
	}
	return response.Products, nil
}
