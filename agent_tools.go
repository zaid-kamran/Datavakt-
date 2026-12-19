package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type AgentCallRequest struct {
	AgentID int                    `json:"agent_id"`
	Tool    string                 `json:"tool"`
	Args    map[string]interface{} `json:"args,omitempty"`
}

type AgentCallResponse struct {
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason"`
	Tool    string `json:"tool"`
	AgentID int    `json:"agent_id"`
}

// agentCallHandler — the tool-call gate.
// The agent (or the app calling on its behalf) asks "may I call tool X?".
// The answer comes from the agent_tools table — NOT from the prompt,
// NOT from the LLM.
func agentCallHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	orgID, err := organisationFromHeader(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var req AgentCallRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if req.AgentID <= 0 {
		http.Error(w, "agent_id is required", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Tool) == "" {
		http.Error(w, "tool is required", http.StatusBadRequest)
		return
	}

	ctx := context.Background()

	// 1. The agent must exist AND belong to the caller's organisation
	var aiSystemID *int
	err = db.QueryRow(ctx,
		`SELECT ai_system_id FROM agents WHERE id = $1 AND organisation_id = $2`,
		req.AgentID, orgID).Scan(&aiSystemID)
	if err != nil {
		http.Error(w, "agent not found for this organisation", http.StatusNotFound)
		return
	}

	// 2. The tool must be registered for this agent
	var allowed bool
	var note string
	err = db.QueryRow(ctx,
		`SELECT allowed, COALESCE(note,'') FROM agent_tools WHERE agent_id = $1 AND tool = $2`,
		req.AgentID, req.Tool).Scan(&allowed, &note)
	if err != nil {
		// Unknown tool → default deny
		recordAgentCall(ctx, orgID, req.AgentID, req.Tool, false, "tool not registered for this agent")
		http.Error(w, "tool not permitted: "+req.Tool, http.StatusForbidden)
		return
	}

	if !allowed {
		reason := "tool denied by agent policy"
		if note != "" {
			reason = reason + ": " + note
		}
		recordAgentCall(ctx, orgID, req.AgentID, req.Tool, false, reason)
		http.Error(w, "tool not permitted: "+req.Tool+" ("+reason+")", http.StatusForbidden)
		return
	}

	// 3. Allowed → record the allow, return the decision
	recordAgentCall(ctx, orgID, req.AgentID, req.Tool, true, "allowed by agent policy")

	// Note: today the "tool" is not actually executed — the point of Day 10 is
	// the permission gate. The actual implementations of read_incidents etc.
	// come in the next phases (Day 12+ / Phase 2 in the 6-month programme).
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(AgentCallResponse{
		Allowed: true,
		Reason:  "allowed by agent policy",
		Tool:    req.Tool,
		AgentID: req.AgentID,
	})
}

// recordAgentCall — append the call to gateway_events with a dedicated
// status ("agent_call") so the audit trail keeps it.
func recordAgentCall(ctx context.Context, orgID int, agentID int, tool string, allowed bool, reason string) {
	status := "agent_call_ok"
	httpStatus := 200
	action := "allow"
	if !allowed {
		status = "agent_call_denied"
		httpStatus = 403
		action = "block"
	}
	preview := fmt.Sprintf("agent_id=%d tool=%s", agentID, tool)
	_, _ = db.Exec(ctx,
		`INSERT INTO gateway_events
		   (organisation_id, ai_system_id, model, prompt_preview, prompt_length,
		    status, http_status, latency_ms, policy_action, policy_rule, policy_reason)
		 VALUES ($1, NULL, NULL, $2, $3, $4, $5, 0, $6, $7, $8)`,
		orgID, preview, len(preview), status, httpStatus, action, "agent_tool", reason)
}

// --- endpoints to set up agent + tools for a test -------------------------

type AgentInput struct {
	Name         string `json:"name"`
	AI_SYSTEM_ID *int   `json:"ai_system_id,omitempty"`
	Description  string `json:"description,omitempty"`
}

type AgentToolInput struct {
	Tool    string `json:"tool"`
	Allowed bool   `json:"allowed"`
	Note    string `json:"note,omitempty"`
}

func createAgentHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	orgID, err := organisationFromHeader(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var in AgentInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(in.Name) == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}

	ctx := context.Background()
	var id int64
	var createdAt time.Time
	err = db.QueryRow(ctx,
		`INSERT INTO agents (organisation_id, ai_system_id, name, description)
		 VALUES ($1, $2, $3, NULLIF($4,''))
		 RETURNING id, created_at`,
		orgID, in.AI_SYSTEM_ID, in.Name, in.Description).Scan(&id, &createdAt)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			http.Error(w, "agent with this name already exists", http.StatusConflict)
			return
		}
		http.Error(w, "store failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id": id, "organisation_id": orgID, "name": in.Name, "created_at": createdAt,
	})
}

func addAgentToolHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	orgID, err := organisationFromHeader(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// /api/agents/<id>/tools
	path := strings.Trim(r.URL.Path, "/")
	parts := strings.Split(path, "/")
	if len(parts) != 4 || parts[0] != "api" || parts[1] != "agents" || parts[3] != "tools" {
		http.Error(w, "Bad path. Use POST /api/agents/<id>/tools", http.StatusBadRequest)
		return
	}
	agentID := parts[2]

	// Confirm the agent belongs to this org
	var existing int
	if err := db.QueryRow(r.Context(),
		`SELECT id FROM agents WHERE id = $1 AND organisation_id = $2`,
		agentID, orgID).Scan(&existing); err != nil {
		http.Error(w, "agent not found for this organisation", http.StatusNotFound)
		return
	}

	var in AgentToolInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || strings.TrimSpace(in.Tool) == "" {
		http.Error(w, "tool is required", http.StatusBadRequest)
		return
	}

	_, err = db.Exec(r.Context(),
		`INSERT INTO agent_tools (agent_id, tool, allowed, note)
		 VALUES ($1, $2, $3, NULLIF($4,''))
		 ON CONFLICT (agent_id, tool) DO UPDATE
		   SET allowed = EXCLUDED.allowed, note = EXCLUDED.note`,
		agentID, in.Tool, in.Allowed, in.Note)
	if err != nil {
		http.Error(w, "store failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"agent_id": agentID, "tool": in.Tool, "allowed": in.Allowed,
	})
}
