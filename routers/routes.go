package routes

import (
	"github.com/adrissh/gin-auth-api/handlers"
	"github.com/gin-gonic/gin"
)

func AuthRoutes(r *gin.Engine) {

	api := r.Group("/api/v1")
	auth := api.Group("/auth")
	{
		auth.POST("/register", handlers.RegisterUser)
		auth.POST("/login", handlers.AuthHandler)
	}

}
