package post

import (
	"context"
	"go-crud/util"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func LikePost(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	postID, _ := primitive.ObjectIDFromHex(params["id"])

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := postsCollection.UpdateOne(
		ctx,
		bson.M{"_id": postID},
		bson.M{"$inc": bson.M{"like_count": 1}},
	)

	if err != nil {
		util.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if result.MatchedCount == 0 {
		util.RespondError(w, http.StatusNotFound, "Post no encontrado")
		return
	}

	util.RespondJSON(w, http.StatusOK, map[string]string{"message": "Like agregado"})
}
