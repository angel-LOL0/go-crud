package category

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

var categoriesCollection *mongo.Collection

func CreateCategory(w http.ResponseWriter, r *http.Request) {
	var category models.Category
	if err := json.NewDecoder(r.Body).Decode(&category); err != nil {
		util.RespondError(w, http.StatusBadRequest, "Datos inválidos")
		return
	}

	category.Slug = util.GenerateSlug(category.Name)
	category.PostCount = 0
	category.CreatedAt = time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := categoriesCollection.InsertOne(ctx, category)
	if err != nil {
		util.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	category.ID = result.InsertedID.(primitive.ObjectID)
	util.RespondJSON(w, http.StatusCreated, category)
}
