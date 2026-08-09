// Package defense provides OVAV security defense tools in Go.
//
// Replaces Python tools/security/defense_cortex.py, host_defense_responder.py,
// intelligent_authorizer.py, and auto_credentials.py.
// Stack: Go stdlib only. Zero Python dependencies.
package defense

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"
)

// ── Common Types ─────────────────────────────────────────────────────────

// Severity represents the threat level of a security event.
type Severity string

const (
	SevInfo     Severity = "info"
	SevWarning  Severity = "warning"
	SevCritical Severity = "critical"
	SevDeadly   Severity = "deadly"
)

// ResponseAction represents the action taken in response to an event.
type ResponseAction string

const (
	ActLog        ResponseAction = "log"
	ActAlert      ResponseAction = "alert"
	ActQuarantine ResponseAction = "quarantine"
	ActLockdown   ResponseAction = "lockdown"
	ActBlock      ResponseAction = "block"
)

// ── Cortex: Defense Coordinator ──────────────────────────────────────────

// CortexEvent represents a security event analyzed by the defense cortex.
type CortexEvent struct {
	ID              string    `json:"id"`
	IntrusionType   string    `json:"intrusion_type"`
	Path            string    `json:"path"`
	Severity        Severity  `json:"severity"`
	RootCause       string    `json:"root_cause"`
	IsFalsePositive bool      `json:"is_false_positive"`
	Timestamp       time.Time `json:"timestamp"`
}

// Cortex coordinates the defense system.
// Replaces tools/security/defense_cortex.py (550 LOC Python).
type Cortex struct {
	mu             sync.RWMutex
	falsePositives map[string]int // pattern → count
	whitelisted    map[string]bool
	hardeningState map[string]string
}

// NewCortex creates a new defense cortex.
func NewCortex() *Cortex {
	return &Cortex{
		falsePositives: make(map[string]int),
		whitelisted:    make(map[string]bool),
		hardeningState: make(map[string]string),
	}
}

// ClassifyRootCause determines the root cause of an intrusion based on path and type.
func (c *Cortex) ClassifyRootCause(intrusionType, path string) string {
	patterns := map[string]string{
		"user_creation":     "user_management",
		"git_operation":     "source_control",
		"file_sync":         "synchronization",
		"config_change":     "configuration",
		"binary_exec":       "execution",
		"network_access":    "network",
		"permission_change": "permissions",
	}

	for keyword, cause := range patterns {
		if strings.Contains(intrusionType, keyword) || strings.Contains(path, keyword) {
			return cause
		}
	}
	return "unknown"
}

// LearnFalsePositive records a false-positive pattern. Returns true if pattern
// should be whitelisted (seen 3+ times with severity reduction).
func (c *Cortex) LearnFalsePositive(intrusionType, path string, severityReduction bool) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	pattern := intrusionType + "::" + path
	if severityReduction {
		c.falsePositives[pattern]++
	}

	count := c.falsePositives[pattern]
	if count >= 3 {
		c.whitelisted[pattern] = true
		return true
	}
	return false
}

// IsKnownFalsePositive checks if an intrusion+path matches a whitelisted pattern.
func (c *Cortex) IsKnownFalsePositive(intrusionType, path string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	pattern := intrusionType + "::" + path
	return c.whitelisted[pattern]
}

// FalsePositiveCount returns the total number of tracked false-positive patterns.
func (c *Cortex) FalsePositiveCount() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.falsePositives)
}

// ApplyHardening adjusts the defense posture for a component.
func (c *Cortex) ApplyHardening(component, action string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.hardeningState[component] = action
}

// HardeningState returns the current hardening state.
func (c *Cortex) HardeningState() map[string]string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	state := make(map[string]string)
	for k, v := range c.hardeningState {
		state[k] = v
	}
	return state
}

// ── Responder: Tiered Response Executor ──────────────────────────────────

// Responder executes tiered automated responses to security events.
// Replaces tools/security/host_defense_responder.py (240 LOC Python).
type Responder struct {
	immuneFiles map[string]bool // Root immune list — never quarantine these
	cortex      *Cortex
	lockdown    bool
	mu          sync.RWMutex
}

// NewResponder creates a new defense responder.
func NewResponder(cortex *Cortex) *Responder {
	return &Responder{
		immuneFiles: map[string]bool{
			".ovav/plan/caps.yaml":                   true,
			".ovav/laws/":                            true,
			".ovav/policy/permission_authority.json": true,
			"go-runtime/internal/validators/":        true,
		},
		cortex: cortex,
	}
}

