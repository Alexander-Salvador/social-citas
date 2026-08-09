package models

import "time"

// TrustEvent records trust score changes and verification events.
type TrustEvent struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Delta     int       `json:"delta"`       // positive or negative change
	Reason    string    `json:"reason"`      // 'verified_dni' | 'reported' | 'blocked' | etc.
	CreatedAt time.Time `json:"created_at"`
}
