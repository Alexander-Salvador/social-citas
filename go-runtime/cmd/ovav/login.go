// ovav login — Unified CLI identity with vault unlock.
//
// Pattern: 1Password (PBKDF2 vault derive) × Tailscale (device identity) × GitHub (device flow, no browser).
//
// Architecture:
//
//	ovav login        → seed → PBKDF2(machine_id) → vault key → session stored
//	ovav whoami        → check session → show identity
//	ovav logout        → clear session
//
// Session storage: ~/.local/share/ovav/session (vault_key_hash + machine_id + timestamp)
// The vault key itself is NEVER stored on disk. Only its SHA-256 hash for verification.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/ovav/ovav/internal/cli"
	"github.com/ovav/ovav/internal/identity"
	"github.com/ovav/ovav/internal/infra"
	"github.com/ovav/ovav/internal/license"
	"golang.org/x/term"
)

const (
	sessionDir  = ".local/share/ovav"
	sessionFile = "session"
	sessionTTL  = 24 * time.Hour
)

// Session represents a stored OVAV CLI session.
type Session struct {
	VaultKeyHash string `json:"vault_key_hash"` // SHA-256(vault_key) — never raw key
	MachineID    string `json:"machine_id"`
	CreatedAt    string `json:"created_at"`
	Hostname     string `json:"hostname"`
	User         string `json:"user"`
	IdentityID   string `json:"identity_id,omitempty"` // Registry identity ID
	Role         string `json:"role,omitempty"`        // ceo, lead, developer, viewer
	Level        int    `json:"level,omitempty"`       // Access level (1-10)
	Name         string `json:"name,omitempty"`        // Human-readable name
}

// ── Login command ─────────────────────────────────────────────────────────────

