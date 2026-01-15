package routes

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"rescuemesh-user-service/handlers"
)

func SetupRoutes(router *gin.Engine, db *sql.DB, redisClient *redis.Client) {
	api := router.Group("/api")
	{
		// User routes
		api.GET("/users/:userId", handlers.GetUser(db, redisClient))
		api.GET("/users/:userId/location", handlers.GetUserLocation(db, redisClient))
		api.POST("/users/batch", handlers.GetUsersBatch(db, redisClient))
		api.PUT("/users/:userId/location", handlers.UpdateUserLocation(db, redisClient))
		api.POST("/users", handlers.CreateUser(db, redisClient))
		api.PUT("/users/:userId", handlers.UpdateUser(db, redisClient))
	}
}
