package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type ExternalAPI struct {
	ID             int               `json:"id"`
	OrganisationID int               `json:"organisation_id"`
	Name           string            `json:"name"`
	BaseURL        string            `json:"base_url"`
	Method         string            `json:"method"`
	Headers        map[string]string `json:"headers"`
	SampleBody     json.RawMessage   `json:"sample_body,omitempty"`
	ExpectedSchema json.RawMessage   `json:"expected_schema,omitempty"`
	Active         bool              `json:"active"`
	CreatedAt      time.Time         `json:"created_at"`
}

type ExternalAPICheckResult struct {
	APIID          int      `json:"api_id"`
	OK             bool     `json:"ok"`
	StatusCode     int      `json:"status_code,omitempty"`
	LatencyMs      int      `json:"latency_ms"`
	SchemaOK       *bool    `json:"schema_ok,omitempty"`
	SensitiveFound []string `json:"sensitive_found,omitempty"`
	Error          string   `json:"error,omitempty"`
}

func listExternalAPIsHandler(w http.ResponseWriter, r *http.Request) {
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
		SELECT id, organisation_id, name, base_url, method, headers, sample_body, expected_schema, active, created_at
		FROM external_apis WHERE organisation_id = $1 ORDER BY id DESC`, orgID)
	if err != nil {
		http.Error(w, "Failed to fetch", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	out := []ExternalAPI{}
	for rows.Next() {
		var a ExternalAPI
		var headersJSON, bodyJSON, schemaJSON []byte
		if err := rows.Scan(&a.ID, &a.OrganisationID, &a.Name, &a.BaseURL, &a.Method,
			&headersJSON, &bodyJSON, &schemaJSON, &a.Active, &a.CreatedAt); err != nil {
			continue
		}
		_ = json.Unmarshal(headersJSON, &a.Headers)
		if len(bodyJSON) > 0 {
			a.SampleBody = bodyJSON
		}
		if len(schemaJSON) > 0 {
			a.ExpectedSchema = schemaJSON
		}
		out = append(out, a)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

func createExternalAPIHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	orgID, err := organisationFromHeader(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var in ExternalAPI
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(in.Name) == "" || strings.TrimSpace(in.BaseURL) == "" {
		http.Error(w, "name and base_url are required", http.StatusBadRequest)
		return
	}
	if in.Method == "" {
		in.Method = "GET"
	}
	headersJSON, _ := json.Marshal(in.Headers)
	sampleJSON := in.SampleBody
	if len(sampleJSON) == 0 {
		sampleJSON = json.RawMessage("null")
	}
	schemaJSON := in.ExpectedSchema
	if len(schemaJSON) == 0 {
		schemaJSON = json.RawMessage("null")
	}

	var id int
	err = db.QueryRow(r.Context(), `
		INSERT INTO external_apis (organisation_id, name, base_url, method, headers, sample_body, expected_schema)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id`,
		orgID, in.Name, in.BaseURL, in.Method, headersJSON, sampleJSON, schemaJSON).Scan(&id)
	if err != nil {
		http.Error(w, "Store failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{"id": id, "name": in.Name})
}

func checkExternalAPIHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	orgID, err := organisationFromHeader(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 4 || parts[0] != "api" || parts[1] != "external-apis" || parts[3] != "check" {
		http.Error(w, "Bad path. Use POST /api/external-apis/<id>/check", http.StatusBadRequest)
		return
	}
	apiID := parts[2]

	var a ExternalAPI
	var headersJSON, bodyJSON, schemaJSON []byte
	err = db.QueryRow(r.Context(), `
		SELECT id, name, base_url, method, headers, sample_body, expected_schema
		FROM external_apis WHERE id = $1 AND organisation_id = $2`, apiID, orgID).
		Scan(&a.ID, &a.Name, &a.BaseURL, &a.Method, &headersJSON, &bodyJSON, &schemaJSON)
	if err != nil {
		http.Error(w, "External API not found for this organisation", http.StatusNotFound)
		return
	}
	_ = json.Unmarshal(headersJSON, &a.Headers)

	start := time.Now()
	req, err := http.NewRequest(a.Method, a.BaseURL, bytes.NewReader(bodyJSON))
	if err != nil {
		http.Error(w, "Invalid request: "+err.Error(), http.StatusBadRequest)
		return
	}
	for k, v := range a.Headers {
		req.Header.Set(k, v)
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	latency := int(time.Since(start).Milliseconds())
	result := ExternalAPICheckResult{APIID: a.ID, LatencyMs: latency}

	if err != nil {
		result.OK = false
		result.Error = err.Error()
		recordCheck(r, orgID, a.ID, result)
		createIncidentOnFail(r, orgID, a.ID, a.Name, result)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
		return
	}
	defer resp.Body.Close()
	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	result.StatusCode = resp.StatusCode
	result.OK = resp.StatusCode >= 200 && resp.StatusCode < 300

	if len(schemaJSON) > 0 && string(schemaJSON) != "null" {
		ok := validateJSONSchema(bodyBytes, schemaJSON)
		result.SchemaOK = &ok
		if !ok {
			result.OK = false
			result.Error = "Response does not match expected schema"
		}
	}

	matches := DetectSensitive(string(bodyBytes))
	if len(matches) > 0 {
		kinds := SensitiveKindsSummary(matches)
		result.SensitiveFound = strings.Split(kinds, ", ")
		result.OK = false
		if result.Error == "" {
			result.Error = "Sensitive data found in response: " + kinds
		}
	}

	recordCheck(r, orgID, a.ID, result)
	if !result.OK {
		createIncidentOnFail(r, orgID, a.ID, a.Name, result)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func recordCheck(r *http.Request, orgID int, apiID int, res ExternalAPICheckResult) {
	var sensitive string
	if len(res.SensitiveFound) > 0 {
		sensitive = strings.Join(res.SensitiveFound, ",")
	}
	_, _ = db.Exec(r.Context(), `
		INSERT INTO external_api_checks
		(api_id, organisation_id, status_code, latency_ms, ok, error, sensitive_found, schema_ok)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		apiID, orgID, res.StatusCode, res.LatencyMs, res.OK, res.Error, sensitive, res.SchemaOK)
}

func createIncidentOnFail(r *http.Request, orgID int, apiID int, apiName string, res ExternalAPICheckResult) {
	rule := "external_api_failure"
	if len(res.SensitiveFound) > 0 {
		rule = "external_api_sensitive_leak"
	}
	desc := fmt.Sprintf("External API %q (id=%d) check failed: %s", apiName, apiID, res.Error)
	_, _ = db.Exec(r.Context(), `
		INSERT INTO incidents (organisation_id, rule, source, description, status)
		VALUES ($1, $2, $3, $4, 'open')`,
		orgID, rule, "external_api_check", desc)
}

func validateJSONSchema(body []byte, expected []byte) bool {
	var got map[string]any
	if err := json.Unmarshal(body, &got); err != nil {
		return false
	}
	var exp map[string]any
	if err := json.Unmarshal(expected, &exp); err != nil {
		return true
	}
	for k, v := range exp {
		gotV, ok := got[k]
		if !ok {
			return false
		}
		if v != nil {
			expType := fmt.Sprintf("%T", v)
			gotType := fmt.Sprintf("%T", gotV)
			if expType != gotType && !(strings.Contains(expType, "float64") && strings.Contains(gotType, "float64")) {
				return false
			}
		}
	}
	return true
}
