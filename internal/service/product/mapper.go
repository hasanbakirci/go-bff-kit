package product

import (
	"fmt"
	"go-bff-kit/internal/client/product_api"
	"go-bff-kit/internal/service/user"
)

func mapToMobileResponse(p *product_api.Product) *MobileResponse {
	return &MobileResponse{
		ID:    p.ID,
		Title: p.Title,
		Price: fmt.Sprintf("$%.2f", p.Price),
	}
}

func mapToWebResponse(p *product_api.Product, u *user.User) *WebResponse {
	return &WebResponse{
		ID:          p.ID,
		Title:       p.Title,
		Description: p.Description,
		Price:       p.Price,
		Images:      p.Images,
		Seller:      u,
	}
}

func mapToProduct(p *product_api.Product) Product {
	return Product{
		ID:          p.ID,
		Title:       p.Title,
		Description: p.Description,
		Price:       p.Price,
		Images:      p.Images,
	}
}
