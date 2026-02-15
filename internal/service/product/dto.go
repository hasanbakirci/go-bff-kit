package product

import (
	"go-bff-kit/internal/service/user"
)

type MobileResponse struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Price string `json:"price"` // Formatted price
}

type WebResponse struct {
	ID          int        `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Price       float64    `json:"price"`
	Images      []string   `json:"images"`
	Seller      *user.User `json:"seller"`
}

type Product struct {
	ID          int      `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Price       float64  `json:"price"`
	Images      []string `json:"images"`
}
