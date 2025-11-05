package users

import (
	"context"
	"encoding/json"
	"go-crud/models"
	"go-crud/util"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func UpdateUserRole(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	userID, _ := primitive.ObjectIDFromHex(params["id"])

	var data struct {
		Role string `json:"role"`
	}

	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		util.RespondError(w, http.StatusBadRequest, "Datos inválidos")
		return
	}

	validRoles := []string{models.RoleOwner, models.RoleAdmin, models.RoleMod, models.RoleWriter, models.RoleReader}
	isValid := false
	for _, role := range validRoles {
		if data.Role == role {
			isValid = true
			break
		}
	}

	if !isValid {
		util.RespondError(w, http.StatusBadRequest, "Rol inválido")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := usersCollection.UpdateOne(
		ctx,
		bson.M{"_id": userID},
		bson.M{"$set": bson.M{"role": data.Role, "updated_at": time.Now()}},
	)

	if err != nil {
		util.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if result.MatchedCount == 0 {
		util.RespondError(w, http.StatusNotFound, "Usuario no encontrado")
		return
	}

	util.RespondJSON(w, http.StatusOK, map[string]string{"message": "Rol actualizado"})
}
