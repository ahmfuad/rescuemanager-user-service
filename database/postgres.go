package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
	"rescuemesh-user-service/config"
	"rescuemesh-user-service/models"
)

func InitDB(cfg *config.Config) *sql.DB {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	log.Println("Connected to PostgreSQL database")

	// Create tables
	createTables(db)

	return db
}

func createTables(db *sql.DB) {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		user_id VARCHAR(255) PRIMARY KEY,
		role VARCHAR(50) NOT NULL CHECK (role IN ('volunteer', 'victim', 'authority', 'ngo')),
		profile_name VARCHAR(255) NOT NULL,
		phone VARCHAR(20),
		email VARCHAR(255) UNIQUE,
		password VARCHAR(255),
		latitude DECIMAL(10, 8),
		longitude DECIMAL(11, 8),
		location_updated_at TIMESTAMP,
		status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
		trust_score DECIMAL(3, 2) DEFAULT 5.0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_users_location ON users(latitude, longitude);
	CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);
	CREATE INDEX IF NOT EXISTS idx_users_status ON users(status);
	CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
	`

	if _, err := db.Exec(schema); err != nil {
		log.Fatalf("Failed to create tables: %v", err)
	}

	log.Println("Database tables created successfully")

	// Insert sample data for testing
	insertSampleData(db)
}

func insertSampleData(db *sql.DB) {
	sampleUsers := []models.User{
		{
			UserID: "user-001",
			Role:   "volunteer",
			Profile: models.Profile{
				Name:  "John Doe",
				Phone: "+1234567890",
				Email: "john@example.com",
			},
			Location: models.Location{
				Latitude:  28.6139,
				Longitude: 77.2090,
			},
			Status:     "active",
			TrustScore: 8.5,
		},
		{
			UserID: "user-002",
			Role:   "victim",
			Profile: models.Profile{
				Name:  "Jane Smith",
				Phone: "+1234567891",
				Email: "jane@example.com",
			},
			Location: models.Location{
				Latitude:  28.6200,
				Longitude: 77.2100,
			},
			Status:     "active",
			TrustScore: 7.0,
		},
		{
			UserID: "user-003",
			Role:   "authority",
			Profile: models.Profile{
				Name:  "Officer Brown",
				Phone: "+1234567892",
				Email: "officer@rescue.gov",
			},
			Location: models.Location{
				Latitude:  28.6150,
				Longitude: 77.2080,
			},
			Status:     "active",
			TrustScore: 9.5,
		},
	}

	for _, user := range sampleUsers {
		query := `
		INSERT INTO users (user_id, role, profile_name, phone, email, latitude, longitude, status, trust_score)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (user_id) DO NOTHING
		`
		_, err := db.Exec(query, user.UserID, user.Role, user.Profile.Name, user.Profile.Phone,
			user.Profile.Email, user.Location.Latitude, user.Location.Longitude, user.Status, user.TrustScore)
		if err != nil {
			log.Printf("Failed to insert sample user %s: %v", user.UserID, err)
		}
	}
	log.Println("Sample users inserted")
}

func CloseDB(db *sql.DB) {
	if err := db.Close(); err != nil {
		log.Printf("Error closing database: %v", err)
	}
}
