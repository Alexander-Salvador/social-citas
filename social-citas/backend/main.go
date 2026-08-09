package main

import (
	"log"
	"net/http"

	"github.com/social-citas/backend/internal/api"
	"github.com/social-citas/backend/internal/api/handlers"
	"github.com/social-citas/backend/internal/db"
)

func main() {
	// Initialize database
	if err := db.Init("/tmp/social-citas.db"); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Create router
	router := api.NewRouter()

	// Apply CORS and JSON middleware to all routes
	withCORS := func(h http.HandlerFunc) http.HandlerFunc {
		return api.CORS(api.JSONContentType(h))
	}

	// Health check (no auth required)
	router.Handle("/health", withCORS(handlers.Health))

	// API v1 routes
	v1 := "/api/v1/"

	// System routes
	router.Handle(v1+"tokens", withCORS(handlers.GetToken))

	// Auth routes
	router.Handle(v1+"auth/register", withCORS(handlers.Register))
	router.Handle(v1+"auth/login", withCORS(handlers.Login))
	router.Handle(v1+"auth/me", withCORS(handlers.GetCurrentUser))

	// User routes
	router.Handle(v1+"users", withCORS(handlers.GetAllUsers))
	router.Handle(v1+"users/{id}", withCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			handlers.UpdateUser(w, r)
		} else {
			handlers.GetUser(w, r)
		}
	}))

	// Discovery route
	router.Handle(v1+"discovery", withCORS(handlers.Discovery))

	// Swipes routes
	router.Handle(v1+"swipes", withCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			handlers.GetSwipes(w, r)
		} else {
			handlers.CreateSwipe(w, r)
		}
	}))

	// Matches routes
	router.Handle(v1+"matches", withCORS(handlers.GetMatches))
	router.Handle(v1+"matches/{id}", withCORS(handlers.GetMatch))

	// Chat routes
	router.Handle(v1+"chats/{matchId}", withCORS(handlers.GetChat))
	router.Handle(v1+"chats/{matchId}/messages", withCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			handlers.GetMessages(w, r)
		} else {
			handlers.SendMessage(w, r)
		}
	}))
	router.Handle(v1+"chats/{matchId}/read", withCORS(handlers.MarkRead))

	// KYC routes
	router.Handle(v1+"kyc/verify", withCORS(handlers.VerifyKYC))
	router.Handle(v1+"kyc/status", withCORS(handlers.GetKYCStatus))

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}
