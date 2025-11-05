package auth

import (
	"context"
	"encoding/json"
	"go-crud/models"
	"go-crud/util"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var usersCollection *mongo.Collection

func Register(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		util.RespondError(w, http.StatusBadRequest, "Datos inválidos")
		return
	}

	// Validaciones
	if user.Username == "" || user.Email == "" || user.Password == "" {
		util.RespondError(w, http.StatusBadRequest, "Campos requeridos faltantes")
		return
	}

	// Hash password
	hashedPassword, err := util.HashPassword(user.Password)
	if err != nil {
		util.RespondError(w, http.StatusInternalServerError, "Error al procesar password")
		return
	}

	user.Password = hashedPassword
	user.Role = models.RoleReader // Rol por defecto
	user.Active = true
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := usersCollection.InsertOne(ctx, user)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			util.RespondError(w, http.StatusConflict, "Usuario o email ya existe")
			return
		}
		util.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	user.ID = result.InsertedID.(primitive.ObjectID)
	user.Password = ""

	token, _ := util.GenerateToken(models.User(user))
	util.RespondJSON(w, http.StatusCreated, map[string]interface{}{
		"user":  user,
		"token": token,
	})
}
