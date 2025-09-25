package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config holds the application configuration

type Config struct {
	Port string
}

// LoadConfig loads the configuration from the .env file

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	return &Config{
		Port: port,
	}
}
