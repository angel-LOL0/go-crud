package middleware

import (
	"go-crud/models"
	"go-crud/util"
	"net/http"
)

func RoleMiddleware(allowedRoles ...string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
			claims := r.Context().Value("user").(*models.Claims)

			for _, role := range allowedRoles {
				if claims.Role == role {
					next.ServeHTTP(w, r)
					return
				}
			}

			util.RespondError(w, http.StatusForbidden, "No tienes permisos para esta acción")
		})
	}
}
