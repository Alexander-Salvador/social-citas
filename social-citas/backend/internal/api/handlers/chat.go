package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/social-citas/backend/internal/db"
	"github.com/social-citas/backend/internal/models"
)

// ChatResponse represents a chat with the other user's info
type ChatResponse struct {
	Chat         models.Chat `json:"chat"`
	OtherUserID  string      `json:"other_user_id"`
	OtherUserName string     `json:"other_user_name"`
	LastMessage  *models.Message `json:"last_message,omitempty"`
}

// GetChat handles GET /api/v1/chats/{matchId}
func GetChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error": "method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	matchID := r.PathValue("matchId")
	if matchID == "" {
		http.Error(w, `{"error": "matchId is required"}`, http.StatusBadRequest)
		return
	}

	// Get chat by match ID
	chat := &models.Chat{}
	err := db.DB.QueryRow(`
		SELECT id, match_id, created_at, updated_at
		FROM chats WHERE match_id = ?
	`, matchID).Scan(&chat.ID, &chat.MatchID, &chat.CreatedAt, &chat.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, `{"error": "chat not found for this match"}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error": "failed to get chat"}`, http.StatusInternalServerError)
		return
	}

	// Get the other user in the match
	var otherID string
	err = db.DB.QueryRow(`
		SELECT CASE WHEN user1_id = (
			SELECT user1_id FROM matches WHERE id = ?
		) THEN user2_id ELSE user1_id END
		FROM matches WHERE id = ?
	`, matchID, matchID).Scan(&otherID)
	if err != nil {
		http.Error(w, `{"error": "failed to get match participants"}`, http.StatusInternalServerError)
		return
	}

	var otherName string
	db.DB.QueryRow("SELECT real_name FROM users WHERE id = ?", otherID).Scan(&otherName)

	// Get last message
	var lastMsg models.Message
	err = db.DB.QueryRow(`
		SELECT id, chat_id, sender_id, content, read, created_at
		FROM messages WHERE chat_id = ?
		ORDER BY created_at DESC LIMIT 1
	`, chat.ID).Scan(&lastMsg.ID, &lastMsg.ChatID, &lastMsg.SenderID,
		&lastMsg.Content, &lastMsg.Read, &lastMsg.CreatedAt)

	resp := ChatResponse{
		Chat:          *chat,
		OtherUserID:   otherID,
		OtherUserName: otherName,
	}
	if err == nil {
		resp.LastMessage = &lastMsg
	}

	json.NewEncoder(w).Encode(resp)
}

// MessageRequest represents the send message request body
type MessageRequest struct {
	SenderID string `json:"sender_id"`
	Content  string `json:"content"`
}

// SendMessage handles POST /api/v1/chats/{matchId}/messages
func SendMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error": "method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	matchID := r.PathValue("matchId")
	if matchID == "" {
		http.Error(w, `{"error": "matchId is required"}`, http.StatusBadRequest)
		return
	}

	var req MessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.SenderID == "" || req.Content == "" {
		http.Error(w, `{"error": "sender_id and content are required"}`, http.StatusBadRequest)
		return
	}

	// Get chat for this match
	var chatID string
	err := db.DB.QueryRow("SELECT id FROM chats WHERE match_id = ?", matchID).Scan(&chatID)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, `{"error": "chat not found for this match"}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error": "failed to get chat"}`, http.StatusInternalServerError)
		return
	}

	// Create message
	msgID := generateID()
	now := time.Now().UTC()

	_, err = db.DB.Exec(`
		INSERT INTO messages (id, chat_id, sender_id, content, read, created_at)
		VALUES (?, ?, ?, ?, 0, ?)
	`, msgID, chatID, req.SenderID, req.Content, now)
	if err != nil {
		http.Error(w, `{"error": "failed to send message"}`, http.StatusInternalServerError)
		return
	}

	// Update chat's updated_at
	db.DB.Exec("UPDATE chats SET updated_at = ? WHERE id = ?", now, chatID)

	msg := &models.Message{
		ID:        msgID,
		ChatID:    chatID,
		SenderID:  req.SenderID,
		Content:   req.Content,
		Read:      false,
		CreatedAt: now,
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(msg)
}

// GetMessages handles GET /api/v1/chats/{matchId}/messages
func GetMessages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error": "method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	matchID := r.PathValue("matchId")
	if matchID == "" {
		http.Error(w, `{"error": "matchId is required"}`, http.StatusBadRequest)
		return
	}

	// Get chat for this match
	var chatID string
	err := db.DB.QueryRow("SELECT id FROM chats WHERE match_id = ?", matchID).Scan(&chatID)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, `{"error": "chat not found for this match"}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error": "failed to get chat"}`, http.StatusInternalServerError)
		return
	}

	rows, err := db.DB.Query(`
		SELECT id, chat_id, sender_id, content, read, created_at
		FROM messages WHERE chat_id = ?
		ORDER BY created_at ASC
	`, chatID)
	if err != nil {
		http.Error(w, `{"error": "failed to get messages"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	messages := []models.Message{}
	for rows.Next() {
		var msg models.Message
		err := rows.Scan(&msg.ID, &msg.ChatID, &msg.SenderID, &msg.Content, &msg.Read, &msg.CreatedAt)
		if err != nil {
			continue
		}
		messages = append(messages, msg)
	}

	json.NewEncoder(w).Encode(messages)
}

// MarkReadRequest represents the mark read request body
type MarkReadRequest struct {
	UserID string `json:"user_id"`
}

// MarkRead handles POST /api/v1/chats/{matchId}/read
func MarkRead(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error": "method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	matchID := r.PathValue("matchId")
	if matchID == "" {
		http.Error(w, `{"error": "matchId is required"}`, http.StatusBadRequest)
		return
	}

	var req MarkReadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.UserID == "" {
		http.Error(w, `{"error": "user_id is required"}`, http.StatusBadRequest)
		return
	}

	// Get chat for this match
	var chatID string
	err := db.DB.QueryRow("SELECT id FROM chats WHERE match_id = ?", matchID).Scan(&chatID)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, `{"error": "chat not found for this match"}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error": "failed to get chat"}`, http.StatusInternalServerError)
		return
	}

	// Mark all messages from the other user as read
	_, err = db.DB.Exec(`
		UPDATE messages SET read = 1
		WHERE chat_id = ? AND sender_id != ? AND read = 0
	`, chatID, req.UserID)
	if err != nil {
		http.Error(w, `{"error": "failed to mark messages as read"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
