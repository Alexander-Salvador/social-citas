// OVAV cPanel v5.0 — Route registration.
//
// All API routes registered here. Exact match + prefix match.
// Contract matches Python router.py (only endpoints the frontend uses).

package main

func registerRoutes() {
	// ── Core ───────────────────────────────────────────────────────────────
	addRoute("GET", "/", spaIngress)
	addRoute("GET", "/health", handleHealth)
	addRoute("GET", "/api/v1/health", handleHealth)
	addRoute("GET", "/api/v1/status", handleStatus)

	// ── Static assets ──────────────────────────────────────────────────────
	// Prefix routes for static files (Vite build output)
	addPrefix("GET", "/assets/", serveAsset)
	addPrefix("GET", "/css/", serveAsset)

	// ── Validators ─────────────────────────────────────────────────────────
	addRoute("GET", "/api/v1/validators", handleValidatorsList)
	addRoute("POST", "/api/v1/validators/run", handleValidatorsRun)
	addPrefix("GET", "/api/v1/validators/status/", handleValidatorsStatus)

	// ── Security ───────────────────────────────────────────────────────────
	addRoute("GET", "/api/v1/security/audit-log", handleAuditLog)
	addRoute("DELETE", "/api/v1/security/canary-alarms", handleClearAlarms)
	addRoute("GET", "/api/v1/security/living-integrity", handleLivingIntegrity)
	addRoute("GET", "/api/v1/security/defense/status", handleDefenseStatus)
	addRoute("POST", "/api/v1/security/defense/scan", handleDefenseScan)

	// ── Memory ─────────────────────────────────────────────────────────────
	addRoute("GET", "/api/v1/memory/status", handleMemoryStatus)
	addRoute("GET", "/api/v1/memory/ledger", handleLedger)
	addRoute("GET", "/api/v1/memory/beliefs", handleBeliefs)
	// ── Agents ─────────────────────────────────────────────────────────────
	addRoute("GET", "/api/v1/agents", handleAgentList)
	addRoute("GET", "/api/v1/agents/topology", handleTopology)
	addRoute("GET", "/api/v1/agents/profiles", handleServiceProfiles)
	addRoute("GET", "/api/v1/agents/permissions", handlePermissions)

	// ── Profiles ───────────────────────────────────────────────────────────
	addRoute("GET", "/api/v1/profiles", handleProfileList)
	addRoute("POST", "/api/v1/profiles/apply", handleProfileApply)

	// ── Governor ───────────────────────────────────────────────────────────
	addRoute("GET", "/api/v1/governor/health", handleGovernorHealth)
	addRoute("GET", "/api/v1/governor/decisions", handleGovernorDecisions)
	addRoute("GET", "/api/v1/governor/tasks", handleGovernorTasks)
	addRoute("POST", "/api/v1/governor/tasks", handleGovernorTasks)
	addRoute("POST", "/api/v1/governor/trust", handleGovernorTrust)

	// ── System ─────────────────────────────────────────────────────────────
	addRoute("GET", "/api/v1/system/health", handleSystemHealth)
	addPrefix("GET", "/api/v1/system/registry/", handleRegistry)
	addRoute("GET", "/api/v1/system/config", handleConfig)
	addRoute("GET", "/api/v1/system/sbom", handleSBOM)
	addRoute("GET", "/api/v1/system/kc", handleKCStatus)
	addRoute("GET", "/api/v1/system/operations", handleOperations)

	// ── Economy ────────────────────────────────────────────────────────────
	addRoute("GET", "/api/v1/economy", handleEconomyDetail)

	// ── Git ────────────────────────────────────────────────────────────────
	addRoute("GET", "/api/v1/git/branches", handleGitBranches)
	addRoute("GET", "/api/v1/git/log", handleGitLog)
	addRoute("GET", "/api/v1/git/worktrees", handleGitWorktrees)
	addRoute("POST", "/api/v1/git/fetch", handleGitFetch)

	// ── Auth (NEW v5.0) ────────────────────────────────────────────────────
	addRoute("POST", "/api/v1/auth/login", handleAuthLogin)
	addRoute("GET", "/api/v1/auth/session", handleAuthSession)
	addRoute("GET", "/api/v1/auth/config", handleAuthConfig)
	addPrefix("GET", "/api/v1/auth/oauth/", handleOAuthCallback)      // GOV-010: GET for Google redirect
	addRoute("GET", "/api/v1/auth/oauth/google", handleOAuthCallback) // GOV-010: exact match fallback
	addPrefix("POST", "/api/v1/auth/oauth/", handleOAuthCallback)
	addRoute("POST", "/api/v1/auth/cli-verify", handleCLIVerify)

	// ── Admin Login (GOV-010) — branded OVAV login page ──────────────────
	addRoute("GET", "/login", handleLoginPage)
	addRoute("GET", "/login/verify", handleTOTPPage)
	addRoute("POST", "/api/v1/auth/admin-login", handleAdminLogin)
	addRoute("GET", "/api/v1/auth/oauth-url", handleOAuthURL)
	addRoute("GET", "/api/v1/auth/login-challenge", handleLoginChallenge)
	addRoute("POST", "/api/v1/auth/totp/setup", handleTOTPSetup)
	addRoute("POST", "/api/v1/auth/totp/verify", handleTOTPVerify)

	// ── Product (v5.2 GOV-007) ─────────────────────────────────────────────
	addRoute("GET", "/api/v1/product/version", handleProductVersion)
	addRoute("POST", "/api/v1/product/update", handleProductUpdate)

	// ── Product Sync (GOV-009) — Protected: auth + rate-limited ──────────
	addRoute("GET", "/api/v1/product/sync/status", syncProtect(handleProductSyncStatus))
	addRoute("POST", "/api/v1/product/sync/stage", syncProtect(handleProductSyncStage))
	addRoute("POST", "/api/v1/product/sync/push", syncProtect(handleProductSyncPush))
	addRoute("POST", "/api/v1/product/sync/apply", syncProtect(handleProductSyncApply))

	// ── SSE Events (v5.2 GOV-007) ──────────────────────────────────────────
	addRoute("GET", "/api/v1/events", handleEventsSSE)
}

// ── Additional handler aliases for exact path matching ───────────────────────

func init() {
	// Ensure static asset routes handle path variations
	// The router handles prefix matching for /assets/* and /css/*
}

// force rebuild 1782749473
