package routes

import (
	"go-bff-kit/internal/bff/handler/user"

	"github.com/labstack/echo/v4"
)

func registerUserRoutes(g *echo.Group, h *user.Handler) {
	g.GET("/users/:id", h.GetUser)
	g.GET("/users", h.ListUsers)
}
