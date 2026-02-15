package routes

import (
	"go-bff-kit/internal/bff/handler/product"

	"github.com/labstack/echo/v4"
)

func registerProductRoutes(g *echo.Group, h *product.Handler) {
	g.GET("/mobile/products/:id", h.GetMobile)
	g.GET("/web/products/:id", h.GetWeb)
	g.GET("/products", h.GetProducts)
}
