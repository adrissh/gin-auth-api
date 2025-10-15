package cmd

import (
	"log"

	"github.com/adrissh/gin-auth-api/config"
	routes "github.com/adrissh/gin-auth-api/routers"
	"github.com/gin-gonic/gin"
)

func RunServer() {
	db := config.ConnectDB()

	_, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}

	router := gin.Default()
	port := "3000"
	routes.AuthRoutes(router)

	router.Run(":" + port)

}
