package main

import (
	"log"
	"os"
	"tantei-ng/db"
	"tantei-ng/jsonwebtoken"
	"tantei-ng/middlewares"
	"tantei-ng/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	jsonwebtoken.GenerateKeyPairs()

	db.DbConnect()

	// EDIT THIS AIGHT
	// gin.SetMode(gin.ReleaseMode)

	router := gin.Default()

	corsConfig := cors.New(cors.Config{
		AllowOrigins:     []string{"http://127.0.0.1:5173", "http://localhost:5173", "https://tantei-ng-fe.vercel.app", "http://192.168.18.16:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "withCredentials"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	})

	router.Use(corsConfig)

	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Welcome to Tantei Ng Backend!",
		})
	})

	requiresAuthRouter := router.Group("/")

	requiresAuthRouter.Use(middlewares.AuthenticateJWT())

	routes.RequiresAuthRoutes(requiresAuthRouter)

	// routes.WordRoutes(router)
	routes.NgSetRoutes(router)

	err := godotenv.Load()
	if err != nil {
		log.Println("Godotenv failed to load!")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	router.Run(":" + port)
}
