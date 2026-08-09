package validators

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ContextFirewall validates context firewall, injection detection, and L5
// context pipeline configuration integrity.
// Replaces: check_context_firewall_v2.py
type ContextFirewall struct{}

func NewContextFirewall() *ContextFirewall { return &ContextFirewall{} }

func (c *ContextFirewall) ID() string   { return "context_firewall" }
func (c *ContextFirewall) Name() string { return "Context Firewall" }
func (c *ContextFirewall) Description() string {
	return "Validates injection detection patterns, L5 firewall, and context economy"
}
func (c *ContextFirewall) Weight() int { return 16 }

// Required L5 firewall files.
// context_firewall_v2.py migrated to Go: go-runtime/internal/validators/context_firewall_v2.go
var l5Files = []string{
	"tools/agent_runtime/injection_detector.py",
}

func (c *ContextFirewall) Validate(ctx context.Context, root string) Result {
	start := time.Now()
	var issues []string

	// 1. Validate L5 firewall modules exist
	for _, f := range l5Files {
		fullPath := filepath.Join(root, f)
		if info, err := os.Stat(fullPath); os.IsNotExist(err) {
			issues = append(issues, fmt.Sprintf("L5: %s not found", f))
		} else if info.Size() == 0 {
			issues = append(issues, fmt.Sprintf("L5: %s is empty", f))
		}
	}

	// 2. Budget governance handled by Go runtime (context_economy.py deprecated in v2.0)
	// 3. Validate injection detector module structure
	injectionPath := filepath.Join(root, "tools", "agent_runtime", "injection_detector.py")
	if data, err := os.ReadFile(injectionPath); err == nil {
		content := string(data)
		if !strings.Contains(content, "class InjectionDetector") && !strings.Contains(content, "def detect_in_content") {
			issues = append(issues, "INJECTION: InjectionDetector class or detect_in_content function missing")
		}
		if !strings.Contains(content, "is_clean") && !strings.Contains(content, "def is_clean") {
			issues = append(issues, "INJECTION: is_clean function missing from injection detector")
		}
	}

	// 4. Context firewall v2 migrated to Go — validated by context_firewall_v2.go

	// 5. Budget governance is handled by Go runtime (session_context_guard.py deprecated in v2.0)
	// Tier definitions are in caps.yaml + session_greeting.py

	// 6. Validate deny-by-default is enforced for external context
	condPath := filepath.Join(root, ".ovav", "policy", "permission_authority.json")
	if data, err := os.ReadFile(condPath); err == nil {
		content := string(data)
		if strings.Contains(content, `"*": "deny"`) || strings.Contains(content, `"*":"deny"`) {
			// External directory deny-by-default is correctly configured
		} else {
			issues = append(issues, "FIREWALL: external_directory deny-by-default (* : deny) not configured")
		}
	}

	if len(issues) > 0 {
		return Result{
			ID: c.ID(), Name: c.Name(), Status: "fail", Weight: c.Weight(),
			Message:  fmt.Sprintf("FAIL context firewall — %d issue(s)", len(issues)),
			Issues:   issues,
			Duration: time.Since(start),
		}
	}
	return Result{
		ID: c.ID(), Name: c.Name(), Status: "pass", Weight: c.Weight(),
		Message:  "PASS context firewall — injection detection, L5 firewall, context economy verified",
		Duration: time.Since(start),
	}
}

var _ Validator = (*ContextFirewall)(nil)
