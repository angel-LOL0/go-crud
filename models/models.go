package models

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Roles del sistema
const (
	RoleOwner  = "owner"
	RoleAdmin  = "admin"
	RoleMod    = "moderator"
	RoleWriter = "writer"
	RoleReader = "reader"
)

// User modelo de usuario
type User struct {
	ID        primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Username  string             `json:"username" bson:"username"`
	Email     string             `json:"email" bson:"email"`
	Password  string             `json:"password,omitempty" bson:"password"`
	Role      string             `json:"role" bson:"role"`
	Avatar    string             `json:"avatar,omitempty" bson:"avatar"`
	Bio       string             `json:"bio,omitempty" bson:"bio"`
	Active    bool               `json:"active" bson:"active"`
	CreatedAt time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time          `json:"updated_at" bson:"updated_at"`
}

// Post modelo de post
type Post struct {
	ID          primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Title       string             `json:"title" bson:"title"`
	Slug        string             `json:"slug" bson:"slug"`
	Content     string             `json:"content" bson:"content"`
	Excerpt     string             `json:"excerpt" bson:"excerpt"`
	Author      primitive.ObjectID `json:"author" bson:"author"`
	AuthorData  *UserPublic        `json:"author_data,omitempty" bson:"-"`
	Tags        []string           `json:"tags" bson:"tags"`
	Category    string             `json:"category" bson:"category"`
	Featured    bool               `json:"featured" bson:"featured"`
	Published   bool               `json:"published" bson:"published"`
	ViewCount   int                `json:"view_count" bson:"view_count"`
	LikeCount   int                `json:"like_count" bson:"like_count"`
	PublishedAt *time.Time         `json:"published_at,omitempty" bson:"published_at,omitempty"`
	CreatedAt   time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at" bson:"updated_at"`
}

// Comment modelo de comentario
type Comment struct {
	ID        primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	PostID    primitive.ObjectID `json:"post_id" bson:"post_id"`
	UserID    primitive.ObjectID `json:"user_id" bson:"user_id"`
	UserData  *UserPublic        `json:"user_data,omitempty" bson:"-"`
	Content   string             `json:"content" bson:"content"`
	Approved  bool               `json:"approved" bson:"approved"`
	CreatedAt time.Time          `json:"created_at" bson:"created_at"`
}

// Category modelo de categoría
type Category struct {
	ID          primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Name        string             `json:"name" bson:"name"`
	Slug        string             `json:"slug" bson:"slug"`
	Description string             `json:"description" bson:"description"`
	PostCount   int                `json:"post_count" bson:"post_count"`
	CreatedAt   time.Time          `json:"created_at" bson:"created_at"`
}

// UserPublic datos públicos del usuario
type UserPublic struct {
	ID       primitive.ObjectID `json:"id"`
	Username string             `json:"username"`
	Avatar   string             `json:"avatar,omitempty"`
	Bio      string             `json:"bio,omitempty"`
	Role     string             `json:"role"`
}

// LoginRequest credenciales de login
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Claims JWT claims personalizados
type Claims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}
