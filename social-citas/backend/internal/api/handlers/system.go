package handlers

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

// Health handles GET /health
func Health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error": "method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	fmt.Fprintln(w, "OK")
}

// TokenResponse represents a token generation response
type TokenResponse struct {
	Token  string `json:"token"`
	UserID string `json:"user_id,omitempty"`
}

// GetToken handles GET /api/v1/tokens - generates a test JWT token
func GetToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error": "method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	userID := r.URL.Query().Get("userId")

	// Generate a simple token for testing
	// NOTE: This is NOT secure for production. Use proper JWT library
	b := make([]byte, 16)
	rand.Read(b)
	token := fmt.Sprintf("tok_%s_%d", hexEncode(b), time.Now().Unix())

	resp := TokenResponse{
		Token: token,
	}
	if userID != "" {
		resp.UserID = userID
	}

	json.NewEncoder(w).Encode(resp)
}

const hexChars = "0123456789abcdef"

func hexEncodeByte(b byte) string {
	return string([]byte{hexChars[b>>4], hexChars[b&0x0f]})
}

func hexEncodeSlice(b []byte) string {
	result := make([]byte, len(b)*2)
	for i, v := range b {
		result[i*2] = hexChars[v>>4]
		result[i*2+1] = hexChars[v&0x0f]
	}
	return string(result)
}
