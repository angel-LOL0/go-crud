package post

import (
	"context"
	"go-crud/models"
	"go-crud/util"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var commentsCollection *mongo.Collection

func DeletePost(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	postID, _ := primitive.ObjectIDFromHex(params["id"])
	claims := r.Context().Value("user").(*models.Claims)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Verificar propiedad o permisos
	var post models.Post
	err := postsCollection.FindOne(ctx, bson.M{"_id": postID}).Decode(&post)
	if err != nil {
		util.RespondError(w, http.StatusNotFound, "Post no encontrado")
		return
	}

	if post.Author.Hex() != claims.UserID &&
		claims.Role != models.RoleAdmin &&
		claims.Role != models.RoleOwner {
		util.RespondError(w, http.StatusForbidden, "No autorizado")
		return
	}

	result, err := postsCollection.DeleteOne(ctx, bson.M{"_id": postID})
	if err != nil {
		util.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if result.DeletedCount == 0 {
		util.RespondError(w, http.StatusNotFound, "Post no encontrado")
		return
	}

	// Eliminar comentarios asociados
	commentsCollection.DeleteMany(ctx, bson.M{"post_id": postID})

	util.RespondJSON(w, http.StatusOK, map[string]string{"message": "Post eliminado"})
}
