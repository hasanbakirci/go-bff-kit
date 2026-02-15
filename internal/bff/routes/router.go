package routes

import (
	"go-bff-kit/internal/bff/handler/product"
	"go-bff-kit/internal/bff/handler/user"

	_ "go-bff-kit/docs"

	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"
)

type Handlers struct {
	Product *product.Handler
	User    *user.Handler
}

func RegisterRoutes(e *echo.Echo, h *Handlers) {
	api := e.Group("/api/v1")

	// Middleware (if any specific to API group)

	// Swagger
	api.GET("/swagger/*", echoSwagger.EchoWrapHandler(echoSwagger.DeepLinking(true), echoSwagger.DocExpansion("none")))

	registerProductRoutes(api, h.Product)
	registerUserRoutes(api, h.User)
}
