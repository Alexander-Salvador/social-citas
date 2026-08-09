package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/social-citas/backend/internal/db"
	"github.com/social-citas/backend/internal/models"
)

// MatchWithUser represents a match with user details
type MatchWithUser struct {
	models.Match
	OtherUserID   string `json:"other_user_id"`
	OtherUserName string `json:"other_user_name"`
}

// GetMatches handles GET /api/v1/matches?userId=
func GetMatches(w http.ResponseWriter, r *http.Request) {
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
		SELECT m.id, m.user1_id, m.user2_id, m.created_at,
		       CASE WHEN m.user1_id = ? THEN m.user2_id ELSE m.user1_id END as other_id,
		       u.real_name
		FROM matches m
		JOIN users u ON u.id = CASE WHEN m.user1_id = ? THEN m.user2_id ELSE m.user1_id END
		WHERE m.user1_id = ? OR m.user2_id = ?
		ORDER BY m.created_at DESC
	`, userID, userID, userID, userID)
	if err != nil {
		http.Error(w, `{"error": "failed to get matches"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	matches := []MatchWithUser{}
	for rows.Next() {
		var m MatchWithUser
		err := rows.Scan(&m.ID, &m.User1ID, &m.User2ID, &m.CreatedAt,
			&m.OtherUserID, &m.OtherUserName)
		if err != nil {
			continue
		}
		matches = append(matches, m)
	}

	json.NewEncoder(w).Encode(matches)
}

// GetMatch handles GET /api/v1/matches/{id}
func GetMatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error": "method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	matchID := r.PathValue("id")
	if matchID == "" {
		http.Error(w, `{"error": "id is required"}`, http.StatusBadRequest)
		return
	}

	match := &models.Match{}
	err := db.DB.QueryRow(`
		SELECT id, user1_id, user2_id, created_at
		FROM matches WHERE id = ?
	`, matchID).Scan(&match.ID, &match.User1ID, &match.User2ID, &match.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, `{"error": "match not found"}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error": "failed to get match"}`, http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(match)
}
