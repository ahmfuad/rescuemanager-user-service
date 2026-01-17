package routes

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"rescuemesh-user-service/handlers"
	"rescuemesh-user-service/middleware"
)

func SetupRoutes(router *gin.Engine, db *sql.DB, redisClient *redis.Client) {
	// Create GORM DB instance for auth handlers
	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	if err != nil {
		panic("failed to create gorm db instance")
	}

	// Auth handler
	authHandler := handlers.NewAuthHandler(gormDB)

	api := router.Group("/api")
	{
		// Auth routes (public)
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/logout", authHandler.Logout)
			auth.GET("/me", middleware.AuthMiddleware(), authHandler.GetCurrentUser) // Protected route
		}

		// User routes
		api.GET("/users/:userId", handlers.GetUser(db, redisClient))
		api.GET("/users/:userId/location", handlers.GetUserLocation(db, redisClient))
		api.POST("/users/batch", handlers.GetUsersBatch(db, redisClient))
		api.PUT("/users/:userId/location", handlers.UpdateUserLocation(db, redisClient))
		api.POST("/users", handlers.CreateUser(db, redisClient))
		api.PUT("/users/:userId", handlers.UpdateUser(db, redisClient))
	}
}
