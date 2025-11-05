package util

import (
	"strings"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GenerateSlug(title string) string {
	slug := strings.ToLower(title)
	slug = strings.ReplaceAll(slug, " ", "-")
	return slug + "-" + primitive.NewObjectID().Hex()[:6]
}
