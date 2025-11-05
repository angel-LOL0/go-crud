package util

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func GetEnv(key, defaultValue string) string {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	value := os.Getenv(key)

	if value == "" {
		return defaultValue
	}

	return value
}
