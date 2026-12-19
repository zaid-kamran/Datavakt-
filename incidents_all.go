package main

import (
    "context"
    "encoding/json"
    "net/http"
    "time"
)

type IncidentAll struct {
    Kind           string          `json:"kind"`
    ID             int             `json:"id"`
    OrganisationID *int            `json:"organisation_id,omitempty"`
    Rule           string          `json:"rule"`
    Source         string          `json:"source"`
    Description    string          `json:"description"`
    Status         string          `json:"status"`
    Evidence       json.RawMessage `json:"evidence,omitempty"`
    Occurrences    int             `json:"occurrences"`
    FirstSeenAt    time.Time       `json:"first_seen_at"`
    LastSeenAt     time.Time       `json:"last_seen_at"`
    ResolvedAt     *time.Time      `json:"resolved_at,omitempty"`
}

func listIncidentsAllHandler(w http.ResponseWriter, r *http.Request) {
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
    rows, err := db.Query(ctx, `
        SELECT kind, id, organisation_id, rule, source, description, status,
               evidence, occurrences, first_seen_at, last_seen_at, resolved_at
        FROM incidents_all
        WHERE organisation_id = $1
        ORDER BY last_seen_at DESC, id DESC
        LIMIT 200`, orgID)
    if err != nil {
        http.Error(w, "Failed to fetch", http.StatusInternalServerError)
        return
    }
    defer rows.Close()

    out := []IncidentAll{}
    for rows.Next() {
        var item IncidentAll
        var ev []byte
        if err := rows.Scan(&item.Kind, &item.ID, &item.OrganisationID, &item.Rule,
            &item.Source, &item.Description, &item.Status, &ev, &item.Occurrences,
            &item.FirstSeenAt, &item.LastSeenAt, &item.ResolvedAt); err != nil {
            continue
        }
        if len(ev) > 0 {
            item.Evidence = ev
        }
        out = append(out, item)
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(out)
}
