package config

import (
	"log"

	"github.com/adrissh/gin-auth-api/models"
)

func Migrate() {
	db := ConnectDB()

	err := db.AutoMigrate(&models.User{})
	if err != nil {
		log.Fatal("Migration Failed", err)
	}
	log.Println("Migration successfully......")
}
