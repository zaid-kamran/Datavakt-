package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type Policy struct {
	ID             int             `json:"id"`
	OrganisationID int             `json:"organisation_id"`
	Name           string          `json:"name"`
	RuleType       string          `json:"rule_type"`
	RuleConfig     json.RawMessage `json:"rule_config"`
	Enabled        bool            `json:"enabled"`
	CreatedAt      time.Time       `json:"created_at"`
}

func listPoliciesHandler(w http.ResponseWriter, r *http.Request) {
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
		SELECT id, organisation_id, name, rule_type, rule_config, enabled, created_at
		FROM policies WHERE organisation_id = $1 ORDER BY id DESC LIMIT 200`, orgID)
	if err != nil {
		http.Error(w, "Failed to fetch", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	out := []Policy{}
	for rows.Next() {
		var p Policy
		if err := rows.Scan(&p.ID, &p.OrganisationID, &p.Name, &p.RuleType,
			&p.RuleConfig, &p.Enabled, &p.CreatedAt); err != nil {
			continue
		}
		out = append(out, p)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

type PolicyInput struct {
	Name       string          `json:"name"`
	RuleType   string          `json:"rule_type"`
	RuleConfig json.RawMessage `json:"rule_config"`
	Enabled    *bool           `json:"enabled,omitempty"`
}

func createPolicyHandler(w http.ResponseWriter, r *http.Request) {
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
	var in PolicyInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(in.Name) == "" || strings.TrimSpace(in.RuleType) == "" {
		http.Error(w, "name and rule_type are required", http.StatusBadRequest)
		return
	}
	enabled := true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	if len(in.RuleConfig) == 0 {
		in.RuleConfig = json.RawMessage(`{}`)
	}

	var p Policy
	err = db.QueryRow(r.Context(), `
		INSERT INTO policies (organisation_id, name, rule_type, rule_config, enabled)
		VALUES ($1, $2, $3, $4::jsonb, $5)
		RETURNING id, organisation_id, name, rule_type, rule_config, enabled, created_at`,
		orgID, in.Name, in.RuleType, string(in.RuleConfig), enabled).
		Scan(&p.ID, &p.OrganisationID, &p.Name, &p.RuleType, &p.RuleConfig, &p.Enabled, &p.CreatedAt)
	if err != nil {
		http.Error(w, "store failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(p)
}
