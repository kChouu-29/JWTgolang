package initializers

import (
	"jwtgolang/model"
	"log"
)

func SyncDB() {
	err := DB.AutoMigrate(&model.User{})
	if err != nil {
		log.Fatal("fail in ex migrate: %v", err)
	}
	log.Println("Database migrated successfully.")
}
