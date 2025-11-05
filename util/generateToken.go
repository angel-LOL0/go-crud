package util

import (
	"go-crud/models"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte(GetEnv("JWT_SECRET", "your-secret-key-change-this"))

func GenerateToken(user models.User) (string, error) {
	claims := models.Claims{
		UserID:   user.ID.Hex(),
		Username: user.Username,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}
