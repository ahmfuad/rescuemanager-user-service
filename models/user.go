package models

import "time"

type User struct {
	UserID     string   `json:"userId"`
	Role       string   `json:"role"`
	Profile    Profile  `json:"profile"`
	Location   Location `json:"location"`
	Status     string   `json:"status"`
	TrustScore float64  `json:"trustScore,omitempty"`
	CreatedAt  string   `json:"createdAt,omitempty"`
	UpdatedAt  string   `json:"updatedAt,omitempty"`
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
