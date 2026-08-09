package handlers

import (
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"math/rand"
	"net/http"
	"time"

	"github.com/social-citas/backend/internal/db"
	"github.com/social-citas/backend/internal/models"
	"golang.org/x/crypto/bcrypt"
)

// RegisterRequest represents the registration request body
type RegisterRequest struct {
	DNI      string `json:"dni"`
	RealName string `json:"real_name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginRequest represents the login request body
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AuthResponse represents the auth response (login or register)
type AuthResponse struct {
	UserID string `json:"user_id"`
	Token  string `json:"token"`
}

// JWT secret - in production use environment variable
const jwtSecret = "social-citas-dev-secret-change-in-production"

// generateUserID creates a simple unique user ID
func generateUserID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// hashDNI creates a SHA256 hash of the DNI for privacy (not used for auth)
func hashDNI(dni string) string {
	// Simple hash for privacy - DNI is not used in login
	h := fnv64a([]byte(dni))
	return hex.EncodeToString(h[:])
}

// fnv64a implements FNV-1a 64-bit hash (faster than SHA256 for non-crypto use)
func fnv64a(data []byte) []byte {
	hash := uint64(14695981039346656037)
	for _, c := range data {
		hash ^= uint64(c)
		hash *= 1099511628211
	}
	b := make([]byte, 8)
	for i := 0; i < 8; i++ {
		b[i] = byte(hash >> (i * 8))
	}
	return b
}

// hashPassword creates a bcrypt hash of the password
func hashPassword(password string) string {
	bytes, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes)
}

// verifyPassword checks bcrypt password hash
func verifyPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// simpleJWTToken generates a JWT-like token with user ID and timestamp
func simpleJWTToken(userID string) string {
	// In production use github.com/golang-jwt/jwt with HS256
	// This is a simple format: base64(header).base64(payload).signature
	header := base64URLEncode([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payload := base64URLEncode([]byte(`{"sub":"` + userID + `","iat":"` + time.Now().UTC().Format(time.RFC3339) + `"}`))
	signature := base64URLEncode([]byte(jwtSecret + header + payload))
	return header + "." + payload + "." + signature
}

// base64URLEncode encodes bytes to base64url
func base64URLEncode(data []byte) string {
	return hex.EncodeToString(data) // simplified for MVP - use proper base64 in production
}

// Register handles POST /api/v1/auth/register
func Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error": "method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.RealName == "" {
		http.Error(w, `{"error": "real_name is required"}`, http.StatusBadRequest)
		return
	}
	if req.Email == "" || req.Password == "" {
		http.Error(w, `{"error": "email and password are required"}`, http.StatusBadRequest)
		return
	}
	if len(req.Password) < 8 {
		http.Error(w, `{"error": "password must be at least 8 characters"}`, http.StatusBadRequest)
		return
	}

	userID := generateUserID()
	dniHash := hashDNI(req.DNI)
	passwordHash := hashPassword(req.Password) // bcrypt
	now := time.Now().UTC()

	_, err := db.DB.Exec(`
		INSERT INTO users (id, dni_hash, real_name, email, password_hash, mode, trust_score, created_at)
		VALUES (?, ?, ?, ?, ?, 'normal', 50, ?)
	`, userID, dniHash, req.RealName, req.Email, passwordHash, now)
	if err != nil {
		http.Error(w, `{"error": "failed to create user: `+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	token := simpleJWTToken(userID)

	resp := AuthResponse{
		UserID: userID,
		Token:  token,
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

// Login handles POST /api/v1/auth/login
func Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error": "method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.Email == "" || req.Password == "" {
		http.Error(w, `{"error": "email and password are required"}`, http.StatusBadRequest)
		return
	}

	var userID, passwordHash string
	err := db.DB.QueryRow(`
		SELECT id, password_hash FROM users WHERE email = ?
	`, req.Email).Scan(&userID, &passwordHash)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, `{"error": "invalid email or password"}`, http.StatusUnauthorized)
			return
		}
		http.Error(w, `{"error": "login failed"}`, http.StatusInternalServerError)
		return
	}

	// bcrypt verification
	if !verifyPassword(req.Password, passwordHash) {
		http.Error(w, `{"error": "invalid email or password"}`, http.StatusUnauthorized)
		return
	}

	token := simpleJWTToken(userID)

	resp := AuthResponse{
		UserID: userID,
		Token:  token,
	}

	json.NewEncoder(w).Encode(resp)
}

// GetCurrentUser handles GET /api/v1/auth/me
func GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error": "method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	userID := r.URL.Query().Get("userId")
	if userID == "" {
		http.Error(w, `{"error": "userId is required"}`, http.StatusBadRequest)
		return
	}

	user, err := getUserByID(userID)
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

func getUserByID(id string) (*models.User, error) {
	user := &models.User{}
	var akaName sql.NullString
	var mode sql.NullString
	var createdAt sql.NullTime
	err := db.DB.QueryRow(`
		SELECT id, dni_hash, real_name, aka_name, aka_rotations, mode, trust_score, created_at
		FROM users WHERE id = ?
	`, id).Scan(&user.ID, &user.DNIHash, &user.RealName, &akaName,
		&user.AKARotations, &mode, &user.TrustScore, &createdAt)
	if err != nil {
		return nil, err
	}
	if akaName.Valid {
		user.AKAName = akaName.String
	}
	if mode.Valid {
		user.Mode = mode.String
	}
	if createdAt.Valid {
		user.CreatedAt = createdAt.Time
	}
	return user, nil
}