// Respond executes the tiered response for a security event.
// Returns the actions taken.
func (r *Responder) Respond(intrusionType string, severity Severity, path string) []ResponseAction {
	var actions []ResponseAction

	// Always log
	actions = append(actions, ActLog)

	// Check if target is immune
	isImmune := r.isImmune(path)

	// Check for false positive
	if r.cortex != nil && r.cortex.IsKnownFalsePositive(intrusionType, path) {
		return actions // log only for known false positives
	}

	switch severity {
	case SevInfo:
		// Log only (already done)

	case SevWarning:
		actions = append(actions, ActAlert)

	case SevCritical:
		actions = append(actions, ActAlert)
		if !isImmune {
			actions = append(actions, ActQuarantine)
		} else {
			actions = append(actions, ActBlock) // blocked by immune list
		}

	case SevDeadly:
		actions = append(actions, ActAlert)
		if !isImmune {
			actions = append(actions, ActQuarantine)
			actions = append(actions, ActLockdown)
		} else {
			actions = append(actions, ActBlock)
		}
	}

	return actions
}

func (r *Responder) isImmune(path string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for immune := range r.immuneFiles {
		if strings.HasPrefix(path, immune) || strings.Contains(path, immune) {
			return true
		}
	}
	return false
}

// AddImmuneFile adds a file pattern to the root immune list.
func (r *Responder) AddImmuneFile(pattern string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.immuneFiles[pattern] = true
}

// IsLockdownActive returns whether the system is in lockdown.
func (r *Responder) IsLockdownActive() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.lockdown
}

// SetLockdown activates or deactivates system lockdown.
func (r *Responder) SetLockdown(active bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lockdown = active
}

// ── Authorizer: Drift Auto-Authorization ──────────────────────────────────

// DriftEntry represents a detected file hash drift.
type DriftEntry struct {
	File    string `json:"file"`
	OldHash string `json:"old_hash"`
	NewHash string `json:"new_hash"`
	Domain  string `json:"domain"`
	Branch  string `json:"branch"`
}

// AuthResult represents the result of a drift authorization evaluation.
type AuthResult struct {
	Authorized bool   `json:"authorized"`
	Reason     string `json:"reason"`
	Rule       string `json:"rule"`
}

// Authorizer evaluates drift entries for auto-authorization.
// Replaces tools/security/intelligent_authorizer.py (454 LOC Python).
type Authorizer struct {
	authorizedLedger map[string]int // file → prior authorization count
	mu               sync.RWMutex
}

// NewAuthorizer creates a new intelligent authorizer.
func NewAuthorizer() *Authorizer {
	return &Authorizer{
		authorizedLedger: make(map[string]int),
	}
}

// RecordAuthorization records a prior authorization for pattern learning.
func (a *Authorizer) RecordAuthorization(file string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.authorizedLedger[file]++
}

// EvaluateDrift evaluates whether a drift entry can be auto-authorized.
//
// 7-rule priority chain (matching Python intelligent_authorizer.py):
//
//  1. Protected branch → BLOCKED (CEO waiver)
//  2. Mutable runtime domain → AUTO
//  3. No active session → MANUAL
//  4. Known pattern (3+ prior) + task branch → AUTO
//  5. Governed config + task branch + session → AUTO
//  6. Immutable source + task branch + session → AUTO (warn)
//  7. Unclassified + task branch + session → AUTO
func (a *Authorizer) EvaluateDrift(entry DriftEntry, isProtectedBranch, hasSession bool) AuthResult {
	// Rule 1: Protected branch → blocked
	if isProtectedBranch {
		return AuthResult{Authorized: false, Reason: "protected branch — CEO waiver required", Rule: "R1_PROTECTED"}
	}

	// Rule 2: Mutable runtime domain
	if entry.Domain == "mutable_runtime" {
		return AuthResult{Authorized: true, Reason: "mutable runtime domain", Rule: "R2_MUTABLE"}
	}

	// Rule 3: No active session
	if !hasSession {
		return AuthResult{Authorized: false, Reason: "no active session — manual authorization required", Rule: "R3_NO_SESSION"}
	}

	isTaskBranch := strings.HasPrefix(entry.Branch, "feature/") ||
		strings.HasPrefix(entry.Branch, "fix/") ||
		strings.HasPrefix(entry.Branch, "task/")

	// Rule 4: Known pattern (3+ prior authorizations) + task branch
	a.mu.RLock()
	priorCount := a.authorizedLedger[entry.File]
	a.mu.RUnlock()
	if priorCount >= 3 && isTaskBranch {
		return AuthResult{Authorized: true, Reason: fmt.Sprintf("known pattern (%d prior authorizations)", priorCount), Rule: "R4_KNOWN_PATTERN"}
	}

	if !isTaskBranch {
		return AuthResult{Authorized: false, Reason: "non-task branch — manual authorization required", Rule: "R3_NO_SESSION"}
	}

	// Rule 5: Governed config
	if entry.Domain == "governed_config" {
		return AuthResult{Authorized: true, Reason: "governed config on task branch with session", Rule: "R5_GOVERNED"}
	}

	// Rule 6: Immutable source
	if entry.Domain == "immutable_source" {
		return AuthResult{Authorized: true, Reason: "immutable source on task branch (warn)", Rule: "R6_IMMUTABLE_WARN"}
	}

	// Rule 7: Unclassified
	return AuthResult{Authorized: true, Reason: "unclassified on task branch with session", Rule: "R7_UNCLASSIFIED"}
}

