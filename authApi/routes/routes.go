package routes

import (
	"authentication/controllers"
	"authentication/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	router.POST("/signup", controllers.SignUP())
	router.POST("/login", controllers.Login())

	protected := router.Group("/")
	protected.Use(middlewares.Authentication())

	{
		protected.GET("/users", controllers.GetUsers())
		protected.GET("/users/:id", controllers.GetUser())
	}
}
