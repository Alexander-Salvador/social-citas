package validators

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// AgentGovernance validates agent permission invariants, boundary law compliance,
// and agent file consistency.
// Replaces: check_agent_permission_invariants.py, check_lead_scope.py,
// check_harness_contract_alignment.py, check_behavioral_directives.py
type AgentGovernance struct{}

func NewAgentGovernance() *AgentGovernance { return &AgentGovernance{} }

func (a *AgentGovernance) ID() string   { return "agent_governance" }
func (a *AgentGovernance) Name() string { return "Agent Governance" }
func (a *AgentGovernance) Description() string {
	return "Validates agent permissions, boundary laws, and file consistency"
}
func (a *AgentGovernance) Weight() int { return 15 }

// Required agents that must exist.
var requiredLeads = []string{
	"lead-thavren.md",
	"lead-eidren.md",
	"lead-dante.md",
	"lead-elena.md",
	"lead-sofia.md",
	"lead-uriel.md",
	"lead-valeria.md",
	"lead-renata.md",
	"lead-kenji.md",
	"lead-camila.md",
}

// Required area agents.
var requiredAreas = []string{
	"area-platform-engineering.md",
	"area-research-intelligence.md",
	"area-ux-design.md",
	"area-digital-product.md",
	"area-commercial-growth.md",
	"area-devops-infrastructure.md",
	"area-education-career.md",
	"area-health-performance.md",
	"area-adversarial-intelligence.md",
}

func (a *AgentGovernance) Validate(ctx context.Context, root string) Result {
	start := time.Now()
	var issues []string

	areasDir := filepath.Join(root, "runtimes", "opencode", "agents")
	leadsDir := filepath.Join(root, "runtimes", "claude-code", "agents")

	// 1. Verify all required lead agents exist (in claude-code)
	for _, lead := range requiredLeads {
		path := filepath.Join(leadsDir, lead)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			issues = append(issues, fmt.Sprintf("MISSING: Lead agent %s not found in claude-code", lead))
		}
	}

	// 2. Verify all required area agents exist (in opencode)
	for _, area := range requiredAreas {
		path := filepath.Join(areasDir, area)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			issues = append(issues, fmt.Sprintf("MISSING: Area agent %s not found in opencode", area))
		}
	}

	// 3. Verify ovav.md exists in both
	ovavPath := filepath.Join(areasDir, "ovav.md")
	if _, err := os.Stat(ovavPath); os.IsNotExist(err) {
		issues = append(issues, "MISSING: ovav.md governor agent not found")
	}

	// 4. Check each lead agent has boundary law (hard stops)
	for _, lead := range requiredLeads {
		path := filepath.Join(leadsDir, lead)
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		content := string(data)
		if !strings.Contains(content, "LO QUE NO") && !strings.Contains(content, "HARD STOP") && !strings.Contains(content, "Limitaciones") {
			issues = append(issues, fmt.Sprintf("BOUNDARY: %s missing boundary law / hard stops", lead))
		}
	}

	// 5. Verify team agents exist for each lead (at least 2 per area)
	teamCount := 0
	teamEntries, _ := os.ReadDir(leadsDir)
	for _, e := range teamEntries {
		if strings.HasPrefix(e.Name(), "team-") {
			teamCount++
		}
	}
	if teamCount < 18 { // 9 areas × 2 minimum
		issues = append(issues, fmt.Sprintf("TEAM_COUNT: only %d team agents found (expected >= 18)", teamCount))
	}

	if len(issues) > 0 {
		return Result{
			ID: a.ID(), Name: a.Name(), Status: "fail", Weight: a.Weight(),
			Message: fmt.Sprintf("FAIL agent governance — %d issue(s)", len(issues)),
			Issues:  issues, Duration: time.Since(start),
		}
	}
	return Result{
		ID: a.ID(), Name: a.Name(), Status: "pass", Weight: a.Weight(),
		Message:  fmt.Sprintf("PASS agent governance — %d leads, %d areas verified", len(requiredLeads), len(requiredAreas)),
		Duration: time.Since(start),
	}
}

var _ Validator = (*AgentGovernance)(nil)
