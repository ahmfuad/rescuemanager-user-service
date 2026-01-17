package models

import "time"

type User struct {
	UserID      string    `json:"userId" gorm:"primaryKey;column:user_id"`
	Role        string    `json:"role" gorm:"column:role"`
	ProfileName string    `json:"-" gorm:"column:profile_name"`
	Phone       string    `json:"-" gorm:"column:phone"`
	Email       string    `json:"-" gorm:"column:email;uniqueIndex"`
	Password    string    `json:"-" gorm:"column:password"`
	Profile     Profile   `json:"profile" gorm:"-"`
	Location    Location  `json:"location" gorm:"-"`
	Status      string    `json:"status" gorm:"column:status"`
	TrustScore  float64   `json:"trustScore,omitempty" gorm:"column:trust_score"`
	CreatedAt   time.Time `json:"createdAt,omitempty" gorm:"column:created_at"`
	UpdatedAt   time.Time `json:"updatedAt,omitempty" gorm:"column:updated_at"`
}

type Profile struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Email string `json:"email"`
}

type Location struct {
	Latitude    float64   `json:"latitude"`
	Longitude   float64   `json:"longitude"`
	LastUpdated time.Time `json:"lastUpdated,omitempty"`
}

type BatchRequest struct {
	UserIDs []string `json:"userIds"`
}

type BatchResponse struct {
	Users []User `json:"users"`
}

type LocationUpdate struct {
	Latitude  float64 `json:"latitude" binding:"required"`
	Longitude float64 `json:"longitude" binding:"required"`
}
