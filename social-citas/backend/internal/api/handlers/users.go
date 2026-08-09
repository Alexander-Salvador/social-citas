package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/social-citas/backend/internal/db"
	"github.com/social-citas/backend/internal/models"
)

// GetUser handles GET /api/v1/users/{id}
func GetUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error": "method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	id := r.PathValue("id")
	if id == "" {
		http.Error(w, `{"error": "id is required"}`, http.StatusBadRequest)
		return
	}

	user, err := getUserByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, `{"error": "user not found"}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error": "failed to get user"}`, http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(user)
}

// UpdateUserRequest represents the update user request body
type UpdateUserRequest struct {
	RealName     string `json:"real_name,omitempty"`
	AKAName      string `json:"aka_name,omitempty"`
	AKARotations int    `json:"aka_rotations,omitempty"`
	Mode         string `json:"mode,omitempty"`
}

// UpdateUser handles PUT /api/v1/users/{id}
func UpdateUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, `{"error": "method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	id := r.PathValue("id")
	if id == "" {
		http.Error(w, `{"error": "id is required"}`, http.StatusBadRequest)
		return
	}

	var req UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "invalid request body"}`, http.StatusBadRequest)
		return
	}

	// Build dynamic update query
	query := "UPDATE users SET "
	args := []interface{}{}
	updates := []string{}

	if req.RealName != "" {
		updates = append(updates, "real_name = ?")
		args = append(args, req.RealName)
	}
	if req.AKAName != "" {
		updates = append(updates, "aka_name = ?")
		args = append(args, req.AKAName)
	}
	if req.AKARotations != 0 {
		updates = append(updates, "aka_rotations = ?")
		args = append(args, req.AKARotations)
	}
	if req.Mode != "" {
		updates = append(updates, "mode = ?")
		args = append(args, req.Mode)
	}

	if len(updates) == 0 {
		http.Error(w, `{"error": "no fields to update"}`, http.StatusBadRequest)
		return
	}

	for i, u := range updates {
		if i > 0 {
			query += ", "
		}
		query += u
	}
	query += " WHERE id = ?"
	args = append(args, id)

	result, err := db.DB.Exec(query, args...)
	if err != nil {
		http.Error(w, `{"error": "failed to update user"}`, http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, `{"error": "user not found"}`, http.StatusNotFound)
		return
	}

	// Return updated user
	user, err := getUserByID(id)
	if err != nil {
		http.Error(w, `{"error": "user updated but failed to fetch"}`, http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(user)
}

// GetAllUsers handles GET /api/v1/users (returns all users for testing)
func GetAllUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error": "method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	rows, err := db.DB.Query(`
		SELECT id, dni_hash, real_name, aka_name, aka_rotations, mode, trust_score, created_at
		FROM users
	`)
	if err != nil {
		http.Error(w, `{"error": "failed to get users"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var user models.User
		var akaName sql.NullString
		var mode sql.NullString
		var trustScore sql.NullInt64
		var createdAt sql.NullTime
		err := rows.Scan(&user.ID, &user.DNIHash, &user.RealName, &akaName,
			&user.AKARotations, &mode, &trustScore, &createdAt)
		if err != nil {
			continue
		}
		if akaName.Valid {
			user.AKAName = akaName.String
		}
		if mode.Valid {
			user.Mode = mode.String
		}
		if trustScore.Valid {
			user.TrustScore = int(trustScore.Int64)
		}
		if createdAt.Valid {
			user.CreatedAt = createdAt.Time
		}
		users = append(users, user)
	}

	json.NewEncoder(w).Encode(users)
}

// TEMP DEBUG
var _ = func() int {
    // Test PathValue extraction
    return 0
}()
