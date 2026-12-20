package main

import (
	"encoding/json"
	"net/http"
	"time"
)

type AgentView struct {
	ID             int       `json:"id"`
	OrganisationID int       `json:"organisation_id"`
	AISystemID     *int      `json:"ai_system_id,omitempty"`
	Name           string    `json:"name"`
	Description    string    `json:"description,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

func listAgentsHandler(w http.ResponseWriter, r *http.Request) {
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
		SELECT id, organisation_id, ai_system_id, name, COALESCE(description,''), created_at
		FROM agents WHERE organisation_id = $1 ORDER BY id DESC LIMIT 200`, orgID)
	if err != nil {
		http.Error(w, "Failed to fetch", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	out := []AgentView{}
	for rows.Next() {
		var a AgentView
		if err := rows.Scan(&a.ID, &a.OrganisationID, &a.AISystemID, &a.Name, &a.Description, &a.CreatedAt); err != nil {
			continue
		}
		out = append(out, a)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}
