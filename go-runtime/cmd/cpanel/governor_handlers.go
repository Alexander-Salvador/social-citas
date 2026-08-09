// OVAV cPanel v58.0 — Governor API handlers.
//
// GET  /api/v1/governor/health      — Unified health scores
// GET  /api/v1/governor/decisions   — Active governance decisions
// GET  /api/v1/governor/tasks       — Delegation task queue
// POST /api/v1/governor/trust       — Trust verification
//
// Wires internal/governor/ into the cPanel API.

package main

import (
	"encoding/json"
	"net/http"

	"github.com/ovav/ovav/internal/governor"
)

// ── Governor health ──────────────────────────────────────────────────────────

func handleGovernorHealth(w http.ResponseWriter, r *http.Request) {
	p, f, t, _ := governor.QuickIntegrityMesh()
	integrity := governor.IntegrityMeshHealth(p, f, t)

	o, wC, c, _ := governor.QuickSelfDiagnosis() // wC to avoid shadowing http.ResponseWriter w
	sd := governor.SelfDiagnosisHealth(o, wC, c)

	avg, max, events, escalation := governor.QuickPainScorer()
	pain := governor.PainScorerHealth(avg, max, events, escalation)

	health := governor.ComputeUnifiedHealth(integrity, sd, pain)

	sendOK(w, map[string]interface{}{
		"status": "ok",
		"health": health,
	})
}

// ── Governor decisions ───────────────────────────────────────────────────────

func handleGovernorDecisions(w http.ResponseWriter, r *http.Request) {
	state := governor.GatherSystemState()
	decisions := governor.Decide(state)

	response := map[string]interface{}{
		"status":      "ok",
		"decisions":   decisions,
		"count":       len(decisions),
		"critical":    governor.HasCriticalDecisions(decisions),
		"by_priority": governor.CountByPriority(decisions),
	}

	statusCode := http.StatusOK
	if governor.HasCriticalDecisions(decisions) {
		statusCode = http.StatusMultiStatus // 207 — attention required
	}
	sendJSON(w, response, statusCode)
}

// ── Governor tasks (delegation queue) ────────────────────────────────────────

var globalTaskQueue = governor.NewTaskQueue()

func handleGovernorTasks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		tasks := globalTaskQueue.GetAll()
		counts := globalTaskQueue.CountByStatus()
		sendOK(w, map[string]interface{}{
			"status": "ok",
			"tasks":  tasks,
			"counts": counts,
			"total":  globalTaskQueue.Count(),
		})

	case http.MethodPost:
		state := governor.GatherSystemState()
		decisions := governor.Decide(state)
		tasks := globalTaskQueue.DispatchFromDecisions(decisions)

		sendJSON(w, map[string]interface{}{
			"status":        "ok",
			"dispatched":    len(tasks),
			"tasks":         tasks,
			"total_pending": globalTaskQueue.Count(),
		}, http.StatusCreated)

	default:
		sendError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// ── Governor trust verification ──────────────────────────────────────────────

func handleGovernorTrust(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, "POST required", http.StatusMethodNotAllowed)
		return
	}

	var input struct {
		LeadName string   `json:"lead_name"`
		Claims   []string `json:"claims"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		sendError(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	result := governor.VerifyTrust(governor.TrustInput{
		LeadName:     input.LeadName,
		OutputClaims: input.Claims,
	})

	statusCode := http.StatusOK
	if !result.Passed {
		statusCode = http.StatusUnprocessableEntity
	}

	sendJSON(w, map[string]interface{}{
		"status": "ok",
		"result": result,
	}, statusCode)
}
