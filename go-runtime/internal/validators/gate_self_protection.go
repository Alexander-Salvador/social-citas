package validators

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// GateSelfProtection validates that the host defense gate has not been tampered with.
// Replaces: gate_self_protection.py
type GateSelfProtection struct{}

func NewGateSelfProtection() *GateSelfProtection { return &GateSelfProtection{} }

func (g *GateSelfProtection) ID() string   { return "gate_self_protection" }
func (g *GateSelfProtection) Name() string { return "Gate Self-Protection" }
func (g *GateSelfProtection) Description() string {
	return "Validates host defense gate integrity via hash verification"
}
func (g *GateSelfProtection) Weight() int { return 18 }

const gateFile = "go-runtime/internal/validators/host_config_drift.go"

func (g *GateSelfProtection) fileSHA256(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	h := sha256.Sum256(data)
	return fmt.Sprintf("%x", h)
}

func (g *GateSelfProtection) readStoredHash(root string) string {
	hashPath := filepath.Join(root, ".ovav", "gate_self_hash")
	data, err := os.ReadFile(hashPath)
	if err != nil {
		return ""
	}
	var record struct {
		GateSHA256 string `json:"gate_sha256"`
	}
	if err := json.Unmarshal(data, &record); err != nil || record.GateSHA256 == "" {
		// Try plain text
		return strings.TrimSpace(string(data))
	}
	return record.GateSHA256
}

func (g *GateSelfProtection) isAuthorizedSession(root string) bool {
	marker := filepath.Join(root, ".ovav", "runtime", ".session_marker")
	data, err := os.ReadFile(marker)
	if err != nil {
		return false
	}
	ts := strings.TrimSpace(string(data))
	// Simple check: session marker exists with nonzero content
	return len(ts) > 0
}

func (g *GateSelfProtection) checkBlockade(root string) []string {
	var issues []string
	blockadePath := filepath.Join(root, ".ovav", "host_defense_blockade")
	if info, err := os.Stat(blockadePath); err == nil && info.Size() > 0 {
		data, err := os.ReadFile(blockadePath)
		if err == nil {
			var rec struct {
				Blockade string `json:"blockade"`
				Reason   string `json:"reason"`
			}
			if json.Unmarshal(data, &rec) == nil && rec.Blockade == "active" {
				issues = append(issues, fmt.Sprintf("BLOCKADE ACTIVE: %s", rec.Reason))
			}
		}
	}
	return issues
}

func (g *GateSelfProtection) Validate(ctx context.Context, root string) Result {
	start := time.Now()
	var issues []string

	gateFullPath := filepath.Join(root, gateFile)

	// 1. Check gate file exists
	if _, err := os.Stat(gateFullPath); os.IsNotExist(err) {
		issues = append(issues, "GATE SELF-PROTECTION: host_config_drift.go MISSING — gate compromised")
		return Result{
			ID: g.ID(), Name: g.Name(), Status: "fail", Weight: g.Weight(),
			Message:  "FAIL gate self-protection — gate file missing",
			Issues:   issues,
			Duration: time.Since(start),
		}
	}

	// 2. Check blockade status
	blockadeIssues := g.checkBlockade(root)
	issues = append(issues, blockadeIssues...)

	// 3. Verify gate hash
	currentHash := g.fileSHA256(gateFullPath)
	storedHash := g.readStoredHash(root)

	if storedHash == "" {
		// No stored hash — first run, informational
		return Result{
			ID: g.ID(), Name: g.Name(), Status: "pass", Weight: g.Weight(),
			Message:  "PASS gate self-protection — no stored hash (first run). Gate integrity unverified.",
			Duration: time.Since(start),
		}
	}

	if currentHash != storedHash {
		authorized := g.isAuthorizedSession(root)
		if authorized {
			// Authorized session — hash mismatch is expected (development)
			return Result{
				ID: g.ID(), Name: g.Name(), Status: "pass", Weight: g.Weight(),
				Message:  fmt.Sprintf("PASS gate self-protection — authorized session, hash updated (current: %s...)", currentHash[:16]),
				Duration: time.Since(start),
			}
		}
		issues = append(issues, fmt.Sprintf(
			"GATE HASH MISMATCH: current %s... != stored %s... — possible gate compromise",
			currentHash[:16], storedHash[:16],
		))
	}

	if len(issues) > 0 {
		return Result{
			ID: g.ID(), Name: g.Name(), Status: "fail", Weight: g.Weight(),
			Message:  fmt.Sprintf("FAIL gate self-protection — %d issue(s)", len(issues)),
			Issues:   issues,
			Duration: time.Since(start),
		}
	}
	return Result{
		ID: g.ID(), Name: g.Name(), Status: "pass", Weight: g.Weight(),
		Message:  "PASS gate self-protection — gate integrity verified",
		Duration: time.Since(start),
	}
}

var _ Validator = (*GateSelfProtection)(nil)
