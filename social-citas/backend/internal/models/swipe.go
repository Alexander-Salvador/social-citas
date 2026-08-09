package models

import "time"

// Swipe represents a swipe action (like or pass) on another user.
type Swipe struct {
	ID        string    `json:"id"`
	SwiperID  string    `json:"swiper_id"`
	SwipedID  string    `json:"swiped_id"`
	Direction string    `json:"direction"` // 'like' | 'pass'
	CreatedAt time.Time `json:"created_at"`
}
