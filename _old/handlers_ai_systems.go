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

type AISystem struct {
	ID             int       `json:"id"`
	OrganisationID int       `json:"organisation_id"`
	Name           string    `json:"name"`
	Provider       string    `json:"provider"`
	Model          string    `json:"model,omitempty"`
	Environment    string    `json:"environment,omitempty"`
	Owner          string    `json:"owner,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type AISystemInput struct {
	Name        string `json:"name"`
	Provider    string `json:"provider"`
	Model       string `json:"model"`
	Environment string `json:"environment"`
	Owner       string `json:"owner"`
}

// organisationFromHeader reads X-Organisation-Id. It is the *caller's* org.
// Every query below filters by this value — that is the application-level
// boundary that pairs with the organisation_id column from Day 2.
func organisationFromHeader(r *http.Request) (int, error) {
	h := strings.TrimSpace(r.Header.Get("X-Organisation-Id"))
	if h == "" {
		return 0, fmt.Errorf("X-Organisation-Id header is required")
	}
	n, err := strconv.Atoi(h)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("X-Organisation-Id must be a positive integer")
	}
	return n, nil
}

func createAISystemHandler(w http.ResponseWriter, r *http.Request) {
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

	var in AISystemInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(in.Name) == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(in.Provider) == "" {
		http.Error(w, "provider is required", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(in.Model) == "" {
		http.Error(w, "model is required", http.StatusBadRequest)
		return
	}

	ctx := context.Background()
	var sys AISystem
	err = db.QueryRow(ctx,
		`INSERT INTO ai_systems (organisation_id, name, provider, model, environment, owner)
		 VALUES ($1, $2, $3, $4, NULLIF($5,''), NULLIF($6,''))
		 RETURNING id, organisation_id, name, provider, COALESCE(model,''), COALESCE(environment,''), COALESCE(owner,''), created_at`,
		orgID, in.Name, in.Provider, in.Model, in.Environment, in.Owner).
		Scan(&sys.ID, &sys.OrganisationID, &sys.Name, &sys.Provider, &sys.Model, &sys.Environment, &sys.Owner, &sys.CreatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			http.Error(w, "AI system with this name already exists for this organisation", http.StatusConflict)
			return
		}
		if strings.Contains(err.Error(), "foreign key") {
			http.Error(w, "organisation does not exist", http.StatusBadRequest)
			return
		}
		http.Error(w, "store failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(sys)
}

func listAISystemsHandler(w http.ResponseWriter, r *http.Request) {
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
		`SELECT id, organisation_id, name, provider, COALESCE(model,''), COALESCE(environment,''), COALESCE(owner,''), created_at
		 FROM ai_systems WHERE organisation_id = $1 ORDER BY id DESC`, orgID)
	if err != nil {
		http.Error(w, "Failed to fetch", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	out := []AISystem{}
	for rows.Next() {
		var s AISystem
		if err := rows.Scan(&s.ID, &s.OrganisationID, &s.Name, &s.Provider, &s.Model, &s.Environment, &s.Owner, &s.CreatedAt); err != nil {
			continue
		}
		out = append(out, s)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

func getAISystemHandler(w http.ResponseWriter, r *http.Request) {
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

	path := strings.Trim(r.URL.Path, "/")
	parts := strings.Split(path, "/")
	if len(parts) != 3 || parts[0] != "api" || parts[1] != "ai-systems" {
		http.Error(w, "Bad path. Use GET /api/ai-systems/<id>", http.StatusBadRequest)
		return
	}
	idStr := parts[2]
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	ctx := context.Background()
	var s AISystem
	err = db.QueryRow(ctx,
		`SELECT id, organisation_id, name, provider, COALESCE(model,''), COALESCE(environment,''), COALESCE(owner,''), created_at
		 FROM ai_systems WHERE id = $1 AND organisation_id = $2`, id, orgID).
		Scan(&s.ID, &s.OrganisationID, &s.Name, &s.Provider, &s.Model, &s.Environment, &s.Owner, &s.CreatedAt)
	if err != nil {
		// The row does not exist OR belongs to another organisation.
		// The caller gets the same answer in both cases — it must not
		// learn that a system exists in another org.
		http.Error(w, "AI system not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s)
}

func updateAISystemHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	orgID, err := organisationFromHeader(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	path := strings.Trim(r.URL.Path, "/")
	parts := strings.Split(path, "/")
	if len(parts) != 3 || parts[0] != "api" || parts[1] != "ai-systems" {
		http.Error(w, "Bad path. Use PUT /api/ai-systems/<id>", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(parts[2])
	if err != nil || id <= 0 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var in AISystemInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(in.Name) == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}

	ctx := context.Background()
	var s AISystem
	err = db.QueryRow(ctx,
		`UPDATE ai_systems
		 SET name = $1, provider = $2, model = $3, environment = NULLIF($4,''), owner = NULLIF($5,'')
		 WHERE id = $6 AND organisation_id = $7
		 RETURNING id, organisation_id, name, provider, COALESCE(model,''), COALESCE(environment,''), COALESCE(owner,''), created_at`,
		in.Name, in.Provider, in.Model, in.Environment, in.Owner, id, orgID).
		Scan(&s.ID, &s.OrganisationID, &s.Name, &s.Provider, &s.Model, &s.Environment, &s.Owner, &s.CreatedAt)
	if err != nil {
		http.Error(w, "AI system not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s)
}
