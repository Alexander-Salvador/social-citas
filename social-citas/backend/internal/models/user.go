package models

import "time"

// User represents a user profile in the dating app.
type User struct {
	ID           string    `json:"id"`
	DNIHash      string    `json:"dni_hash"`
	RealName     string    `json:"real_name"`
	Email        string    `json:"email,omitempty"`
	PasswordHash string    `json:"-"` // never expose in JSON
	AKAName      string    `json:"aka_name"`
	AKARotations int       `json:"aka_rotations"`
	Mode         string    `json:"mode"` // 'normal' | 'anonymous'
	TrustScore   int       `json:"trust_score"`
	CreatedAt    time.Time `json:"created_at"`
}
