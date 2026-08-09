package handlers

import (
	"encoding/json"
	"math/rand"
	"net/http"

	"github.com/social-citas/backend/internal/db"
	"github.com/social-citas/backend/internal/models"
)

// Discovery handles GET /api/v1/discovery?userId=
// Returns blind swipe candidates (random, excluding self and already swiped)
func Discovery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error": "method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	userID := r.URL.Query().Get("userId")
	if userID == "" {
		http.Error(w, `{"error": "userId is required"}`, http.StatusBadRequest)
		return
	}

	// Get all users excluding self
	rows, err := db.DB.Query(`
		SELECT id, dni_hash, real_name, aka_name, aka_rotations, mode, trust_score, created_at
		FROM users
		WHERE id != ?
	`, userID)
	if err != nil {
		http.Error(w, `{"error": "failed to get users"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	// Get already swiped user IDs
	swipedIDs := make(map[string]bool)
	swipedRows, err := db.DB.Query(`
		SELECT swiped_id FROM swipes WHERE swiper_id = ?
	`, userID)
	if err == nil {
		defer swipedRows.Close()
		for swipedRows.Next() {
			var id string
			swipedRows.Scan(&id)
			swipedIDs[id] = true
		}
	}

	// Filter out already swiped users
	candidates := []models.User{}
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.DNIHash, &user.RealName, &user.AKAName,
			&user.AKARotations, &user.Mode, &user.TrustScore, &user.CreatedAt)
		if err != nil {
			continue
		}
		if !swipedIDs[user.ID] {
			candidates = append(candidates, user)
		}
	}

	// Shuffle candidates for blind swipe experience
	for i := range candidates {
		j := rand.Intn(i + 1)
		candidates[i], candidates[j] = candidates[j], candidates[i]
	}

	json.NewEncoder(w).Encode(candidates)
}

// GetSwipes handles GET /api/v1/swipes?userId= - Get swipe history for a user
func GetSwipes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error": "method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	userID := r.URL.Query().Get("userId")
	if userID == "" {
		http.Error(w, `{"error": "userId is required"}`, http.StatusBadRequest)
		return
	}

	rows, err := db.DB.Query(`
		SELECT id, swiper_id, swiped_id, direction, created_at
		FROM swipes
		WHERE swiper_id = ?
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		http.Error(w, `{"error": "failed to get swipes"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	swipes := []models.Swipe{}
	for rows.Next() {
		var swipe models.Swipe
		err := rows.Scan(&swipe.ID, &swipe.SwiperID, &swipe.SwipedID, &swipe.Direction, &swipe.CreatedAt)
		if err != nil {
			continue
		}
		swipes = append(swipes, swipe)
	}

	json.NewEncoder(w).Encode(swipes)
}