// ── Credentials: Auto-Credential Manager ─────────────────────────────────

// Credential represents a managed credential.
type Credential struct {
	ID        string    `json:"id"`
	Service   string    `json:"service"`
	Hash      string    `json:"hash"`
	RotatedAt time.Time `json:"rotated_at"`
	ExpiresAt time.Time `json:"expires_at,omitempty"`
	Healthy   bool      `json:"healthy"`
}

// CredentialManager handles auto-rotation and health of credentials.
// Replaces tools/security/auto_credentials.py (845 LOC Python).
type CredentialManager struct {
	mu          sync.RWMutex
	credentials map[string]*Credential
}

// NewCredentialManager creates a new credential manager.
func NewCredentialManager() *CredentialManager {
	return &CredentialManager{
		credentials: make(map[string]*Credential),
	}
}

// RegisterCredential adds a credential to the manager.
func (cm *CredentialManager) RegisterCredential(service, secret string, ttl time.Duration) *Credential {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	now := time.Now().UTC()
	hash := hashSecret(secret)
	id := service + "-" + hash[:12]

	cred := &Credential{
		ID:        id,
		Service:   service,
		Hash:      hash,
		RotatedAt: now,
		ExpiresAt: now.Add(ttl),
		Healthy:   true,
	}
	cm.credentials[id] = cred
	return cred
}

// RotateCredential rotates a credential if it's expired or unhealthy.
// Returns the new credential hash or error.
func (cm *CredentialManager) RotateCredential(service, newSecret string, ttl time.Duration) (*Credential, error) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	// Find existing credential by service
	var existing *Credential
	for _, c := range cm.credentials {
		if c.Service == service {
			existing = c
			break
		}
	}

	now := time.Now().UTC()
	hash := hashSecret(newSecret)
	id := service + "-" + hash[:12]

	cred := &Credential{
		ID:        id,
		Service:   service,
		Hash:      hash,
		RotatedAt: now,
		ExpiresAt: now.Add(ttl),
		Healthy:   true,
	}

	if existing != nil {
		delete(cm.credentials, existing.ID)
	}
	cm.credentials[id] = cred
	return cred, nil
}

// CheckHealth verifies all credentials and returns unhealthy ones.
func (cm *CredentialManager) CheckHealth() []*Credential {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	var unhealthy []*Credential
	now := time.Now().UTC()

	for _, c := range cm.credentials {
		if now.After(c.ExpiresAt) {
			c.Healthy = false
			unhealthy = append(unhealthy, c)
		}
	}
	return unhealthy
}

// NeedsRotation returns true if any credential needs rotation.
func (cm *CredentialManager) NeedsRotation() bool {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	now := time.Now().UTC()
	for _, c := range cm.credentials {
		if now.After(c.ExpiresAt) || !c.Healthy {
			return true
		}
	}
	return false
}

// Count returns the number of managed credentials.
func (cm *CredentialManager) Count() int {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return len(cm.credentials)
}

// ── Helpers ──────────────────────────────────────────────────────────────

func hashSecret(secret string) string {
	h := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(h[:])
}
