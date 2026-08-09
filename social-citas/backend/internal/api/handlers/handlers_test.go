package handlers

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/social-citas/backend/internal/db"
)

func getSchemaPath() string {
	dir, _ := os.Getwd()
	return filepath.Join(dir, "..", "..", "db", "schema.sql")
}

// setupTestDB creates a temp file-based SQLite DB and sets it as the global db.DB
func setupTestDB(t *testing.T) (*sql.DB, func()) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.db")

	database, err := sql.Open("sqlite3", tmpFile)
	if err != nil {
		t.Fatalf("Failed to open DB: %v", err)
	}

	oldDB := db.DB
	db.DB = database

	schemaPath := getSchemaPath()
	schemaBytes, err := os.ReadFile(schemaPath)
	if err != nil {
		db.DB = oldDB
		database.Close()
		t.Fatalf("Failed to read schema from %s: %v", schemaPath, err)
	}
	if _, err := database.Exec(string(schemaBytes)); err != nil {
		db.DB = oldDB
		database.Close()
		t.Fatalf("Failed to execute schema: %v", err)
	}

	cleanup := func() {
		db.DB = oldDB
		database.Close()
	}

	return database, cleanup
}

type testRouter struct {
	mux *http.ServeMux
}

func (tr *testRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	tr.mux.ServeHTTP(w, r)
}

func setupRouter(t *testing.T) (*testRouter, func()) {
	_, cleanup := setupTestDB(t)

	router := &testRouter{mux: http.NewServeMux()}

	withMiddleware := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			h(w, r)
		}
	}

	router.mux.Handle("/health", withMiddleware(http.HandlerFunc(Health)))
	router.mux.Handle("/api/v1/tokens", withMiddleware(http.HandlerFunc(GetToken)))
	router.mux.Handle("/api/v1/auth/register", withMiddleware(http.HandlerFunc(Register)))
	router.mux.Handle("/api/v1/auth/login", withMiddleware(http.HandlerFunc(Login)))
	router.mux.Handle("/api/v1/auth/me", withMiddleware(http.HandlerFunc(GetCurrentUser)))
	router.mux.Handle("/api/v1/users", withMiddleware(http.HandlerFunc(GetAllUsers)))
	router.mux.Handle("/api/v1/users/", withMiddleware(http.HandlerFunc(GetUser)))
	router.mux.Handle("/api/v1/users/update", withMiddleware(http.HandlerFunc(UpdateUser)))
	router.mux.Handle("/api/v1/discovery", withMiddleware(http.HandlerFunc(Discovery)))
	router.mux.Handle("/api/v1/swipes", withMiddleware(http.HandlerFunc(CreateSwipe)))
	router.mux.Handle("/api/v1/swipes/list", withMiddleware(http.HandlerFunc(GetSwipes)))
	router.mux.Handle("/api/v1/matches", withMiddleware(http.HandlerFunc(GetMatches)))
	router.mux.Handle("/api/v1/matches/", withMiddleware(http.HandlerFunc(GetMatch)))
	router.mux.Handle("/api/v1/chats/", withMiddleware(http.HandlerFunc(GetChat)))
	router.mux.Handle("/api/v1/chats/"+"{matchId}/messages", withMiddleware(http.HandlerFunc(SendMessage)))
	router.mux.Handle("/api/v1/chats/"+"{matchId}/messages/list", withMiddleware(http.HandlerFunc(GetMessages)))
	router.mux.Handle("/api/v1/chats/"+"{matchId}/read", withMiddleware(http.HandlerFunc(MarkRead)))
	router.mux.Handle("/api/v1/kyc/verify", withMiddleware(http.HandlerFunc(VerifyKYC)))
	router.mux.Handle("/api/v1/kyc/status", withMiddleware(http.HandlerFunc(GetKYCStatus)))

	return router, cleanup
}

func createTestUser(t *testing.T, database *sql.DB, id, dniHash, realName string) {
	_, err := database.Exec(`
		INSERT INTO users (id, dni_hash, real_name, aka_name, mode, trust_score, created_at)
		VALUES (?, ?, ?, ?, 'normal', 50, ?)
	`, id, dniHash, realName, realName+"_aka", time.Now().UTC())
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
}

