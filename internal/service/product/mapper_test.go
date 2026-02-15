package product

import (
	"testing"

	"go-bff-kit/internal/client/product_api"
	"go-bff-kit/internal/service/user"

	"github.com/stretchr/testify/assert"
)

func TestMapToMobileResponse(t *testing.T) {
	t.Run("should map product to mobile response and format price", func(t *testing.T) {
		// Arrange
		product := &product_api.Product{
			ID:    101,
			Title: "Test Phone",
			Price: 99.99,
		}

		// Act
		result := mapToMobileResponse(product)

		// Assert
		assert.NotNil(t, result)
		assert.Equal(t, 101, result.ID)
		assert.Equal(t, "Test Phone", result.Title)
		assert.Equal(t, "$99.99", result.Price) // Verification of formatting logic
	})
}

func TestMapToWebResponse(t *testing.T) {
	t.Run("should map product and seller to web response", func(t *testing.T) {
		// Arrange
		product := &product_api.Product{
			ID:          202,
			Title:       "Test Laptop",
			Description: "Powerful laptop",
			Price:       1500.00,
			Images:      []string{"img1.jpg", "img2.jpg"},
		}
		seller := &user.User{
			ID:       5,
			Name:     "Seller One",
			Username: "seller1",
			Email:    "seller@example.com",
		}

		// Act
		result := mapToWebResponse(product, seller)

		// Assert
		assert.NotNil(t, result)
		assert.Equal(t, 202, result.ID)
		assert.Equal(t, "Test Laptop", result.Title)
		assert.Equal(t, "Powerful laptop", result.Description)
		assert.Equal(t, 1500.00, result.Price)
		assert.Equal(t, []string{"img1.jpg", "img2.jpg"}, result.Images)
		assert.Equal(t, seller, result.Seller)
	})
}

func TestMapToProduct(t *testing.T) {
	t.Run("should map api product to domain product", func(t *testing.T) {
		// Arrange
		apiProduct := &product_api.Product{
			ID:          303,
			Title:       "Test Item",
			Description: "Just an item",
			Price:       10.50,
			Images:      []string{"a.jpg"},
		}

		// Act
		result := mapToProduct(apiProduct)

		// Assert
		assert.Equal(t, 303, result.ID)
		assert.Equal(t, "Test Item", result.Title)
		assert.Equal(t, "Just an item", result.Description)
		assert.Equal(t, 10.50, result.Price)
		assert.Equal(t, []string{"a.jpg"}, result.Images)
	})
}
