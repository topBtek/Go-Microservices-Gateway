package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJWTValidator(t *testing.T) {
	secretKey := "test-secret-key"
	validator := NewJWTValidator(secretKey)

	t.Run("valid token", func(t *testing.T) {
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"sub": "user123",
			"exp": time.Now().Add(time.Hour).Unix(),
		})

		tokenString, err := token.SignedString([]byte(secretKey))
		require.NoError(t, err)

		validatedToken, err := validator.ValidateToken(tokenString)
		assert.NoError(t, err)
		assert.NotNil(t, validatedToken)
		assert.True(t, validatedToken.Valid)
	})

	t.Run("invalid token", func(t *testing.T) {
		_, err := validator.ValidateToken("invalid-token")
		assert.Error(t, err)
	})

	t.Run("wrong secret", func(t *testing.T) {
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"sub": "user123",
		})

		tokenString, err := token.SignedString([]byte("wrong-secret"))
		require.NoError(t, err)

		_, err = validator.ValidateToken(tokenString)
		assert.Error(t, err)
	})
}

func TestExtractTokenFromHeader(t *testing.T) {
	t.Run("valid header", func(t *testing.T) {
		token, err := ExtractTokenFromHeader("Bearer test-token")
		assert.NoError(t, err)
		assert.Equal(t, "test-token", token)
	})

	t.Run("missing header", func(t *testing.T) {
		_, err := ExtractTokenFromHeader("")
		assert.Error(t, err)
		assert.Equal(t, ErrMissingToken, err)
	})

	t.Run("invalid format", func(t *testing.T) {
		_, err := ExtractTokenFromHeader("Invalid test-token")
		assert.Error(t, err)
		assert.Equal(t, ErrInvalidToken, err)
	})
}
