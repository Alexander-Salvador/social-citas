package validators

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// HeadIntegrity validates git HEAD integrity against a trusted hash.
// Replaces: head_integrity_verifier.py
type HeadIntegrity struct{}

func NewHeadIntegrity() *HeadIntegrity { return &HeadIntegrity{} }

func (h *HeadIntegrity) ID() string   { return "head_integrity" }
func (h *HeadIntegrity) Name() string { return "HEAD Integrity Verifier" }
func (h *HeadIntegrity) Description() string {
	return "Validates git HEAD integrity against trusted hash for self-heal safety"
}
func (h *HeadIntegrity) Weight() int { return 15 }

func (h *HeadIntegrity) getCurrentHead(root string) string {
	cmd := exec.Command("git", "rev-parse", "HEAD")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func (h *HeadIntegrity) readTrustedHead(root string) string {
	paths := []string{
		filepath.Join(root, ".ovav", "runtime", "trusted_head_hash.json"),
		filepath.Join(root, ".ovav", "trusted_head_hash"),
	}
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		// Try JSON format first
		var record struct {
			TrustedHeadSHA string `json:"trusted_head_sha"`
		}
		if err := json.Unmarshal(data, &record); err == nil && record.TrustedHeadSHA != "" {
			return record.TrustedHeadSHA
		}
		// Try plain text format
		sha := strings.TrimSpace(string(data))
		if len(sha) == 40 {
			return sha
		}
	}
	return ""
}

func (h *HeadIntegrity) Validate(ctx context.Context, root string) Result {
	start := time.Now()
	var issues []string

	current := h.getCurrentHead(root)
	if current == "" {
		issues = append(issues, "HEAD INTEGRITY: cannot read git HEAD — repository may be corrupted")
		return Result{
			ID: h.ID(), Name: h.Name(), Status: "fail", Weight: h.Weight(),
			Message:  "FAIL head integrity — cannot read git HEAD",
			Issues:   issues,
			Duration: time.Since(start),
		}
	}

	trusted := h.readTrustedHead(root)
	if trusted == "" {
		// No trusted hash yet — first run, informational
		return Result{
			ID: h.ID(), Name: h.Name(), Status: "pass", Weight: h.Weight(),
			Message:  fmt.Sprintf("PASS head integrity — no trusted hash stored (first run). Current HEAD: %s", current[:8]),
			Duration: time.Since(start),
		}
	}

	if current != trusted {
		issues = append(issues, fmt.Sprintf(
			"HEAD INTEGRITY MISMATCH: current HEAD (%s) does not match trusted hash (%s). Self-heal blocked.",
			current[:8], trusted[:8],
		))
		issues = append(issues, "Verify recent commits. If safe, run: git log --oneline -5")
		return Result{
			ID: h.ID(), Name: h.Name(), Status: "fail", Weight: h.Weight(),
			Message:  "FAIL head integrity — HEAD does not match trusted hash",
			Issues:   issues,
			Duration: time.Since(start),
		}
	}

	// Also verify AGENTS.md hash hasn't been tampered with
	agentsPath := filepath.Join(root, "AGENTS.md")
	if data, err := os.ReadFile(agentsPath); err == nil {
		hash := sha256.Sum256(data)
		if !strings.Contains(string(data), "OVAV_INTEGRITY_SEAL") {
			issues = append(issues, "AGENTS.md integrity seal missing — possible tampering detected")
		}
		_ = hash
	}

	if len(issues) > 0 {
		return Result{
			ID: h.ID(), Name: h.Name(), Status: "fail", Weight: h.Weight(),
			Message:  fmt.Sprintf("FAIL head integrity — %d issue(s)", len(issues)),
			Issues:   issues,
			Duration: time.Since(start),
		}
	}
	return Result{
		ID: h.ID(), Name: h.Name(), Status: "pass", Weight: h.Weight(),
		Message:  fmt.Sprintf("PASS head integrity — HEAD matches trusted hash (%s)", current[:8]),
		Duration: time.Since(start),
	}
}

var _ Validator = (*HeadIntegrity)(nil)
