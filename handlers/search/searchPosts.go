package search

import (
	"context"
	"net/http"
	"time"

	"go-crud/models"
	"go-crud/util"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

var postsCollection *mongo.Collection

func SearchPosts(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		util.RespondError(w, http.StatusBadRequest, "Query de búsqueda requerido")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{
		"$or": []bson.M{
			{"title": bson.M{"$regex": query, "$options": "i"}},
			{"content": bson.M{"$regex": query, "$options": "i"}},
			{"tags": bson.M{"$regex": query, "$options": "i"}},
		},
		"published": true,
	}

	var posts []models.Post
	cursor, err := postsCollection.Find(ctx, filter)
	if err != nil {
		util.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var post models.Post
		cursor.Decode(&post)
		posts = append(posts, post)
	}

	util.RespondJSON(w, http.StatusOK, posts)
}
