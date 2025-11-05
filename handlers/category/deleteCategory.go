package category

import (
	"context"
	"go-crud/util"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func DeleteCategory(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	categoryID, _ := primitive.ObjectIDFromHex(params["id"])

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := categoriesCollection.DeleteOne(ctx, bson.M{"_id": categoryID})
	if err != nil {
		util.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if result.DeletedCount == 0 {
		util.RespondError(w, http.StatusNotFound, "Categoría no encontrada")
		return
	}

	util.RespondJSON(w, http.StatusOK, map[string]string{"message": "Categoría eliminada"})
}