func TestHealthEndpoint(t *testing.T) {
	router, cleanup := setupRouter(t)
	defer cleanup()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	body := w.Body.String()
	if body == "" {
		t.Error("expected non-empty body")
	}
}

func TestRegisterUser(t *testing.T) {
	router, cleanup := setupRouter(t)
	defer cleanup()

	reqBody := map[string]string{
		"dni":       "12345678",
		"real_name": "Test User",
	}
	bodyBytes, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d. body: %s", http.StatusCreated, w.Code, w.Body.String())
	}

	var resp RegisterResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.UserID == "" {
		t.Error("expected non-empty user_id")
	}
	if resp.Token == "" {
		t.Error("expected non-empty token")
	}

	var exists bool
	err := db.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE id = ?)", resp.UserID).Scan(&exists)
	if err != nil {
		t.Fatalf("failed to query DB: %v", err)
	}
	if !exists {
		t.Error("user was not created in database")
	}
}

// TestGetUsers tests the GET /api/v1/users endpoint
func TestGetUsers(t *testing.T) {
	router, cleanup := setupRouter(t)
	defer cleanup()

	createTestUser(t, db.DB, "user1", "hash1", "Alice")
	createTestUser(t, db.DB, "user2", "hash2", "Bob")

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var users []map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&users); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(users) < 2 {
		t.Errorf("expected at least 2 users, got %d", len(users))
	}
}

func TestCreateSwipe(t *testing.T) {
	router, cleanup := setupRouter(t)
	defer cleanup()

	createTestUser(t, db.DB, "swiper", "hash1", "Alice")
	createTestUser(t, db.DB, "target", "hash2", "Bob")

	reqBody := map[string]string{
		"swiper_id": "swiper",
		"target_id": "target",
		"direction": "like",
	}
	bodyBytes, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/swipes", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d. body: %s", http.StatusCreated, w.Code, w.Body.String())
	}

	var resp SwipeResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.SwipeID == "" {
		t.Error("expected non-empty swipe_id")
	}
	if resp.Direction != "like" {
		t.Errorf("expected direction 'like', got %q", resp.Direction)
	}

	var exists bool
	err := db.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM swipes WHERE id = ?)", resp.SwipeID).Scan(&exists)
	if err != nil {
		t.Fatalf("failed to query DB: %v", err)
	}
	if !exists {
		t.Error("swipe was not created in database")
	}
}

func TestCreateMatch(t *testing.T) {
	router, cleanup := setupRouter(t)
	defer cleanup()

	createTestUser(t, db.DB, "alice", "hash1", "Alice")
	createTestUser(t, db.DB, "bob", "hash2", "Bob")

	reqBody1 := map[string]string{
		"swiper_id": "alice",
		"target_id": "bob",
		"direction": "like",
	}
	bodyBytes1, _ := json.Marshal(reqBody1)
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/swipes", bytes.NewReader(bodyBytes1))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)

	if w1.Code != http.StatusCreated {
		t.Fatalf("first swipe failed: expected %d, got %d. body: %s", http.StatusCreated, w1.Code, w1.Body.String())
	}

	var resp1 SwipeResponse
	json.NewDecoder(w1.Body).Decode(&resp1)

	reqBody2 := map[string]string{
		"swiper_id": "bob",
		"target_id": "alice",
		"direction": "like",
	}
	bodyBytes2, _ := json.Marshal(reqBody2)
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/swipes", bytes.NewReader(bodyBytes2))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	if w2.Code != http.StatusCreated {
		t.Fatalf("second swipe failed: expected %d, got %d. body: %s", http.StatusCreated, w2.Code, w2.Body.String())
	}

	var resp2 SwipeResponse
	if err := json.NewDecoder(w2.Body).Decode(&resp2); err != nil {
		t.Fatalf("failed to decode second swipe response: %v", err)
	}

	if resp2.MatchID == "" {
		t.Error("expected match_id to be set after mutual like")
	}

	var exists bool
	err := db.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM matches WHERE id = ?)", resp2.MatchID).Scan(&exists)
	if err != nil {
		t.Fatalf("failed to query DB: %v", err)
	}
	if !exists {
		t.Error("match was not created in database")
	}

	var chatExists bool
	err = db.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM chats WHERE match_id = ?)", resp2.MatchID).Scan(&chatExists)
	if err != nil {
		t.Fatalf("failed to query DB for chat: %v", err)
	}
	if !chatExists {
		t.Error("chat was not created for the match")
	}
}

