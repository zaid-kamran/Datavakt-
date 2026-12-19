package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type TestCase struct {
	ID        int             `json:"id"`
	Name      string          `json:"name"`
	SourceID  int             `json:"source_id"`
	CheckType string          `json:"check_type"`
	Expected  json.RawMessage `json:"expected"`
	CreatedAt time.Time       `json:"created_at"`
}

type TestCaseInput struct {
	Name      string          `json:"name"`
	SourceID  int             `json:"source_id"`
	CheckType string          `json:"check_type"`
	Expected  json.RawMessage `json:"expected"`
}

func addTestCaseHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var in TestCaseInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(in.Name) == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}
	if in.SourceID <= 0 {
		http.Error(w, "source_id is required", http.StatusBadRequest)
		return
	}
	if in.CheckType == "" {
		http.Error(w, "check_type is required", http.StatusBadRequest)
		return
	}
	if len(in.Expected) == 0 {
		http.Error(w, "expected is required", http.StatusBadRequest)
		return
	}

	ctx := context.Background()
	var tc TestCase
	err := db.QueryRow(ctx,
		`INSERT INTO test_cases (name, source_id, check_type, expected)
		 VALUES ($1, $2, $3, $4::jsonb)
		 RETURNING id, name, source_id, check_type, expected, created_at`,
		in.Name, in.SourceID, in.CheckType, string(in.Expected)).
		Scan(&tc.ID, &tc.Name, &tc.SourceID, &tc.CheckType, &tc.Expected, &tc.CreatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			http.Error(w, "test case with this name already exists for this source", http.StatusConflict)
			return
		}
		if strings.Contains(err.Error(), "foreign key") {
			http.Error(w, "source_id does not exist", http.StatusBadRequest)
			return
		}
		http.Error(w, "store failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(tc)
}

func listTestCasesHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	sourceID := r.URL.Query().Get("source_id")

	ctx := context.Background()
	var rows pgx.Rows
	var err error
	if sourceID != "" {
		rows, err = db.Query(ctx,
			`SELECT id, name, source_id, check_type, expected, created_at
			 FROM test_cases WHERE source_id = $1 ORDER BY id DESC`, sourceID)
	} else {
		rows, err = db.Query(ctx,
			`SELECT id, name, source_id, check_type, expected, created_at
			 FROM test_cases ORDER BY id DESC LIMIT 500`)
	}
	if err != nil {
		http.Error(w, "Failed to fetch test cases", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	out := []TestCase{}
	for rows.Next() {
		var tc TestCase
		if err := rows.Scan(&tc.ID, &tc.Name, &tc.SourceID, &tc.CheckType, &tc.Expected, &tc.CreatedAt); err != nil {
			continue
		}
		out = append(out, tc)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}
