package validators

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ovav/ovav/internal/sbom"
)

// SupplyChain verifies dependency hashes and SBOM integrity.
// Uses Go-native SBOM (sbom package) for hash verification.
// Checks that go.sum exists (Go) and requirements.txt hash is consistent (Python remnants).
type SupplyChain struct{}

func NewSupplyChain() *SupplyChain { return &SupplyChain{} }

func (s *SupplyChain) ID() string   { return "supply_chain" }
func (s *SupplyChain) Name() string { return "Supply Chain Integrity" }
func (s *SupplyChain) Description() string {
	return "Verifies dependency hashes and SBOM integrity via Go-native SBOM"
}
func (s *SupplyChain) Weight() int { return 20 }

func (s *SupplyChain) Validate(ctx context.Context, root string) Result {
	start := time.Now()
	var issues []string

	// Verify go.sum exists and has content
	goSum := filepath.Join(root, "go-runtime", "go.sum")
	if info, err := os.Stat(goSum); os.IsNotExist(err) {
		issues = append(issues, "MISSING: go-runtime/go.sum — Go module checksums not found")
	} else if err != nil {
		issues = append(issues, fmt.Sprintf("ERROR: Cannot read go.sum: %v", err))
	} else if info.Size() == 0 {
		issues = append(issues, "EMPTY: go-runtime/go.sum — no dependency hashes")
	}

	// Verify go.mod exists
	goMod := filepath.Join(root, "go-runtime", "go.mod")
	if _, err := os.Stat(goMod); os.IsNotExist(err) {
		issues = append(issues, "MISSING: go-runtime/go.mod — Go module definition not found")
	}

	// Go-native SBOM verification (replaces Python sbom.py)
	sbomResult, err := sbom.Verify(root)
	if err != nil {
		// SBOM baseline might not exist yet — that's ok, just note it
		issues = append(issues, fmt.Sprintf("SBOM: baseline not found — run 'ovav sbom generate' to create"))
	} else if !sbomResult.Valid {
		for _, m := range sbomResult.Mismatches {
			issues = append(issues, fmt.Sprintf("SBOM: %s", m))
		}
	}

	// Check for suspicious binaries in the repo
	suspiciousExts := map[string]bool{
		".exe": true, ".dll": true, ".so": true, ".dylib": true,
	}
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		if strings.HasPrefix(rel, ".git/") || strings.HasPrefix(rel, "go-runtime/vendor/") {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if suspiciousExts[ext] {
			issues = append(issues, fmt.Sprintf("SUSPICIOUS: Binary file in repo: %s", rel))
		}
		return nil
	})

	if len(issues) > 0 {
		return Result{
			ID: s.ID(), Name: s.Name(), Status: "fail", Weight: s.Weight(),
			Message: fmt.Sprintf("FAIL supply chain integrity — %d issue(s)", len(issues)),
			Issues:  issues, Duration: time.Since(start),
		}
	}
	return Result{
		ID: s.ID(), Name: s.Name(), Status: "pass", Weight: s.Weight(),
		Message:  "PASS supply chain integrity",
		Duration: time.Since(start),
	}
}

var _ Validator = (*SupplyChain)(nil)
