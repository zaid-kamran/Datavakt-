package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type SecurityIncident struct {
	ID             int             `json:"id"`
	OrganisationID int             `json:"organisation_id"`
	AISystemID     *int            `json:"ai_system_id,omitempty"`
	GatewayEventID *int            `json:"gateway_event_id,omitempty"`
	PolicyRule     string          `json:"policy_rule"`
	PolicyAction   string          `json:"policy_action"`
	Reason         string          `json:"reason"`
	Evidence       json.RawMessage `json:"evidence,omitempty"`
	Status         string          `json:"status"`
	FirstSeenAt    time.Time       `json:"first_seen_at"`
	LastSeenAt     time.Time       `json:"last_seen_at"`
	Occurrences    int             `json:"occurrences"`
	ResolvedAt     *time.Time      `json:"resolved_at,omitempty"`
	ResolvedBy     string          `json:"resolved_by,omitempty"`
}

func listSecurityIncidentsHandler(w http.ResponseWriter, r *http.Request) {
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

	ctx := context.Background()
	rows, err := db.Query(ctx,
		`SELECT id, organisation_id, ai_system_id, gateway_event_id, policy_rule, policy_action,
		        reason, evidence, status, first_seen_at, last_seen_at, occurrences, resolved_at,
		        COALESCE(resolved_by, '')
		 FROM security_incidents WHERE organisation_id = $1 ORDER BY id DESC LIMIT 200`, orgID)
	if err != nil {
		http.Error(w, "Failed to fetch", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	out := []SecurityIncident{}
	for rows.Next() {
		var si SecurityIncident
		var ev []byte
		if err := rows.Scan(&si.ID, &si.OrganisationID, &si.AISystemID, &si.GatewayEventID,
			&si.PolicyRule, &si.PolicyAction, &si.Reason, &ev, &si.Status,
			&si.FirstSeenAt, &si.LastSeenAt, &si.Occurrences, &si.ResolvedAt, &si.ResolvedBy); err != nil {
			continue
		}
		if len(ev) > 0 {
			si.Evidence = ev
		}
		out = append(out, si)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

func getSecurityIncidentHandler(w http.ResponseWriter, r *http.Request) {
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

	// /api/security-incidents/<id>
	path := strings.Trim(r.URL.Path, "/")
	parts := strings.Split(path, "/")
	if len(parts) != 3 || parts[0] != "api" || parts[1] != "security-incidents" {
		http.Error(w, "Bad path. Use GET /api/security-incidents/<id>", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(parts[2])
	if err != nil || id <= 0 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	ctx := context.Background()
	var si SecurityIncident
	var ev []byte
	err = db.QueryRow(ctx,
		`SELECT id, organisation_id, ai_system_id, gateway_event_id, policy_rule, policy_action,
		        reason, evidence, status, first_seen_at, last_seen_at, occurrences, resolved_at,
		        COALESCE(resolved_by, '')
		 FROM security_incidents WHERE id = $1 AND organisation_id = $2`, id, orgID).
		Scan(&si.ID, &si.OrganisationID, &si.AISystemID, &si.GatewayEventID,
			&si.PolicyRule, &si.PolicyAction, &si.Reason, &ev, &si.Status,
			&si.FirstSeenAt, &si.LastSeenAt, &si.Occurrences, &si.ResolvedAt, &si.ResolvedBy)
	if err != nil {
		http.Error(w, "Security incident not found", http.StatusNotFound)
		return
	}
	if len(ev) > 0 {
		si.Evidence = ev
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(si)
}

func resolveSecurityIncidentHandler(w http.ResponseWriter, r *http.Request) {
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

	// /api/security-incidents/<id>/resolve
	path := strings.Trim(r.URL.Path, "/")
	parts := strings.Split(path, "/")
	if len(parts) != 4 || parts[0] != "api" || parts[1] != "security-incidents" || parts[3] != "resolve" {
		http.Error(w, "Bad path. Use POST /api/security-incidents/<id>/resolve", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(parts[2])
	if err != nil || id <= 0 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	// who resolved? Optional header; stored for the audit record
	by := strings.TrimSpace(r.Header.Get("X-Resolved-By"))
	if by == "" {
		by = "unknown"
	}

	ctx := context.Background()
	var si SecurityIncident
	var ev []byte
	err = db.QueryRow(ctx, `
		UPDATE security_incidents
		SET status = 'resolved', resolved_at = NOW(), resolved_by = $1
		WHERE id = $2 AND organisation_id = $3 AND status = 'open'
		RETURNING id, organisation_id, ai_system_id, gateway_event_id, policy_rule, policy_action,
		          reason, evidence, status, first_seen_at, last_seen_at, occurrences, resolved_at,
		          COALESCE(resolved_by, '')`,
		by, id, orgID).
		Scan(&si.ID, &si.OrganisationID, &si.AISystemID, &si.GatewayEventID,
			&si.PolicyRule, &si.PolicyAction, &si.Reason, &ev, &si.Status,
			&si.FirstSeenAt, &si.LastSeenAt, &si.Occurrences, &si.ResolvedAt, &si.ResolvedBy)
	if err != nil {
		// Could be: not found, wrong org, or already resolved (status != 'open')
		http.Error(w, "Incident not found or already resolved", http.StatusNotFound)
		return
	}
	if len(ev) > 0 {
		si.Evidence = ev
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(si)
}

// createOrUpdateSecurityIncident — called by the gateway when a request is blocked.
// It stores NO raw prompt — only the rule, action, reason, and evidence that
// came from the policy engine (which itself stores no raw prompt).
func createOrUpdateSecurityIncident(ctx context.Context, orgID int, sysID int, gatewayEventID int64, decision PolicyDecision) {
	// Unknown AI systems cannot satisfy the ai_systems FK; store NULL in that case.
	var aiSystemArg interface{}
	var exists bool
	if err := db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM ai_systems WHERE id = $1 AND organisation_id = $2)`,
		sysID, orgID).Scan(&exists); err == nil && exists {
		aiSystemArg = sysID
	}

	// Is there already an open incident for (org, system, rule)?
	var existingID int
	err := db.QueryRow(ctx, `
		SELECT id FROM security_incidents
		WHERE organisation_id = $1
		  AND ai_system_id IS NOT DISTINCT FROM $2
		  AND policy_rule = $3
		  AND status = 'open'
		LIMIT 1`, orgID, aiSystemArg, decision.Rule).Scan(&existingID)
	if err == nil {
		if _, err := db.Exec(ctx, `
			UPDATE security_incidents
			SET occurrences = occurrences + 1, last_seen_at = NOW(),
			    gateway_event_id = $1, reason = $2
			WHERE id = $3`, gatewayEventID, decision.Reason, existingID); err != nil {
			fmt.Printf("⚠️ SECURITY INCIDENT UPDATE FAILED: %v\n", err)
		}
		return
	}

	// Evidence: only the rule and action — never the raw prompt
	ev := map[string]interface{}{
		"rule":   decision.Rule,
		"action": string(decision.Action),
		"reason": decision.Reason,
	}
	evJSON, _ := json.Marshal(ev)

	_, err = db.Exec(ctx, `
		INSERT INTO security_incidents
		  (organisation_id, ai_system_id, gateway_event_id, policy_rule, policy_action, reason, evidence)
		VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb)`,
		orgID, aiSystemArg, gatewayEventID, decision.Rule, string(decision.Action), decision.Reason, string(evJSON))
	if err != nil {
		fmt.Printf("⚠️ SECURITY INCIDENT INSERT FAILED: %v\n", err)
		return
	}
	fmt.Printf("🚨 SECURITY INCIDENT CREATED [%s]: %s\n", decision.Rule, decision.Reason)
}
