package comment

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

var commentsCollection *mongo.Collection

func CreateComment(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value("user").(*models.Claims)

	var comment models.Comment
	if err := json.NewDecoder(r.Body).Decode(&comment); err != nil {
		util.RespondError(w, http.StatusBadRequest, "Datos inválidos")
		return
	}

	userID, _ := primitive.ObjectIDFromHex(claims.UserID)
	comment.UserID = userID
	comment.CreatedAt = time.Now()
	comment.Approved = false // Requiere aprobación de moderador

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := commentsCollection.InsertOne(ctx, comment)
	if err != nil {
		util.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	comment.ID = result.InsertedID.(primitive.ObjectID)
	util.RespondJSON(w, http.StatusCreated, comment)
}
