package middleware

import (
	"context"
	"net/http"
	"strings"

	"go-crud/models"
	"go-crud/util"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte(util.GetEnv("JWT_SECRET", "your-secret-key-change-this"))

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			util.RespondError(w, http.StatusUnauthorized, "Token no proporcionado")
			return
		}

		tokenString := strings.Replace(authHeader, "Bearer ", "", 1)
		claims := &models.Claims{}

		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			util.RespondError(w, http.StatusUnauthorized, "Token inválido")
			return
		}

		ctx := context.WithValue(r.Context(), "user", claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}
