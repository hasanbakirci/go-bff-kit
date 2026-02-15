package routes

import (
	"go-bff-kit/internal/bff/handler/product"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

func TestRegisterRoutes(t *testing.T) {
	e := echo.New()

	// Mock dependencies (we can pass nil as we only test route registration)
	// But handlers need service, and service needs client... that's too deep for just route check.
	// Actually Product Handler structs just store service pointer.
	// NewMobileHandler(nil) is fine if we don't call methods.

	productHandler := product.NewHandler(nil)
	// product.NewHandler(nil) is fine for route checking

	h := &Handlers{
		Product: productHandler,
		User:    nil, // User handler can be nil for route check if not accessed
	}

	RegisterRoutes(e, h)

	routes := e.Routes()

	expectedRoutes := map[string]string{
		"/api/v1/mobile/products/:id": "GET",
		"/api/v1/web/products/:id":    "GET",
	}

	for path, method := range expectedRoutes {
		found := false
		for _, r := range routes {
			if r.Path == path && r.Method == method {
				found = true
				break
			}
		}
		assert.True(t, found, "Route %s %s not found", method, path)
	}
}
