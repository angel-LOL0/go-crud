package database

import (
	"context"
	"log"
	"time"

	"go-crud/util"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	client               *mongo.Client
	usersCollection      *mongo.Collection
	postsCollection      *mongo.Collection
	commentsCollection   *mongo.Collection
	categoriesCollection *mongo.Collection
)

// Conectar a MongoDB
func ConnectDB() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mongoURI := util.GetEnv("MONGODB_URI", "mongodb://localhost:27017")
	var err error
	client, err = mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatal(err)
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("✅ Conectado a MongoDB")
	db := client.Database("blog")
	usersCollection = db.Collection("users")
	postsCollection = db.Collection("posts")
	commentsCollection = db.Collection("comments")
	categoriesCollection = db.Collection("categories")

	// Crear índices
	createIndexes()
}

func createIndexes() {
	ctx := context.Background()

	// Índice único para email
	usersCollection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	})

	// Índice único para username
	usersCollection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "username", Value: 1}},
		Options: options.Index().SetUnique(true),
	})

	// Índice para slug de posts
	postsCollection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "slug", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
}
