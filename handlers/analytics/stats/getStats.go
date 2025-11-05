package stats

import (
	"context"
	"net/http"
	"time"

	"go-crud/models"
	"go-crud/util"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	usersCollection    *mongo.Collection
	postsCollection    *mongo.Collection
	commentsCollection *mongo.Collection
)

func GetStats(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	totalUsers, _ := usersCollection.CountDocuments(ctx, bson.M{})
	totalPosts, _ := postsCollection.CountDocuments(ctx, bson.M{})
	publishedPosts, _ := postsCollection.CountDocuments(ctx, bson.M{"published": true})
	totalComments, _ := commentsCollection.CountDocuments(ctx, bson.M{})
	approvedComments, _ := commentsCollection.CountDocuments(ctx, bson.M{"approved": true})

	// Posts más vistos
	opts := options.Find().SetSort(bson.D{{Key: "view_count", Value: -1}}).SetLimit(5)
	cursor, _ := postsCollection.Find(ctx, bson.M{}, opts)
	var topPosts []models.Post
	for cursor.Next(ctx) {
		var post models.Post
		cursor.Decode(&post)
		topPosts = append(topPosts, post)
	}

	stats := map[string]interface{}{
		"total_users":       totalUsers,
		"total_posts":       totalPosts,
		"published_posts":   publishedPosts,
		"total_comments":    totalComments,
		"approved_comments": approvedComments,
		"top_posts":         topPosts,
	}

	util.RespondJSON(w, http.StatusOK, stats)
}
