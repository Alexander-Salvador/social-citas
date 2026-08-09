package db

import (
	"database/sql"
	"io/fs"
	"path/filepath"
	"testing"
)

func TestInitDB(t *testing.T) {
	// Create a temp file for testing WAL mode (memory mode doesn't support WAL)
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.db")

	// Create database with WAL mode (same as Init)
	testDB, err := sql.Open("sqlite3", tmpFile+"?_journal_mode=WAL")
	if err != nil {
		t.Fatalf("Failed to open DB: %v", err)
	}
	defer testDB.Close()

	// Verify connection works
	if err := testDB.Ping(); err != nil {
		t.Fatalf("Failed to ping DB: %v", err)
	}

	// Verify WAL mode is enabled by checking the journal_mode pragma
	var journalMode string
	err = testDB.QueryRow("PRAGMA journal_mode").Scan(&journalMode)
	if err != nil {
		t.Fatalf("Failed to query journal_mode: %v", err)
	}
	if journalMode != "wal" {
		t.Errorf("Expected WAL mode, got %q", journalMode)
	}

	// Run schema to create tables
	schema, err := fs.ReadFile(schemaFS, "schema.sql")
	if err != nil {
		t.Fatalf("Failed to read embedded schema: %v", err)
	}
	if _, err := testDB.Exec(string(schema)); err != nil {
		t.Fatalf("Failed to execute schema: %v", err)
	}
}

func TestSchemaCreation(t *testing.T) {
	// Create in-memory database
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open in-memory DB: %v", err)
	}
	defer db.Close()

	// Run schema
	schema, err := fs.ReadFile(schemaFS, "schema.sql")
	if err != nil {
		t.Fatalf("Failed to read embedded schema: %v", err)
	}
	if _, err := db.Exec(string(schema)); err != nil {
		t.Fatalf("Failed to execute schema: %v", err)
	}

	// Tables that should exist: users, swipes, matches, chats, messages, trust_events
	expectedTables := []string{
		"users",
		"swipes",
		"matches",
		"chats",
		"messages",
		"trust_events",
	}

	for _, tableName := range expectedTables {
		t.Run(tableName, func(t *testing.T) {
			var exists bool
			err := db.QueryRow(`
				SELECT EXISTS(
					SELECT 1 FROM sqlite_master
					WHERE type='table' AND name=?
				)
			`, tableName).Scan(&exists)
			if err != nil {
				t.Fatalf("Failed to check if table %q exists: %v", tableName, err)
			}
			if !exists {
				t.Errorf("Table %q was not created", tableName)
			}
		})
	}

	// Verify users table has expected columns
	t.Run("users columns", func(t *testing.T) {
		rows, err := db.Query("PRAGMA table_info(users)")
		if err != nil {
			t.Fatalf("Failed to get users table info: %v", err)
		}
		defer rows.Close()

		columns := make(map[string]bool)
		for rows.Next() {
			var cid int
			var name, ctype string
			var notnull, pk int
			var dflt_value interface{}
			rows.Scan(&cid, &name, &ctype, &notnull, &dflt_value, &pk)
			columns[name] = true
		}

		expectedCols := []string{"id", "dni_hash", "real_name", "aka_name", "aka_rotations", "mode", "trust_score", "created_at"}
		for _, col := range expectedCols {
			if !columns[col] {
				t.Errorf("users table missing column %q", col)
			}
		}
	})

	// Verify swipes table
	t.Run("swipes columns", func(t *testing.T) {
		rows, err := db.Query("PRAGMA table_info(swipes)")
		if err != nil {
			t.Fatalf("Failed to get swipes table info: %v", err)
		}
		defer rows.Close()

		columns := make(map[string]bool)
		for rows.Next() {
			var cid int
			var name, ctype string
			var notnull, pk int
			var dflt_value interface{}
			rows.Scan(&cid, &name, &ctype, &notnull, &dflt_value, &pk)
			columns[name] = true
		}

		expectedCols := []string{"id", "swiper_id", "swiped_id", "direction", "created_at"}
		for _, col := range expectedCols {
			if !columns[col] {
				t.Errorf("swipes table missing column %q", col)
			}
		}
	})

	// Verify matches table
	t.Run("matches columns", func(t *testing.T) {
		rows, err := db.Query("PRAGMA table_info(matches)")
		if err != nil {
			t.Fatalf("Failed to get matches table info: %v", err)
		}
		defer rows.Close()

		columns := make(map[string]bool)
		for rows.Next() {
			var cid int
			var name, ctype string
			var notnull, pk int
			var dflt_value interface{}
			rows.Scan(&cid, &name, &ctype, &notnull, &dflt_value, &pk)
			columns[name] = true
		}

		expectedCols := []string{"id", "user1_id", "user2_id", "created_at"}
		for _, col := range expectedCols {
			if !columns[col] {
				t.Errorf("matches table missing column %q", col)
			}
		}
	})

	// Verify chats table
	t.Run("chats columns", func(t *testing.T) {
		rows, err := db.Query("PRAGMA table_info(chats)")
		if err != nil {
			t.Fatalf("Failed to get chats table info: %v", err)
		}
		defer rows.Close()

		columns := make(map[string]bool)
		for rows.Next() {
			var cid int
			var name, ctype string
			var notnull, pk int
			var dflt_value interface{}
			rows.Scan(&cid, &name, &ctype, &notnull, &dflt_value, &pk)
			columns[name] = true
		}

		expectedCols := []string{"id", "match_id", "created_at", "updated_at"}
		for _, col := range expectedCols {
			if !columns[col] {
				t.Errorf("chats table missing column %q", col)
			}
		}
	})

	// Verify messages table
	t.Run("messages columns", func(t *testing.T) {
		rows, err := db.Query("PRAGMA table_info(messages)")
		if err != nil {
			t.Fatalf("Failed to get messages table info: %v", err)
		}
		defer rows.Close()

		columns := make(map[string]bool)
		for rows.Next() {
			var cid int
			var name, ctype string
			var notnull, pk int
			var dflt_value interface{}
			rows.Scan(&cid, &name, &ctype, &notnull, &dflt_value, &pk)
			columns[name] = true
		}

		expectedCols := []string{"id", "chat_id", "sender_id", "content", "read", "created_at"}
		for _, col := range expectedCols {
			if !columns[col] {
				t.Errorf("messages table missing column %q", col)
			}
		}
	})

	// Verify trust_events table
	t.Run("trust_events columns", func(t *testing.T) {
		rows, err := db.Query("PRAGMA table_info(trust_events)")
		if err != nil {
			t.Fatalf("Failed to get trust_events table info: %v", err)
		}
		defer rows.Close()

		columns := make(map[string]bool)
		for rows.Next() {
			var cid int
			var name, ctype string
			var notnull, pk int
			var dflt_value interface{}
			rows.Scan(&cid, &name, &ctype, &notnull, &dflt_value, &pk)
			columns[name] = true
		}

		expectedCols := []string{"id", "user_id", "delta", "reason", "created_at"}
		for _, col := range expectedCols {
			if !columns[col] {
				t.Errorf("trust_events table missing column %q", col)
			}
		}
	})
}
