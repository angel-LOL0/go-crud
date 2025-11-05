package post

import (
	"context"
	"go-crud/models"
	"go-crud/util"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var postsCollection *mongo.Collection
var usersCollection *mongo.Collection

func GetPosts(w http.ResponseWriter, r *http.Request) {
	var posts []models.Post
	filter := bson.M{}

	// Filtros opcionales
	if category := r.URL.Query().Get("category"); category != "" {
		filter["category"] = category
	}
	if published := r.URL.Query().Get("published"); published == "true" {
		filter["published"] = true
	}
	if featured := r.URL.Query().Get("featured"); featured == "true" {
		filter["featured"] = true
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	cursor, err := postsCollection.Find(ctx, filter, opts)
	if err != nil {
		util.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var post models.Post
		cursor.Decode(&post)

		// Obtener datos del autor
		var user models.User
		usersCollection.FindOne(ctx, bson.M{"_id": post.Author}).Decode(&user)
		post.AuthorData = &models.UserPublic{
			ID:       user.ID,
			Username: user.Username,
			Avatar:   user.Avatar,
			Bio:      user.Bio,
			Role:     user.Role,
		}

		posts = append(posts, post)
	}

	util.RespondJSON(w, http.StatusOK, posts)
}
