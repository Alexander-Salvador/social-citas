package validators

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// MultiPlatform validates Windows/macOS readiness, skills enforcement, and cross-platform configs.
// Replaces: check_C7_multi_platform.py
type MultiPlatform struct{}

func NewMultiPlatform() *MultiPlatform { return &MultiPlatform{} }

func (m *MultiPlatform) ID() string   { return "multi_platform" }
func (m *MultiPlatform) Name() string { return "C7 Multi-Platform Validator" }
func (m *MultiPlatform) Description() string {
	return "Validates Windows/macOS readiness, skills enforcement, and cross-platform configs"
}
func (m *MultiPlatform) Weight() int { return 8 }

func (m *MultiPlatform) checkWindowsReadiness(root string) []string {
	var issues []string

	// C7.1.2: WezTerm Windows loader
	loaderPath := filepath.Join(root, ".ovav", "source", "configs", "wezterm", "ovav-windows-loader.wezterm.lua")
	if _, err := os.Stat(loaderPath); os.IsNotExist(err) {
		issues = append(issues, "C7.1: Windows loader template not found")
	} else {
		data, err := os.ReadFile(loaderPath)
		if err == nil {
			content := string(data)
			if !strings.Contains(content, "OVAV_WZPROXY_v3") {
				issues = append(issues, "C7.1: OVAV_WZPROXY_v3 marker missing from Windows loader")
			}
			if !strings.Contains(content, "OVAV_CAPA7_CROSS_PLATFORM") {
				issues = append(issues, "C7.1: OVAV_CAPA7_CROSS_PLATFORM marker missing in Windows loader")
			}
		}
	}

	// C7.1.3: Cross-platform paths module
	xpPath := filepath.Join(root, "tools", "platform", "cross_platform_paths.py")
	if _, err := os.Stat(xpPath); os.IsNotExist(err) {
		issues = append(issues, "C7.1: cross_platform_paths.py not found")
	}

	// C7.1.1: WezTerm fallback
	fallbackPath := filepath.Join(root, "config", "wezterm", "wezterm-fallback-minimal.lua")
	if _, err := os.Stat(fallbackPath); os.IsNotExist(err) {
		issues = append(issues, "C7.1: wezterm-fallback-minimal.lua not found")
	} else {
		data, _ := os.ReadFile(fallbackPath)
		if !strings.Contains(string(data), "OVAV_WZFALLBACK_v1") {
			issues = append(issues, "C7.1: OVAV_WZFALLBACK_v1 marker missing from fallback config")
		}
	}

	return issues
}

func (m *MultiPlatform) checkSkillsEnforcement(root string) []string {
	var issues []string

	gatePath := filepath.Join(root, "tools", "agent_runtime", "skills_enforcement_gate.py")
	data, err := os.ReadFile(gatePath)
	if err != nil {
		issues = append(issues, "C7.2: skills_enforcement_gate.py not found")
		return issues
	}

	content := string(data)
	if !strings.Contains(content, "class SkillsEnforcementGate") {
		issues = append(issues, "C7.2: SkillsEnforcementGate class not found")
	}
	if !strings.Contains(content, "check_skills_enforcement") {
		issues = append(issues, "C7.2: check_skills_enforcement function not found")
	}
	if !strings.Contains(content, "get_compliance_semaphore") {
		issues = append(issues, "C7.2: get_compliance_semaphore function not found")
	}

	return issues
}

func (m *MultiPlatform) checkConnect(root string) []string {
	var issues []string

	// Session routing pipeline
	pipelinePath := filepath.Join(root, "tools", "agent_runtime", "session_routing_pipeline.py")
	if _, err := os.Stat(pipelinePath); os.IsNotExist(err) {
		issues = append(issues, "C7.3: session_routing_pipeline.py not found")
	} else {
		data, _ := os.ReadFile(pipelinePath)
		content := string(data)
		if !strings.Contains(content, "connect_status") {
			issues = append(issues, "C7.3: connect_status function not found")
		}
		if !strings.Contains(content, "connect_health_check") {
			issues = append(issues, "C7.3: connect_health_check function not found")
		}
		if !strings.Contains(content, "get_fallback_chain") {
			issues = append(issues, "C7.3: get_fallback_chain function not found")
		}
	}

	return issues
}

func (m *MultiPlatform) checkKeyboardShortcuts(root string) []string {
	var issues []string

	// Check keyboard shortcuts documentation
	shortcutsPath := filepath.Join(root, "docs", "workstation", "OVAV_WEZTERM_WORKSPACE_ISOLATION.md")
	if data, err := os.ReadFile(shortcutsPath); err == nil {
		content := strings.ToLower(string(data))
		if !strings.Contains(content, "shortcut") && !strings.Contains(content, "hotkey") {
			issues = append(issues, "C7.4: keyboard shortcuts not documented in workspace isolation doc")
		}
	}

	return issues
}

func (m *MultiPlatform) Validate(ctx context.Context, root string) Result {
	start := time.Now()
	var issues []string

	issues = append(issues, m.checkWindowsReadiness(root)...)
	issues = append(issues, m.checkSkillsEnforcement(root)...)
	issues = append(issues, m.checkConnect(root)...)
	issues = append(issues, m.checkKeyboardShortcuts(root)...)

	if len(issues) > 0 {
		return Result{
			ID: m.ID(), Name: m.Name(), Status: "fail", Weight: m.Weight(),
			Message:  fmt.Sprintf("FAIL C7 multi-platform — %d issue(s)", len(issues)),
			Issues:   issues,
			Duration: time.Since(start),
		}
	}
	return Result{
		ID: m.ID(), Name: m.Name(), Status: "pass", Weight: m.Weight(),
		Message:  "PASS C7 multi-platform — Windows/macOS readiness, skills, connect verified",
		Duration: time.Since(start),
	}
}

var _ Validator = (*MultiPlatform)(nil)
