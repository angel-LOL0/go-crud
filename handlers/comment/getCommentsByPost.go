package comment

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

var usersCollection *mongo.Collection

func GetCommentsByPost(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	postID, _ := primitive.ObjectIDFromHex(params["post_id"])

	var comments []models.Comment
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{"post_id": postID, "approved": true}
	cursor, err := commentsCollection.Find(ctx, filter)
	if err != nil {
		util.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var comment models.Comment
		cursor.Decode(&comment)

		// Obtener datos del usuario
		var user models.User
		usersCollection.FindOne(ctx, bson.M{"_id": comment.UserID}).Decode(&user)
		comment.UserData = &models.UserPublic{
			ID:       user.ID,
			Username: user.Username,
			Avatar:   user.Avatar,
			Role:     user.Role,
		}

		comments = append(comments, comment)
	}

	util.RespondJSON(w, http.StatusOK, comments)
}