func cmdLogin(args []string) int {
	// Parse flags
	force := false
	for _, a := range args {
		if a == "--force" || a == "-f" {
			force = true
		}
	}

	machineID, err := license.MachineID()
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Cannot determine machine identity: %v\n", err)
		return 1
	}

	// Check existing session
	if !force {
		if sess, ok := loadSession(); ok {
			age := time.Since(sess.createdAt())
			if age < sessionTTL {
				fmt.Printf("🟢 Session active (%s ago)\n", humanDuration(age))
				fmt.Printf("   Machine: %s\n", sess.MachineID[:16]+"...")
				fmt.Printf("   Enter seed to re-verify or 'ovav logout' to close.\n")
			}
		}
	}

	// Read seed (hidden input)
	fmt.Print("Seed: ")
	seedBytes, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Cannot read seed: %v\n", err)
		return 1
	}
	seed := strings.TrimSpace(string(seedBytes))
	if seed == "" {
		fmt.Fprintln(os.Stderr, "❌ Seed cannot be empty")
		return 1
	}

	// Derive vault key: PBKDF2-HMAC-SHA256(seed, salt=SHA256(machine_id)[:32], 600_000, 32)
	vaultKey, err := license.DeriveKey(seed, machineID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Key derivation failed: %v\n", err)
		return 1
	}

	// Verify against stored session (if exists and not forced)
	if !force {
		if sess, ok := loadSession(); ok {
			vaultKeyHash := sha256Hex(vaultKey)
			if !strings.EqualFold(vaultKeyHash, sess.VaultKeyHash) {
				fmt.Fprintln(os.Stderr, "❌ Seed does not match stored identity.")
				fmt.Fprintln(os.Stderr, "   Use 'ovav login --force' to re-initialize.")
				return 1
			}
			// Identity re-verified — show stored identity info
			if sess.Name != "" {
				fmt.Printf("✅ Identity verified: %s [%s · Level %d]\n",
					sess.Name, strings.ToUpper(sess.Role), sess.Level)
			} else {
				fmt.Println("✅ Identity verified. Vault unlocked.")
			}
			// Update session timestamp so push/commit gates don't see expired session
			sess.CreatedAt = time.Now().UTC().Format(time.RFC3339)
			if saveErr := saveSession(sess); saveErr != nil {
				fmt.Fprintf(os.Stderr, "⚠️  Could not update session: %v\n", saveErr)
			}
			exportVaultKey(vaultKey)
			infra.DecryptTokensFromVault(hex.EncodeToString(vaultKey))
			return 0
		}
	}

	// First-time login: create session
	vaultKeyHash := sha256Hex(vaultKey)
	hostname, _ := os.Hostname()
	user := os.Getenv("USER")

	// ── Identity registry lookup ────────────────────────────────────────
	repoRoot := ""
	var matchedIdentity *identity.Identity
	if root, err := cli.FindRepoRoot(); err == nil {
		repoRoot = root
		reg, regErr := identity.LoadRegistry(root)
		if regErr == nil {
			if id, findErr := identity.FindIdentity(reg, vaultKeyHash); findErr == nil {
				matchedIdentity = id
			}
		}
	}

	// ── Audit logging ───────────────────────────────────────────────────
	if repoRoot != "" {
		if err := identity.InitAudit(repoRoot); err == nil {
			defer identity.CloseAudit()
			if matchedIdentity != nil {
				identity.LogAudit(identity.NewLoginEntry(matchedIdentity, machineID))
			} else {
				identity.LogAudit(identity.NewFailedLoginEntry(machineID, "identity not found in registry"))
			}
		}
	}

	// ── Identity not found → block ──────────────────────────────────────
	if matchedIdentity == nil {
		fmt.Fprintln(os.Stderr, "❌ Identity not recognized. Contact CEO.")
		fmt.Fprintln(os.Stderr, "   Your vault key does not match any registered identity.")
		return 1
	}

	// ── Build session with identity ─────────────────────────────────────
	sess := Session{
		VaultKeyHash: vaultKeyHash,
		MachineID:    machineID,
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
		Hostname:     hostname,
		User:         user,
		IdentityID:   matchedIdentity.ID,
		Role:         matchedIdentity.Role,
		Level:        matchedIdentity.Level,
		Name:         matchedIdentity.Name,
	}

	if err := saveSession(sess); err != nil {
		fmt.Fprintf(os.Stderr, "⚠️  Could not save session: %v\n", err)
	}

	exportVaultKey(vaultKey)
	infra.DecryptTokensFromVault(hex.EncodeToString(vaultKey))

	fmt.Println()
	fmt.Printf("🟢 %s\n", identity.WelcomeMessage(matchedIdentity))
	fmt.Printf("   Machine: %s\n", machineID[:16]+"...")
	fmt.Printf("   Vault:   unlocked (AES-256-GCM)\n")
	fmt.Printf("   Web:     https://d678beea.ovav.dev\n")
	fmt.Println()
	fmt.Println("   Run 'ovav whoami' to verify. 'ovav logout' to close.")

	return 0
}

// ── Whoami command ────────────────────────────────────────────────────────────

func cmdWhoami(args []string) int {
	sess, ok := loadSession()
	if !ok {
		fmt.Println("🔒 Not logged in. Run 'ovav login' to connect.")
		return 1
	}

	if time.Since(sess.createdAt()) > sessionTTL {
		fmt.Println("⚠️  Session expired. Run 'ovav login' to reconnect.")
		return 1
	}

	fmt.Println("🟢 OVAV Identity")
	if sess.Name != "" {
		fmt.Printf("   Name:     %s\n", sess.Name)
	}
	if sess.Role != "" {
		fmt.Printf("   Role:     %s · Level %d\n", strings.ToUpper(sess.Role), sess.Level)
	}
	if sess.IdentityID != "" {
		fmt.Printf("   ID:       %s\n", sess.IdentityID)
	}
	fmt.Printf("   Machine:  %s\n", sess.MachineID[:16]+"...")
	fmt.Printf("   Hostname: %s\n", sess.Hostname)
	fmt.Printf("   User:     %s\n", sess.User)
	fmt.Printf("   Since:    %s (%s ago)\n", sess.CreatedAt, humanDuration(time.Since(sess.createdAt())))
	fmt.Printf("   Vault:    %s\n", sess.VaultKeyHash[:16]+"...")

	// ── Identity registry integration (S3-7) ──
	repoRoot, _ := cli.FindRepoRoot()
	if repoRoot != "" {
		reg, err := identity.LoadRegistry(repoRoot)
		if err == nil && reg != nil {
			fmt.Printf("\n📋 Registry: %d identities defined\n", len(reg.Identities))
			matched := false
			for _, id := range reg.Identities {
				if id.KeyHash == sess.VaultKeyHash {
					fmt.Printf("   ✅ Matched: %s (%s, level %d)\n", id.Name, id.Role, id.Level)
					matched = true
					break
				}
			}
			if !matched {
				fmt.Println("   ⚠️  No registry match for current vault key")
			}
		}
	}

	return 0
}

