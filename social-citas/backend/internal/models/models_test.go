package models

import (
	"testing"
	"time"
)

func TestUserNew(t *testing.T) {
	now := time.Now().UTC()
	user := User{
		ID:           "user123",
		DNIHash:      "abc123hash",
		RealName:     "Juan Pérez",
		AKAName:      "Juanito",
		AKARotations: 2,
		Mode:         "normal",
		TrustScore:   75,
		CreatedAt:    now,
	}

	if user.ID != "user123" {
		t.Errorf("expected ID 'user123', got %q", user.ID)
	}
	if user.DNIHash != "abc123hash" {
		t.Errorf("expected DNIHash 'abc123hash', got %q", user.DNIHash)
	}
	if user.RealName != "Juan Pérez" {
		t.Errorf("expected RealName 'Juan Pérez', got %q", user.RealName)
	}
	if user.AKAName != "Juanito" {
		t.Errorf("expected AKAName 'Juanito', got %q", user.AKAName)
	}
	if user.AKARotations != 2 {
		t.Errorf("expected AKARotations 2, got %d", user.AKARotations)
	}
	if user.Mode != "normal" {
		t.Errorf("expected Mode 'normal', got %q", user.Mode)
	}
	if user.TrustScore != 75 {
		t.Errorf("expected TrustScore 75, got %d", user.TrustScore)
	}
	if !user.CreatedAt.Equal(now) {
		t.Errorf("expected CreatedAt %v, got %v", now, user.CreatedAt)
	}
}

func TestSwipeDirection(t *testing.T) {
	tests := []struct {
		name     string
		direction string
	}{
		{"like direction", "like"},
		{"nope direction", "nope"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			swipe := Swipe{
				ID:        "swipe1",
				SwiperID:  "user1",
				SwipedID:  "user2",
				Direction: tt.direction,
				CreatedAt: time.Now().UTC(),
			}
			if swipe.Direction != tt.direction {
				t.Errorf("expected direction %q, got %q", tt.direction, swipe.Direction)
			}
			if swipe.SwiperID != "user1" {
				t.Errorf("expected SwiperID 'user1', got %q", swipe.SwiperID)
			}
			if swipe.SwipedID != "user2" {
				t.Errorf("expected SwipedID 'user2', got %q", swipe.SwipedID)
			}
		})
	}
}

func TestMatchCreation(t *testing.T) {
	now := time.Now().UTC()
	match := Match{
		ID:        "match1",
		User1ID:   "alice",
		User2ID:   "bob",
		CreatedAt: now,
	}

	if match.ID != "match1" {
		t.Errorf("expected ID 'match1', got %q", match.ID)
	}
	if match.User1ID != "alice" {
		t.Errorf("expected User1ID 'alice', got %q", match.User1ID)
	}
	if match.User2ID != "bob" {
		t.Errorf("expected User2ID 'bob', got %q", match.User2ID)
	}
	if !match.CreatedAt.Equal(now) {
		t.Errorf("expected CreatedAt %v, got %v", now, match.CreatedAt)
	}

	// Test that User1ID and User2ID are distinct
	if match.User1ID == match.User2ID {
		t.Error("User1ID and User2ID should be distinct")
	}
}

func TestChatExpiration(t *testing.T) {
	created := time.Now().UTC()
	updated := created.Add(1 * time.Hour)

	chat := Chat{
		ID:        "chat1",
		MatchID:   "match1",
		CreatedAt: created,
		UpdatedAt: updated,
	}

	if chat.ID != "chat1" {
		t.Errorf("expected ID 'chat1', got %q", chat.ID)
	}
	if chat.MatchID != "match1" {
		t.Errorf("expected MatchID 'match1', got %q", chat.MatchID)
	}
	if !chat.CreatedAt.Equal(created) {
		t.Errorf("expected CreatedAt %v, got %v", created, chat.CreatedAt)
	}
	if !chat.UpdatedAt.Equal(updated) {
		t.Errorf("expected UpdatedAt %v, got %v", updated, chat.UpdatedAt)
	}

	// UpdatedAt should be after CreatedAt (simulating message activity)
	if !chat.UpdatedAt.After(chat.CreatedAt) {
		t.Error("UpdatedAt should be after CreatedAt")
	}
}

func TestTrustEventDelta(t *testing.T) {
	now := time.Now().UTC()

	tests := []struct {
		name       string
		delta      int
		reason     string
	}{
		{"positive delta - verified DNI", 10, "verified_dni"},
		{"positive delta - premium user", 5, "premium_bonus"},
		{"negative delta - reported", -15, "reported"},
		{"negative delta - blocked", -20, "blocked"},
		{"zero delta - no change", 0, "manual_review"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := TrustEvent{
				ID:        "event1",
				UserID:    "user1",
				Delta:     tt.delta,
				Reason:    tt.reason,
				CreatedAt: now,
			}

			if event.Delta != tt.delta {
				t.Errorf("expected delta %d, got %d", tt.delta, event.Delta)
			}
			if event.Reason != tt.reason {
				t.Errorf("expected reason %q, got %q", tt.reason, event.Reason)
			}

			// Verify trust score change direction matches delta sign
			if tt.delta > 0 && event.Delta <= 0 {
				t.Error("positive delta should result in positive Delta field")
			}
			if tt.delta < 0 && event.Delta >= 0 {
				t.Error("negative delta should result in negative Delta field")
			}
		})
	}
}
