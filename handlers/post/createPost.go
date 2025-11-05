package post

import (
	"context"
	"encoding/json"
	"go-crud/models"
	"go-crud/util"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func CreatePost(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value("user").(*models.Claims)

	var post models.Post
	if err := json.NewDecoder(r.Body).Decode(&post); err != nil {
		util.RespondError(w, http.StatusBadRequest, "Datos inválidos")
		return
	}

	authorID, _ := primitive.ObjectIDFromHex(claims.UserID)
	post.Author = authorID
	post.Slug = util.GenerateSlug(post.Title)
	post.CreatedAt = time.Now()
	post.UpdatedAt = time.Now()
	post.ViewCount = 0
	post.LikeCount = 0

	if post.Published {
		now := time.Now()
		post.PublishedAt = &now
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := postsCollection.InsertOne(ctx, post)
	if err != nil {
		util.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	post.ID = result.InsertedID.(primitive.ObjectID)
	util.RespondJSON(w, http.StatusCreated, post)
}