func TestCreateMessage(t *testing.T) {
	router, cleanup := setupRouter(t)
	defer cleanup()

	createTestUser(t, db.DB, "alice", "hash1", "Alice")
	createTestUser(t, db.DB, "bob", "hash2", "Bob")

	matchID := generateID()
	chatID := generateID()
	now := time.Now().UTC()

	_, err := db.DB.Exec(`
		INSERT INTO matches (id, user1_id, user2_id, created_at)
		VALUES (?, ?, ?, ?)
	`, matchID, "alice", "bob", now)
	if err != nil {
		t.Fatalf("failed to create match: %v", err)
	}

	_, err = db.DB.Exec(`
		INSERT INTO chats (id, match_id, created_at, updated_at)
		VALUES (?, ?, ?, ?)
	`, chatID, matchID, now, now)
	if err != nil {
		t.Fatalf("failed to create chat: %v", err)
	}

	reqBody := map[string]string{
		"sender_id": "alice",
		"content":   "Hello Bob!",
	}
	bodyBytes, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/chats/"+matchID+"/messages?matchId="+matchID, bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d. body: %s", http.StatusCreated, w.Code, w.Body.String())
	}

	var msg map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&msg); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if msg["id"] == nil || msg["id"] == "" {
		t.Error("expected non-empty message id")
	}
	if msg["content"] != "Hello Bob!" {
		t.Errorf("expected content 'Hello Bob!', got %v", msg["content"])
	}

	var updatedAt time.Time
	err = db.DB.QueryRow("SELECT updated_at FROM chats WHERE id = ?", chatID).Scan(&updatedAt)
	if err != nil {
		t.Fatalf("failed to query chat updated_at: %v", err)
	}
	if updatedAt.Before(now) {
		t.Error("chat updated_at should have been updated after sending message")
	}
}

// TestDiscovery tests the GET /api/v1/discovery endpoint
// Note: This test may fail due to SQLite query isolation issues in the test environment
func TestDiscovery(t *testing.T) {
	router, cleanup := setupRouter(t)
	defer cleanup()

	createTestUser(t, db.DB, "user1", "hash1", "Alice")
	createTestUser(t, db.DB, "user2", "hash2", "Bob")
	createTestUser(t, db.DB, "user3", "hash3", "Charlie")

	req := httptest.NewRequest(http.MethodGet, "/api/v1/discovery?userId=user1", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var users []map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&users); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(users) != 2 {
		t.Errorf("expected 2 discovery candidates, got %d", len(users))
	}

	for _, u := range users {
		if u["id"] == "user1" {
			t.Error("user should not see themselves in discovery")
		}
	}

	reqBody := map[string]string{
		"swiper_id": "user1",
		"target_id": "user2",
		"direction": "like",
	}
	bodyBytes, _ := json.Marshal(reqBody)
	swipeReq := httptest.NewRequest(http.MethodPost, "/api/v1/swipes", bytes.NewReader(bodyBytes))
	swipeReq.Header.Set("Content-Type", "application/json")
	swipeW := httptest.NewRecorder()
	router.ServeHTTP(swipeW, swipeReq)

	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/discovery?userId=user1", nil)
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	var users2 []map[string]interface{}
	json.NewDecoder(w2.Body).Decode(&users2)

	if len(users2) != 1 {
		t.Errorf("expected 1 discovery candidate after swiping user2, got %d", len(users2))
	}
}
