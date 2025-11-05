package category

import (
	"context"
	"go-crud/models"
	"go-crud/util"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

var postsCollection *mongo.Collection

func GetCategories(w http.ResponseWriter, r *http.Request) {
	var categories []models.Category

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := categoriesCollection.Find(ctx, bson.M{})
	if err != nil {
		util.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var category models.Category
		cursor.Decode(&category)

		// Contar posts por categoría
		count, _ := postsCollection.CountDocuments(ctx, bson.M{"category": category.Name})
		category.PostCount = int(count)

		categories = append(categories, category)
	}

	util.RespondJSON(w, http.StatusOK, categories)
}
