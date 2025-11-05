package auth

import (
	"context"
	"go-crud/models"
	"go-crud/util"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetProfile(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value("user").(*models.Claims)
	userID, _ := primitive.ObjectIDFromHex(claims.UserID)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user models.User
	err := usersCollection.FindOne(ctx, bson.M{"_id": userID}).Decode(&user)
	if err != nil {
		util.RespondError(w, http.StatusNotFound, "Usuario no encontrado")
		return
	}

	user.Password = ""
	util.RespondJSON(w, http.StatusOK, user)
}
