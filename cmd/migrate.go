package cmd

import (
	"log"

	"github.com/adrissh/gin-auth-api/config"
	"github.com/adrissh/gin-auth-api/models"
)

func RunMigration() {
	db := config.ConnectDB()

	err := db.AutoMigrate(&models.User{})
	if err != nil {
		log.Fatal("Migration Failed", err)
	}
	log.Println("Migration successfully......")
}
