package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"rescuemesh-user-service/config"
	"rescuemesh-user-service/database"
	"rescuemesh-user-service/routes"
)

func main() {
	// Load configuration
	// Load configuration
	// Load configuration

	cfg := config.LoadConfig()

	// Initialize database
	db := database.InitDB(cfg)
	defer database.CloseDB(db)

	// Initialize Redis
	redisClient := database.InitRedis(cfg)
	defer redisClient.Close()

	// Setup Gin
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "user-service",
			"version": "1.0.0",
		})
	})

	// API routes
	routes.SetupRoutes(router, db, redisClient)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "3001"
	}

	log.Printf("User Service starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