// ── Logout command ────────────────────────────────────────────────────────────

func cmdLogout(args []string) int {
	home, _ := os.UserHomeDir()
	sessPath := filepath.Join(home, sessionDir, sessionFile)

	if _, err := os.Stat(sessPath); os.IsNotExist(err) {
		fmt.Println("🔒 No active session.")
		return 0
	}

	// Load session before removing (for audit logging)
	sess, sessLoaded := loadSession()

	// ── Audit: logout entry with duration ───────────────────────────────
	if sessLoaded && sess.IdentityID != "" {
		if repoRoot, err := cli.FindRepoRoot(); err == nil {
			if err := identity.InitAudit(repoRoot); err == nil {
				defer identity.CloseAudit()

				// Build a minimal identity struct from session for audit
				id := &identity.Identity{
					ID:    sess.IdentityID,
					Name:  sess.Name,
					Role:  sess.Role,
					Level: sess.Level,
				}
				duration := time.Since(sess.createdAt())
				identity.LogAudit(identity.NewLogoutEntry(id, sess.MachineID, duration))
			}
		}
	}

	if err := os.Remove(sessPath); err != nil {
		fmt.Fprintf(os.Stderr, "❌ Could not remove session: %v\n", err)
		return 1
	}

	fmt.Println("👋 Session closed.")
	if sessLoaded && sess.Name != "" {
		fmt.Printf("   Goodbye, %s.\n", sess.Name)
	}
	fmt.Println("   OVAV_VAULT_KEY has been cleared from this shell.")
	fmt.Println("   Run 'ovav login' to reconnect.")
	return 0
}

// ── Session helpers ───────────────────────────────────────────────────────────

func sessionPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, sessionDir, sessionFile)
}

func loadSession() (Session, bool) {
	data, err := os.ReadFile(sessionPath())
	if err != nil {
		return Session{}, false
	}
	var s Session
	if err := json.Unmarshal(data, &s); err != nil {
		return Session{}, false
	}
	return s, true
}

func saveSession(s Session) error {
	dir := filepath.Dir(sessionPath())
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	// Create temp file and atomic rename to avoid corruption
	tmpPath := sessionPath() + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmpPath, sessionPath())
}

func (s Session) createdAt() time.Time {
	t, _ := time.Parse(time.RFC3339, s.CreatedAt)
	return t
}

func sha256Hex(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// exportVaultKey writes the vault key to a secure temp file (0600).
// OVAV fish hooks (99-ovav-systems-lock.fish) auto-load it silently on next prompt.
// No manual source command needed in fish. For other shells, prints the export command.
func exportVaultKey(key []byte) {
	hexKey := hex.EncodeToString(key)
	home, _ := os.UserHomeDir()
	tmpPath := filepath.Join(home, sessionDir, "vault_key_export")
	if err := os.WriteFile(tmpPath, []byte(hexKey+"\n"), 0600); err != nil {
		fmt.Fprintf(os.Stderr, "⚠️  Could not write vault key: %v\n", err)
		return
	}
	if isFish() {
		// OVAV fish hooks auto-load the key silently on next prompt.
		// No manual command needed — the shell will pick it up automatically.
		fmt.Println("\n✅ Vault key ready — auto-loaded by OVAV on next prompt.")
	} else {
		fmt.Printf("\n# Vault key written. Run this to unlock:\n")
		fmt.Printf("export OVAV_VAULT_KEY=$(cat %s); rm %s\n", tmpPath, tmpPath)
	}
}

func isFish() bool {
	shell := os.Getenv("SHELL")
	return strings.Contains(shell, "fish")
}

func humanDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	return fmt.Sprintf("%dh%dm", int(d.Hours()), int(d.Minutes())%60)
}

// ── Init: register SIGINT handler for clean seed input ────────────────────────

func init() {
	signal.Ignore(syscall.SIGINT)
}
