package initializers

import (
	"log"

	"github.com/joho/godotenv"
)

func LoadEnv() {
	err := godotenv.Load("initializers/.env")
	if err != nil {
		log.Fatal("Error load env", err)
	}
}
