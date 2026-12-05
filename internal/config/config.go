package config

import (
	"github.com/joho/godotenv"
	"log"
)

// Load reads the .env file (if present) and makes the variables available.
// Note: Load() only reads the default .env file; custom env files should be loaded before calling this.
func Load() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using existing environment variables")
	}
}
