package main

import (
	"context"
	"log"
	"net/http"

	"go-crud/database"
	"go-crud/handlers/analytics/stats"
	"go-crud/handlers/auth"
	"go-crud/handlers/category"
	"go-crud/handlers/comment"
	"go-crud/handlers/post"
	"go-crud/handlers/search"
	"go-crud/handlers/users"
	"go-crud/middleware"
	"go-crud/models"
	"go-crud/util"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/mongo"
)

var client *mongo.Client

func main() {
	database.ConnectDB()
	defer func() {
		if err := client.Disconnect(context.Background()); err != nil {
			log.Fatal(err)
		}
	}()

	r := mux.NewRouter()

	// Aplicar middlewares globales
	r.Use(middleware.CorsMiddleware)
	r.Use(middleware.LoggingMiddleware)

	// API Info
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		util.RespondJSON(w, http.StatusOK, map[string]interface{}{
			"name":    "Blog News API",
			"version": "1.0.0",
			"status":  "running",
			"docs":    "/api/docs",
		})
	}).Methods("GET")

	// AUTH ROUTES (públicas)
	r.HandleFunc("/api/auth/register", auth.Register).Methods("POST")
	r.HandleFunc("/api/auth/login", auth.Login).Methods("POST")
	r.HandleFunc("/api/auth/profile", middleware.AuthMiddleware(auth.GetProfile)).Methods("GET")

	// USER ROUTES
	r.HandleFunc("/api/users", middleware.RoleMiddleware(models.RoleAdmin, models.RoleOwner)(users.GetUsers)).Methods("GET")
	r.HandleFunc("/api/users/{id}", middleware.AuthMiddleware(users.UpdateUser)).Methods("PUT")
	r.HandleFunc("/api/users/{id}/role", middleware.RoleMiddleware(models.RoleOwner)(users.UpdateUserRole)).Methods("PATCH")
	r.HandleFunc("/api/users/{id}", middleware.RoleMiddleware(models.RoleAdmin, models.RoleOwner)(users.DeleteUser)).Methods("DELETE")

	// POST ROUTES
	r.HandleFunc("/api/posts", post.GetPosts).Methods("GET")
	r.HandleFunc("/api/posts/search", search.SearchPosts).Methods("GET")
	r.HandleFunc("/api/posts/{id}", post.GetPosts).Methods("GET")
	r.HandleFunc("/api/posts", middleware.RoleMiddleware(models.RoleWriter, models.RoleMod, models.RoleAdmin, models.RoleOwner)(post.CreatePost)).Methods("POST")
	r.HandleFunc("/api/posts/{id}", middleware.AuthMiddleware(post.UpdatePost)).Methods("PUT")
	r.HandleFunc("/api/posts/{id}", middleware.AuthMiddleware(post.DeletePost)).Methods("DELETE")
	r.HandleFunc("/api/posts/{id}/like", middleware.AuthMiddleware(post.LikePost)).Methods("POST")

	// COMMENT ROUTES
	r.HandleFunc("/api/posts/{post_id}/comments", comment.GetCommentsByPost).Methods("GET")
	r.HandleFunc("/api/comments", middleware.AuthMiddleware(comment.CreateComment)).Methods("POST")
	r.HandleFunc("/api/comments/{id}/approve", middleware.RoleMiddleware(models.RoleMod, models.RoleAdmin, models.RoleOwner)(comment.ApproveComment)).Methods("PATCH")
	r.HandleFunc("/api/comments/{id}", middleware.RoleMiddleware(models.RoleMod, models.RoleAdmin, models.RoleOwner)(comment.DeleteComment)).Methods("DELETE")

	// CATEGORY ROUTES
	r.HandleFunc("/api/categories", category.GetCategories).Methods("GET")
	r.HandleFunc("/api/categories", middleware.RoleMiddleware(models.RoleAdmin, models.RoleOwner)(category.CreateCategory)).Methods("POST")
	r.HandleFunc("/api/categories/{id}", middleware.RoleMiddleware(models.RoleAdmin, models.RoleOwner)(category.DeleteCategory)).Methods("DELETE")

	// ANALYTICS ROUTES
	r.HandleFunc("/api/stats", middleware.RoleMiddleware(models.RoleAdmin, models.RoleOwner)(stats.GetStats)).Methods("GET")

	port := util.GetEnv("PORT", "8080")
	log.Printf("🚀 Servidor corriendo en http://localhost:%s", port)
	log.Printf("📚 Documentación de roles:")
	log.Printf("   - Owner: Control total del sistema")
	log.Printf("   - Admin: Gestión de usuarios y contenido")
	log.Printf("   - Moderator: Aprobación de comentarios y edición de posts")
	log.Printf("   - Writer: Creación y edición de posts propios")
	log.Printf("   - Reader: Lectura y comentarios")
	log.Fatal(http.ListenAndServe(":"+port, r))
}
