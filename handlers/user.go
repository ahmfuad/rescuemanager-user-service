package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"rescuemesh-user-service/models"
)

const cacheExpiration = 5 * time.Minute

func GetUser(db *sql.DB, redisClient *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Param("userId")
		ctx := context.Background()

		// Try cache first
		cacheKey := fmt.Sprintf("user:%s", userID)
		cached, err := redisClient.Get(ctx, cacheKey).Result()
		if err == nil {
			var user models.User
			if json.Unmarshal([]byte(cached), &user) == nil {
				c.JSON(http.StatusOK, user)
				return
			}
		}

		// Query database
		var user models.User
		var locationUpdatedAt sql.NullTime
		query := `
			SELECT user_id, role, name, phone, email, latitude, longitude, 
			       location_updated_at, status, trust_score
			FROM users WHERE user_id = $1
		`
		err = db.QueryRow(query, userID).Scan(
			&user.UserID, &user.Role, &user.Profile.Name, &user.Profile.Phone,
			&user.Profile.Email, &user.Location.Latitude, &user.Location.Longitude,
			&locationUpdatedAt, &user.Status, &user.TrustScore,
		)

		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}
		if err != nil {
			log.Printf("Database error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		if locationUpdatedAt.Valid {
			user.Location.LastUpdated = locationUpdatedAt.Time
		}

		// Cache the result
		if data, err := json.Marshal(user); err == nil {
			redisClient.Set(ctx, cacheKey, data, cacheExpiration)
		}

		c.JSON(http.StatusOK, user)
	}
}

func GetUserLocation(db *sql.DB, redisClient *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Param("userId")

		var location models.Location
		var locationUpdatedAt sql.NullTime
		query := `
			SELECT latitude, longitude, location_updated_at
			FROM users WHERE user_id = $1
		`
		err := db.QueryRow(query, userID).Scan(
			&location.Latitude, &location.Longitude, &locationUpdatedAt,
		)

		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		if locationUpdatedAt.Valid {
			location.LastUpdated = locationUpdatedAt.Time
		}

		c.JSON(http.StatusOK, gin.H{
			"userId":      userID,
			"latitude":    location.Latitude,
			"longitude":   location.Longitude,
			"lastUpdated": location.LastUpdated,
		})
	}
}

func GetUsersBatch(db *sql.DB, redisClient *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.BatchRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
			return
		}

		if len(req.UserIDs) == 0 {
			c.JSON(http.StatusOK, models.BatchResponse{Users: []models.User{}})
			return
		}

		users := []models.User{}
		query := `
			SELECT user_id, role, name, phone, email, latitude, longitude, 
			       location_updated_at, status, trust_score
			FROM users WHERE user_id = ANY($1)
		`

		rows, err := db.Query(query, req.UserIDs)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}
		defer rows.Close()

		for rows.Next() {
			var user models.User
			var locationUpdatedAt sql.NullTime
			if err := rows.Scan(
				&user.UserID, &user.Role, &user.Profile.Name, &user.Profile.Phone,
				&user.Profile.Email, &user.Location.Latitude, &user.Location.Longitude,
				&locationUpdatedAt, &user.Status, &user.TrustScore,
			); err != nil {
				continue
			}
			if locationUpdatedAt.Valid {
				user.Location.LastUpdated = locationUpdatedAt.Time
			}
			users = append(users, user)
		}

		c.JSON(http.StatusOK, models.BatchResponse{Users: users})
	}
}

func UpdateUserLocation(db *sql.DB, redisClient *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Param("userId")
		var location models.LocationUpdate

		if err := c.ShouldBindJSON(&location); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
			return
		}

		query := `
			UPDATE users 
			SET latitude = $1, longitude = $2, location_updated_at = $3, updated_at = $3
			WHERE user_id = $4
		`
		now := time.Now()
		result, err := db.Exec(query, location.Latitude, location.Longitude, now, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update location"})
			return
		}

		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}

		// Invalidate cache
		ctx := context.Background()
		cacheKey := fmt.Sprintf("user:%s", userID)
		redisClient.Del(ctx, cacheKey)

		c.JSON(http.StatusOK, gin.H{
			"message":     "Location updated successfully",
			"userId":      userID,
			"latitude":    location.Latitude,
			"longitude":   location.Longitude,
			"lastUpdated": now,
		})
	}
}

func CreateUser(db *sql.DB, redisClient *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var user models.User
		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
			return
		}

		query := `
			INSERT INTO users (user_id, role, name, phone, email, latitude, longitude, status, trust_score)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			RETURNING created_at, updated_at
		`
		err := db.QueryRow(query, user.UserID, user.Role, user.Profile.Name, user.Profile.Phone,
			user.Profile.Email, user.Location.Latitude, user.Location.Longitude, user.Status, user.TrustScore).
			Scan(&user.CreatedAt, &user.UpdatedAt)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return
		}

		c.JSON(http.StatusCreated, user)
	}
}

func UpdateUser(db *sql.DB, redisClient *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Param("userId")
		var user models.User

		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
			return
		}

		query := `
			UPDATE users 
			SET name = $1, phone = $2, email = $3, status = $4, updated_at = CURRENT_TIMESTAMP
			WHERE user_id = $5
		`
		result, err := db.Exec(query, user.Profile.Name, user.Profile.Phone, user.Profile.Email, user.Status, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user"})
			return
		}

		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}

		// Invalidate cache
		ctx := context.Background()
		cacheKey := fmt.Sprintf("user:%s", userID)
		redisClient.Del(ctx, cacheKey)

		c.JSON(http.StatusOK, gin.H{"message": "User updated successfully"})
	}
}
