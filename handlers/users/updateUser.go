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

func UpdateUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	userID, _ := primitive.ObjectIDFromHex(params["id"])
	claims := r.Context().Value("user").(*models.Claims)

	// Solo puede actualizar su propio perfil o ser admin/owner
	if claims.UserID != params["id"] && claims.Role != models.RoleAdmin && claims.Role != models.RoleOwner {
		util.RespondError(w, http.StatusForbidden, "No autorizado")
		return
	}

	var updateData map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updateData); err != nil {
		util.RespondError(w, http.StatusBadRequest, "Datos inválidos")
		return
	}

	// No permitir actualizar password, role desde aquí
	delete(updateData, "password")
	if claims.Role != models.RoleOwner {
		delete(updateData, "role")
	}

	updateData["updated_at"] = time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := usersCollection.UpdateOne(
		ctx,
		bson.M{"_id": userID},
		bson.M{"$set": updateData},
	)

	if err != nil {
		util.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if result.MatchedCount == 0 {
		util.RespondError(w, http.StatusNotFound, "Usuario no encontrado")
		return
	}

	util.RespondJSON(w, http.StatusOK, map[string]string{"message": "Usuario actualizado"})
}
