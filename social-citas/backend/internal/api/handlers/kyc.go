package handlers

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"time"

	"github.com/social-citas/backend/internal/db"
	"github.com/social-citas/backend/internal/models"
)

// VerifyKYCRequest represents the KYC verification request body
type VerifyKYCRequest struct {
	UserID string `json:"user_id"`
	DNI    string `json:"dni"`
}

// VerifyKYCResponse represents the KYC verification response
type VerifyKYCResponse struct {
	UserID     string `json:"user_id"`
	Status     string `json:"status"`
	TrustDelta int    `json:"trust_delta"`
}

// generateID creates a simple unique ID
func generateKYCID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return time.Now().Format("20060102150405") + "-" + hexEncodeKYC(b)
}

func hexEncodeKYC(b []byte) string {
	const hexChars = "0123456789abcdef"
	result := make([]byte, len(b)*2)
	for i, v := range b {
		result[i*2] = hexChars[v>>4]
		result[i*2+1] = hexChars[v&0x0f]
	}
	return string(result)
}

// VerifyKYC handles POST /api/v1/kyc/verify
// MVP: auto-verify, just record the event
func VerifyKYC(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error": "method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var req VerifyKYCRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.UserID == "" {
		http.Error(w, `{"error": "user_id is required"}`, http.StatusBadRequest)
		return
	}

	// Verify user exists
	var exists bool
	err := db.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE id = ?)", req.UserID).Scan(&exists)
	if err != nil || !exists {
		http.Error(w, `{"error": "user not found"}`, http.StatusNotFound)
		return
	}

	// MVP: Auto-verify (trust score +10)
	trustDelta := 10
	now := time.Now().UTC()

	// Record the trust event
	eventID := generateKYCID()
	_, err = db.DB.Exec(`
		INSERT INTO trust_events (id, user_id, delta, reason, created_at)
		VALUES (?, ?, ?, 'verified_dni', ?)
	`, eventID, req.UserID, trustDelta, now)
	if err != nil {
		http.Error(w, `{"error": "failed to record trust event"}`, http.StatusInternalServerError)
		return
	}

	// Update user's trust score
	_, err = db.DB.Exec(`
		UPDATE users SET trust_score = trust_score + ? WHERE id = ?
	`, trustDelta, req.UserID)
	if err != nil {
		http.Error(w, `{"error": "failed to update trust score"}`, http.StatusInternalServerError)
		return
	}

	resp := VerifyKYCResponse{
		UserID:     req.UserID,
		Status:     "verified",
		TrustDelta: trustDelta,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

// GetKYCStatus handles GET /api/v1/kyc/status?userId=
func GetKYCStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error": "method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	userID := r.URL.Query().Get("userId")
	if userID == "" {
		http.Error(w, `{"error": "userId is required"}`, http.StatusBadRequest)
		return
	}

	// Check if user has KYC trust events
	var trustEvents []models.TrustEvent
	rows, err := db.DB.Query(`
		SELECT id, user_id, delta, reason, created_at
		FROM trust_events
		WHERE user_id = ? AND reason = 'verified_dni'
		ORDER BY created_at DESC
	`, userID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var e models.TrustEvent
			err := rows.Scan(&e.ID, &e.UserID, &e.Delta, &e.Reason, &e.CreatedAt)
			if err != nil {
				continue
			}
			trustEvents = append(trustEvents, e)
		}
	}

	status := "unverified"
	if len(trustEvents) > 0 {
		status = "verified"
	}

	// Get current trust score
	var trustScore int
	db.DB.QueryRow("SELECT trust_score FROM users WHERE id = ?", userID).Scan(&trustScore)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"user_id":      userID,
		"kyc_status":   status,
		"trust_score":  trustScore,
		"trust_events": trustEvents,
	})
}
