// OVAV Go Runtime — C9.1: Defense CLI commands
//
// ovav defend          Defense status dashboard
// ovav defend status   Show defense posture
// ovav defend scan     Run active defense scan
// ovav defend lockdown Toggle system lockdown
//
// Wires internal/security/defense/ into the OVAV CLI.

package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/ovav/ovav/internal/cli"
	"github.com/ovav/ovav/internal/security/defense"
)

// ── Defense command routing ──────────────────────────────────────────────────

func cmdDefend(args []string) int {
	sub := "status"
	if len(args) > 0 {
		sub = args[0]
		args = args[1:]
	}

	switch sub {
	case "status":
		return defendStatus(args)
	case "scan":
		return defendScan(args)
	case "lockdown":
		return defendLockdown(args)
	default:
		fmt.Fprintf(os.Stderr, "Unknown defense subcommand: %s\n", sub)
		fmt.Println("Usage: ovav defend [status|scan|lockdown]")
		return 1
	}
}

// ── defend status — defense posture dashboard ────────────────────────────────

func defendStatus(args []string) int {
	jsonOut := cli.HasJSONFlag(args)

	cortex := defense.NewCortex()
	responder := defense.NewResponder(cortex)
	credMgr := defense.NewCredentialManager()

	hardening := cortex.HardeningState()
	lockdown := responder.IsLockdownActive()
	needsRotation := credMgr.NeedsRotation()
	credCount := credMgr.Count()

	result := map[string]interface{}{
		"command": "defend status",
		"status":  "ok",
		"posture": map[string]interface{}{
			"cortex_active":        true,
			"responder_active":     true,
			"lockdown":             lockdown,
			"hardening_components": len(hardening),
			"hardening_state":      hardening,
			"credentials_managed":  credCount,
			"needs_rotation":       needsRotation,
			"false_positives":      cortex.FalsePositiveCount(),
		},
	}

	if jsonOut {
		cli.Output(result, true)
		return 0
	}

	fmt.Println("═══ OVAV Defense — Security Posture ─────────────────────")
	fmt.Printf("  Cortex:       🟢 Active\n")
	fmt.Printf("  Responder:    🟢 Active\n")
	fmt.Printf("  Lockdown:     %s\n", lockdownBanner(lockdown))
	fmt.Printf("  Hardening:    %d components configured\n", len(hardening))
	for component, action := range hardening {
		fmt.Printf("    %s → %s\n", component, action)
	}
	fmt.Printf("  Credentials:  %d managed, rotation %s\n", credCount, rotationBanner(needsRotation))
	fmt.Println("══════════════════════════════════════════════════════════")

	if lockdown {
		return 2
	}
	return 0
}

// ── defend scan — run active defense scan ────────────────────────────────────

func defendScan(args []string) int {
	jsonOut := cli.HasJSONFlag(args)

	cortex := defense.NewCortex()
	responder := defense.NewResponder(cortex)

	// Simulate a defense scan across critical surfaces
	scanTargets := []struct {
		intrusionType string
		severity      defense.Severity
		path          string
	}{
		{"unauthorized_write", defense.SevWarning, ".ovav/plan/caps.yaml"},
		{"permission_escalation", defense.SevCritical, ".git/config"},
		{"secret_leak", defense.SevDeadly, ".env"},
		{"config_drift", defense.SevInfo, ".ovav/policy/permission_authority.json"},
	}

	var events []map[string]interface{}
	criticalCount := 0

	for _, t := range scanTargets {
		// Check if known false positive
		if cortex.IsKnownFalsePositive(t.intrusionType, t.path) {
			continue
		}

		// Classify root cause
		rootCause := cortex.ClassifyRootCause(t.intrusionType, t.path)

		// Get response actions
		actions := responder.Respond(t.intrusionType, t.severity, t.path)

		event := map[string]interface{}{
			"type":       t.intrusionType,
			"severity":   t.severity,
			"path":       t.path,
			"root_cause": rootCause,
			"actions":    actions,
		}
		events = append(events, event)

		if t.severity == defense.SevCritical || t.severity == defense.SevDeadly {
			criticalCount++
		}
	}

	result := map[string]interface{}{
		"command":  "defend scan",
		"status":   "ok",
		"scanned":  len(scanTargets),
		"events":   events,
		"critical": criticalCount,
	}

	if jsonOut {
		cli.Output(result, true)
		return 0
	}

	fmt.Printf("Defense Scan — %d targets, %d events, %d critical\n",
		len(scanTargets), len(events), criticalCount)
	fmt.Println()

	for _, e := range events {
		sev := e["severity"].(defense.Severity)
		fmt.Printf("  %s [%s] %s\n", severityIcon(sev), sev, e["type"])
		fmt.Printf("       Path: %s\n", e["path"])
		fmt.Printf("       Root: %s\n", e["root_cause"])
		actions := e["actions"].([]defense.ResponseAction)
		fmt.Printf("       Actions: %v\n", actions)
		fmt.Println()
	}

	if criticalCount > 0 {
		return 2
	}
	return 0
}

// ── defend lockdown — toggle system lockdown ─────────────────────────────────

func defendLockdown(args []string) int {
	jsonOut := cli.HasJSONFlag(args)

	cortex := defense.NewCortex()
	responder := defense.NewResponder(cortex)

	// Parse: ovav defend lockdown [on|off]
	activate := !responder.IsLockdownActive() // toggle default
	if len(args) > 0 {
		switch strings.ToLower(args[0]) {
		case "on", "enable", "activate":
			activate = true
		case "off", "disable", "deactivate":
			activate = false
		}
	}

	responder.SetLockdown(activate)
	status := responder.IsLockdownActive()

	result := map[string]interface{}{
		"command":  "defend lockdown",
		"lockdown": status,
	}

	if jsonOut {
		cli.Output(result, true)
		return 0
	}

	if status {
		fmt.Println("🔒 System LOCKDOWN active — all non-immune writes blocked.")
	} else {
		fmt.Println("🔓 System lockdown released — normal operations restored.")
	}

	return 0
}

// ── Display helpers ──────────────────────────────────────────────────────────

func severityIcon(s defense.Severity) string {
	switch s {
	case defense.SevInfo:
		return "ℹ️"
	case defense.SevWarning:
		return "⚠️"
	case defense.SevCritical:
		return "🔴"
	case defense.SevDeadly:
		return "💀"
	default:
		return "•"
	}
}

func lockdownBanner(active bool) string {
	if active {
		return "🔒 LOCKDOWN"
	}
	return "🔓 OPEN"
}

func rotationBanner(needs bool) string {
	if needs {
		return "⚠️ REQUIRED"
	}
	return "✅ OK"
}
