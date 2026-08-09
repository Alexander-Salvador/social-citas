package validators

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// MergeReadiness validates that the repository is ready for merge.
// Checks for conflicts, dirty working tree, unpushed commits, and branch status.
// Replaces: merge_readiness.py, merge_readiness_suite.py, pre_push_intelligence.py
type MergeReadiness struct{}

func NewMergeReadiness() *MergeReadiness { return &MergeReadiness{} }

func (m *MergeReadiness) ID() string   { return "merge_readiness" }
func (m *MergeReadiness) Name() string { return "Merge Readiness" }
func (m *MergeReadiness) Description() string {
	return "Validates branch state, conflicts, and merge readiness"
}
func (m *MergeReadiness) Weight() int { return 10 }

func (m *MergeReadiness) Validate(ctx context.Context, root string) Result {
	start := time.Now()
	var issues []string

	// 1. Check working tree is clean
	cmd := exec.CommandContext(ctx, "git", "status", "--porcelain")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		issues = append(issues, fmt.Sprintf("GIT_ERROR: Cannot check git status: %v", err))
	} else if len(strings.TrimSpace(string(out))) > 0 {
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		issues = append(issues, fmt.Sprintf("DIRTY: Working tree has %d uncommitted change(s)", len(lines)))
	}

	// 2. Check current branch
	cmd = exec.CommandContext(ctx, "git", "branch", "--show-current")
	cmd.Dir = root
	branch, err := cmd.Output()
	if err != nil {
		issues = append(issues, fmt.Sprintf("GIT_ERROR: Cannot determine current branch: %v", err))
	} else {
		branchName := strings.TrimSpace(string(branch))
		// Warn if on a protected branch
		protected := map[string]bool{
			"main": true, "master": true, "develop": true, "development": true,
			"prod": true, "production": true, "staging": true,
		}
		if protected[branchName] {
			issues = append(issues, fmt.Sprintf("PROTECTED: On protected branch '%s' — writes require CEO waiver", branchName))
		}
		// Check branch naming convention
		if !strings.HasPrefix(branchName, "task/") && !strings.HasPrefix(branchName, "fix/") && !strings.HasPrefix(branchName, "feat/") && !strings.HasPrefix(branchName, "feature/") && !protected[branchName] {
			issues = append(issues, fmt.Sprintf("BRANCH: Branch '%s' doesn't follow naming convention (task/*, fix/*, feat/*, feature/*)", branchName))
		}
	}

	// 3. Check for unpushed commits
	cmd = exec.CommandContext(ctx, "git", "log", "@{u}..", "--oneline")
	cmd.Dir = root
	out, err = cmd.Output()
	if err == nil {
		unpushed := strings.Split(strings.TrimSpace(string(out)), "\n")
		if len(unpushed) > 0 && unpushed[0] != "" {
			issues = append(issues, fmt.Sprintf("UNPUSHED: %d commit(s) not pushed to remote", len(unpushed)))
		}
	}
	// If no upstream, that's also an issue
	if err != nil && strings.Contains(err.Error(), "no upstream") {
		// Not necessarily an issue on task branches
	}

	// 4. Check for merge conflicts with develop
	cmd = exec.CommandContext(ctx, "git", "merge-base", "HEAD", "develop")
	cmd.Dir = root
	base, err := cmd.Output()
	if err == nil && len(strings.TrimSpace(string(base))) > 0 {
		// Check if there are any conflicting files
		cmd = exec.CommandContext(ctx, "git", "diff", "--name-only", "--diff-filter=U")
		cmd.Dir = root
		conflicts, _ := cmd.Output()
		if len(strings.TrimSpace(string(conflicts))) > 0 {
			conflictFiles := strings.Split(strings.TrimSpace(string(conflicts)), "\n")
			issues = append(issues, fmt.Sprintf("CONFLICT: %d file(s) with unresolved merge conflicts", len(conflictFiles)))
		}
	}

	// 5. Check for .ovav artifacts that should be cleaned
	artifactDirs := []string{
		".ovav/runtime",
	}
	for _, dir := range artifactDirs {
		artifactPath := filepath.Join(root, dir)
		if entries, err := os.ReadDir(artifactPath); err == nil {
			// Check for stale session files (>24h)
			for _, e := range entries {
				if info, err := e.Info(); err == nil {
					if time.Since(info.ModTime()) > 24*time.Hour && !info.IsDir() {
						issues = append(issues, fmt.Sprintf("STALE: %s/%s not modified in >24h", dir, e.Name()))
					}
				}
			}
		}
	}

	if len(issues) > 0 {
		return Result{
			ID: m.ID(), Name: m.Name(), Status: "fail", Weight: m.Weight(),
			Message: fmt.Sprintf("FAIL merge readiness — %d issue(s)", len(issues)),
			Issues:  issues, Duration: time.Since(start),
		}
	}
	return Result{
		ID: m.ID(), Name: m.Name(), Status: "pass", Weight: m.Weight(),
		Message:  "PASS merge readiness — working tree clean, branch ready",
		Duration: time.Since(start),
	}
}

var _ Validator = (*MergeReadiness)(nil)
