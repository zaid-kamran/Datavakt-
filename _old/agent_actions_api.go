package main

import (
	"encoding/json"
	"net/http"
	"time"
)

type AgentActionView struct {
	ID           int64     `json:"id"`
	AISystemID   *int      `json:"ai_system_id,omitempty"`
	AISystemName string    `json:"ai_system_name,omitempty"`
	Status       string    `json:"status"`
	PolicyAction string    `json:"policy_action,omitempty"`
	PolicyReason string    `json:"policy_reason,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

func listAgentActionsHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	orgID, err := organisationFromHeader(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	rows, err := db.Query(r.Context(), `
		SELECT g.id, g.ai_system_id, COALESCE(s.name, ''),
		       g.status, COALESCE(g.policy_action, ''), COALESCE(g.policy_reason, ''), g.created_at
		FROM gateway_events g
		LEFT JOIN ai_systems s ON s.id = g.ai_system_id
		WHERE g.organisation_id = $1
		  AND g.policy_rule = 'agent_tool'
		ORDER BY g.created_at DESC
		LIMIT 10`, orgID)
	if err != nil {
		http.Error(w, "Failed to fetch", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	out := []AgentActionView{}
	for rows.Next() {
		var a AgentActionView
		if err := rows.Scan(&a.ID, &a.AISystemID, &a.AISystemName,
			&a.Status, &a.PolicyAction, &a.PolicyReason, &a.CreatedAt); err != nil {
			continue
		}
		out = append(out, a)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}
