package post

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

func UpdatePost(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	postID, _ := primitive.ObjectIDFromHex(params["id"])
	claims := r.Context().Value("user").(*models.Claims)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Verificar propiedad del post
	var existingPost models.Post
	err := postsCollection.FindOne(ctx, bson.M{"_id": postID}).Decode(&existingPost)
	if err != nil {
		util.RespondError(w, http.StatusNotFound, "Post no encontrado")
		return
	}

	// Solo el autor, mod, admin u owner pueden editar
	if existingPost.Author.Hex() != claims.UserID &&
		claims.Role != models.RoleMod &&
		claims.Role != models.RoleAdmin &&
		claims.Role != models.RoleOwner {
		util.RespondError(w, http.StatusForbidden, "No autorizado")
		return
	}

	var updateData map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updateData); err != nil {
		util.RespondError(w, http.StatusBadRequest, "Datos inválidos")
		return
	}

	updateData["updated_at"] = time.Now()

	// Si se publica por primera vez
	if updateData["published"] == true && existingPost.PublishedAt == nil {
		now := time.Now()
		updateData["published_at"] = now
	}

	result, err := postsCollection.UpdateOne(
		ctx,
		bson.M{"_id": postID},
		bson.M{"$set": updateData},
	)

	if err != nil {
		util.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if result.MatchedCount == 0 {
		util.RespondError(w, http.StatusNotFound, "Post no encontrado")
		return
	}

	util.RespondJSON(w, http.StatusOK, map[string]string{"message": "Post actualizado"})
}
