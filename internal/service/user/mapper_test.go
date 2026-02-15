package user

import (
	"testing"

	"go-bff-kit/internal/client/user_api"

	"github.com/stretchr/testify/assert"
)

func TestMapUser(t *testing.T) {
	t.Run("should map user api response to domain user correctly", func(t *testing.T) {
		// Arrange
		apiUser := &user_api.User{
			ID:       1,
			Name:     "John Doe",
			Username: "johndoe",
			Email:    "john@example.com",
		}

		// Act
		result := mapUser(apiUser)

		// Assert
		assert.NotNil(t, result)
		assert.Equal(t, apiUser.ID, result.ID)
		assert.Equal(t, apiUser.Name, result.Name)
		assert.Equal(t, apiUser.Username, result.Username)
		assert.Equal(t, apiUser.Email, result.Email)
	})

	t.Run("should panic or handle nil input", func(t *testing.T) {
		// Current implementation might panic on nil access, let's see.
		// mapUser takes *user_api.User.
		// If implementation is: return &User{ID: u.ID...}, it will panic if u is nil.
		// For now, we only test happy path as we didn't add nil guards in refactor.
		// We can add a nil check test if we want to improve code, but sticking to existing logic first.
		assert.Panics(t, func() {
			mapUser(nil)
		}, "Current implementation should panic on nil input")
	})
}
