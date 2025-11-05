package comment

import (
	"context"
	"go-crud/util"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func ApproveComment(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	commentID, _ := primitive.ObjectIDFromHex(params["id"])

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := commentsCollection.UpdateOne(
		ctx,
		bson.M{"_id": commentID},
		bson.M{"$set": bson.M{"approved": true}},
	)

	if err != nil {
		util.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if result.MatchedCount == 0 {
		util.RespondError(w, http.StatusNotFound, "Comentario no encontrado")
		return
	}

	util.RespondJSON(w, http.StatusOK, map[string]string{"message": "Comentario aprobado"})
}
