package main

import (
	"authentication/helpers"
	"authentication/routes"
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET is not set in .env")
	}
	helpers.SetJWTKey(jwtSecret)

	r := gin.Default()

	routes.SetupRoutes(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}

	r.Run(":" + port)
	log.Println("server is running on port:", port)
}
