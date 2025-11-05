package auth

import (
	"context"
	"encoding/json"
	"go-crud/models"
	"go-crud/util"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

func Login(w http.ResponseWriter, r *http.Request) {
	var loginReq models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&loginReq); err != nil {
		util.RespondError(w, http.StatusBadRequest, "Datos inválidos")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user models.User
	err := usersCollection.FindOne(ctx, bson.M{"email": loginReq.Email}).Decode(&user)
	if err != nil {
		util.RespondError(w, http.StatusUnauthorized, "Credenciales inválidas")
		return
	}

	if !user.Active {
		util.RespondError(w, http.StatusForbidden, "Usuario inactivo")
		return
	}

	if !util.CheckPasswordHash(loginReq.Password, user.Password) {
		util.RespondError(w, http.StatusUnauthorized, "Credenciales inválidas")
		return
	}

	token, err := util.GenerateToken(models.User(user))
	if err != nil {
		util.RespondError(w, http.StatusInternalServerError, "Error generando token")
		return
	}

	user.Password = ""
	util.RespondJSON(w, http.StatusOK, map[string]interface{}{
		"user":  user,
		"token": token,
	})
}
