package main

import (
	"log"
	"os"

	"github.com/adrissh/gin-auth-api/cmd"
)

func main() {

	if len(os.Args) < 2 {
		log.Fatal("Missing command . usage go run main.go")
	}

	switch os.Args[1] {
	case "serve":
		cmd.RunServer()
	case "migrate":
		cmd.RunMigration()
	}

	// db := config.ConnectDB()

	// _, err := db.DB()
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// // config.Migrate()

	// router := gin.Default()
	// port := "3000"
	// routes.AuthRoutes(router)

	// router.Run(":" + port)

}
