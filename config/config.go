package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

var (
	AppName    string
	Port       string
	DbUser     string
	DbPassword string
	DbName     string
)

func LoadConfig() {
	// Load environment variables from .env file
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// Set variables from environment
	AppName = os.Getenv("APP_NAME")
	Port = os.Getenv("PORT")
	DbUser = os.Getenv("DB_USER")
	DbPassword = os.Getenv("DB_PASSWORD")
	DbName = os.Getenv("DB_NAME")
}
