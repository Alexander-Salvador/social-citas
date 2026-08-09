package handlers

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"time"

	"github.com/social-citas/backend/internal/db"
)

// SwipeRequest represents the swipe request body
type SwipeRequest struct {
	SwiperID  string `json:"swiper_id"`
	TargetID  string `json:"target_id"`
	Direction string `json:"direction"` // 'like' or 'nope'
}

// SwipeResponse represents the swipe response
type SwipeResponse struct {
	SwipeID   string `json:"swipe_id"`
	Direction string `json:"direction"`
	MatchID   string `json:"match_id,omitempty"` // present if it's a mutual like
}

// generateID creates a simple unique ID
func generateID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return time.Now().Format("20060102150405") + "-" + hexEncode(b)
}

func hexEncode(b []byte) string {
	const hexChars = "0123456789abcdef"
	result := make([]byte, len(b)*2)
	for i, v := range b {
		result[i*2] = hexChars[v>>4]
		result[i*2+1] = hexChars[v&0x0f]
	}
	return string(result)
}

// CreateSwipe handles POST /api/v1/swipes
// If both users like each other, creates a match
func CreateSwipe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error": "method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var req SwipeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.SwiperID == "" || req.TargetID == "" || req.Direction == "" {
		http.Error(w, `{"error": "swiper_id, target_id, and direction are required"}`, http.StatusBadRequest)
		return
	}

	if req.Direction != "like" && req.Direction != "nope" {
		http.Error(w, `{"error": "direction must be 'like' or 'nope'"}`, http.StatusBadRequest)
		return
	}

	// Check if already swiped
	var exists bool
	err := db.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM swipes WHERE swiper_id = ? AND swiped_id = ?)",
		req.SwiperID, req.TargetID).Scan(&exists)
	if err != nil {
		http.Error(w, `{"error": "database error"}`, http.StatusInternalServerError)
		return
	}
	if exists {
		http.Error(w, `{"error": "already swiped this user"}`, http.StatusConflict)
		return
	}

	swipeID := generateID()
	now := time.Now().UTC()

	// Record the swipe
	_, err = db.DB.Exec(`
		INSERT INTO swipes (id, swiper_id, swiped_id, direction, created_at)
		VALUES (?, ?, ?, ?, ?)
	`, swipeID, req.SwiperID, req.TargetID, req.Direction, now)
	if err != nil {
		http.Error(w, `{"error": "failed to record swipe"}`, http.StatusInternalServerError)
		return
	}

	resp := SwipeResponse{
		SwipeID:   swipeID,
		Direction: req.Direction,
	}

	// If it's a "like", check if the other user already liked us
	if req.Direction == "like" {
		var reverseSwipe string
		err := db.DB.QueryRow(`
			SELECT direction FROM swipes
			WHERE swiper_id = ? AND swiped_id = ? AND direction = 'like'
		`, req.TargetID, req.SwiperID).Scan(&reverseSwipe)

		if err == nil && reverseSwipe == "like" {
			// Mutual like! Create a match
			matchID := generateID()
			_, err = db.DB.Exec(`
				INSERT INTO matches (id, user1_id, user2_id, created_at)
				VALUES (?, ?, ?, ?)
			`, matchID, req.SwiperID, req.TargetID, now)
			if err == nil {
				// Also create a chat for this match
				chatID := generateID()
				db.DB.Exec(`
					INSERT INTO chats (id, match_id, created_at, updated_at)
					VALUES (?, ?, ?, ?)
				`, chatID, matchID, now, now)

				resp.MatchID = matchID
			}
		}
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}
