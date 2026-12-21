package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var db *pgxpool.Pool

// --- Structs ---
type APIRequest struct {
	Name             string          `json:"name"`
	URL              string          `json:"url"`
	Status           string          `json:"status"`
	Method           string          `json:"method"`
	TimeoutMs        int             `json:"timeout_ms"`
	RequiredFields   json.RawMessage `json:"required_fields"`
	FieldTypes       json.RawMessage `json:"field_types"`
	FreshnessField   string          `json:"freshness_field"`
	FreshnessMaxAgeS *int            `json:"freshness_max_age_s"`
}

type Incident struct {
	ID          int        `json:"id"`
	SourceID    int        `json:"source_id"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	StartedAt   time.Time  `json:"started_at"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty"`
}

type HistoryRecord struct {
	ID             int       `json:"id"`
	SourceID       int       `json:"source_id"`
	StatusCode     int       `json:"status_code"`
	ResponseTimeMs int       `json:"response_time_ms"`
	CheckedAt      time.Time `json:"checked_at"`
}

type SourceRule struct {
	ID               int
	URL              string
	Method           string
	TimeoutMs        int
	RequiredFields   []string
	FieldTypes       map[string]string
	FreshnessField   string
	FreshnessMaxAgeS *int
}

type ValidationResult struct {
	Passed       bool
	FailureClass string
	Severity     string
	Description  string
	Evidence     map[string]interface{}
}

// --- CORS Helper ---
func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Organisation-Id")
}

func handleCORS(w http.ResponseWriter, r *http.Request) bool {
	allowedOrigins := map[string]bool{
		"https://datavakt-zbip.vercel.app": true,
		"http://localhost:3000":            true,
	}

	origin := r.Header.Get("Origin")
	if allowedOrigins[origin] {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Vary", "Origin")
	} else {
		w.Header().Set("Access-Control-Allow-Origin", "*")
	}

	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Organisation-Id")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return true
	}
	return false
}

// --- Handlers ---

func addSourceHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req APIRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if req.Name == "" || req.URL == "" {
		http.Error(w, "Both 'name' and 'url' are required", http.StatusBadRequest)
		return
	}
	if req.Status == "" {
		req.Status = "active"
	}
	if req.Method == "" {
		req.Method = "GET"
	}
	if req.TimeoutMs <= 0 {
		req.TimeoutMs = 2000
	}
	if len(req.RequiredFields) == 0 {
		req.RequiredFields = json.RawMessage(`[]`)
	}
	if len(req.FieldTypes) == 0 {
		req.FieldTypes = json.RawMessage(`{}`)
	}

	ctx := context.Background()
	_, err := db.Exec(ctx,
		`INSERT INTO monitored_sources
		   (name, url, status, method, timeout_ms, required_fields, field_types, freshness_field, freshness_max_age_s)
		 VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7::jsonb, NULLIF($8,''), $9)`,
		req.Name, req.URL, req.Status, req.Method, req.TimeoutMs,
		string(req.RequiredFields), string(req.FieldTypes),
		req.FreshnessField, req.FreshnessMaxAgeS,
	)
	if err != nil {
		http.Error(w, "Failed to save to database: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, "Successfully added %s to the database!", req.Name)
}

func getSourcesHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	ctx := context.Background()
	rows, err := db.Query(ctx, "SELECT id, name, url, status FROM monitored_sources")
	if err != nil {
		http.Error(w, "Failed to fetch", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var sources []APIRequest
	for rows.Next() {
		var s APIRequest
		var id int
		rows.Scan(&id, &s.Name, &s.URL, &s.Status)
		sources = append(sources, s)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sources)
}

func getIncidentsHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	ctx := context.Background()
	rows, err := db.Query(ctx, "SELECT id, source_id, description, status, started_at, resolved_at FROM incidents ORDER BY started_at DESC")
	if err != nil {
		http.Error(w, "Failed to fetch incidents", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var incidents []Incident
	for rows.Next() {
		var i Incident
		if err := rows.Scan(&i.ID, &i.SourceID, &i.Description, &i.Status, &i.StartedAt, &i.ResolvedAt); err != nil {
			continue
		}
		incidents = append(incidents, i)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(incidents)
}

func getHistoryHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	ctx := context.Background()
	rows, err := db.Query(ctx, "SELECT id, source_id, status_code, response_time_ms, checked_at FROM monitoring_history ORDER BY checked_at DESC LIMIT 50")
	if err != nil {
		http.Error(w, "Failed to fetch history", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var history []HistoryRecord
	for rows.Next() {
		var h HistoryRecord
		if err := rows.Scan(&h.ID, &h.SourceID, &h.StatusCode, &h.ResponseTimeMs, &h.CheckedAt); err != nil {
			continue
		}
		history = append(history, h)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(history)
}

func investigateHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == http.MethodOptions {
		return
	}
	incidentID := r.URL.Query().Get("id")
	if incidentID == "" {
		http.Error(w, "Missing incident id", http.StatusBadRequest)
		return
	}
	ctx := context.Background()
	var desc string
	var url string
	err := db.QueryRow(ctx, `
		SELECT i.description, s.url 
		FROM incidents i 
		JOIN monitored_sources s ON i.source_id = s.id 
		WHERE i.id = $1`, incidentID).Scan(&desc, &url)
	if err != nil {
		http.Error(w, "Incident not found", http.StatusNotFound)
		return
	}
	prompt := fmt.Sprintf(`You are DataVakt, an expert AI Site Reliability Engineer (SRE). 
A monitoring incident has occurred. 
Target URL: %s
Incident Details: "%s"

Provide a professional, short investigation report. Use exactly this format:
**Possible Cause:** (1 sentence)
**Recommended Action:** (1 sentence)
Keep your answer under 3 sentences total.`, url, desc)
	ollamaReq := map[string]interface{}{
		"model":  "qwen2.5:1.5b",
		"prompt": prompt,
		"stream": false,
	}
	jsonData, _ := json.Marshal(ollamaReq)
	resp, err := http.Post("http://localhost:11434/api/generate", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		http.Error(w, "Failed to connect to local Ollama server. Is it running?", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()
	bodyBytes, _ := io.ReadAll(resp.Body)
	var ollamaResp struct {
		Response string `json:"response"`
	}
	json.Unmarshal(bodyBytes, &ollamaResp)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"report": ollamaResp.Response})
}

// --- Validation helpers ---

func jsonType(v interface{}) string {
	switch v.(type) {
	case string:
		return "string"
	case float64:
		return "number"
	case bool:
		return "bool"
	case map[string]interface{}:
		return "object"
	case []interface{}:
		return "array"
	case nil:
		return "null"
	default:
		return "unknown"
	}
}

func parseTimeField(v interface{}) (time.Time, bool) {
	s, ok := v.(string)
	if !ok {
		return time.Time{}, false
	}
	formats := []string{
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func validateResponse(rule SourceRule, data map[string]interface{}, durationMs int64) ValidationResult {
	if rule.TimeoutMs > 0 && durationMs > int64(rule.TimeoutMs) {
		return ValidationResult{
			Passed:       false,
			FailureClass: "F6_RESPONSE_TOO_SLOW",
			Severity:     "LOW",
			Description:  fmt.Sprintf("response took %d ms, threshold %d ms", durationMs, rule.TimeoutMs),
			Evidence:     map[string]interface{}{"duration_ms": durationMs, "timeout_ms": rule.TimeoutMs},
		}
	}

	for _, field := range rule.RequiredFields {
		if _, exists := data[field]; !exists {
			return ValidationResult{
				Passed:       false,
				FailureClass: "F3_SCHEMA_MISSING_FIELD",
				Severity:     "HIGH",
				Description:  fmt.Sprintf("required field missing: %s", field),
				Evidence:     map[string]interface{}{"field": field},
			}
		}
	}

	for field, expectedType := range rule.FieldTypes {
		val, exists := data[field]
		if !exists {
			continue
		}
		observed := jsonType(val)
		if observed != expectedType {
			return ValidationResult{
				Passed:       false,
				FailureClass: "F4_SCHEMA_TYPE_CHANGED",
				Severity:     "HIGH",
				Description:  fmt.Sprintf("field %s expected %s but observed %s", field, expectedType, observed),
				Evidence:     map[string]interface{}{"field": field, "expected": expectedType, "observed": observed},
			}
		}
	}

	if rule.FreshnessField != "" && rule.FreshnessMaxAgeS != nil {
		val, exists := data[rule.FreshnessField]
		if exists {
			t, ok := parseTimeField(val)
			if !ok {
				return ValidationResult{
					Passed:       false,
					FailureClass: "F5_DATA_STALE",
					Severity:     "MEDIUM",
					Description:  fmt.Sprintf("freshness field %s is not a parseable timestamp", rule.FreshnessField),
					Evidence:     map[string]interface{}{"field": rule.FreshnessField, "value": val},
				}
			}
			ageSec := int(time.Since(t).Seconds())
			if ageSec > *rule.FreshnessMaxAgeS {
				return ValidationResult{
					Passed:       false,
					FailureClass: "F5_DATA_STALE",
					Severity:     "MEDIUM",
					Description:  fmt.Sprintf("data is %d s old, max %d s", ageSec, *rule.FreshnessMaxAgeS),
					Evidence:     map[string]interface{}{"field": rule.FreshnessField, "age_s": ageSec, "max_age_s": *rule.FreshnessMaxAgeS, "value": val},
				}
			}
		}
	}

	return ValidationResult{Passed: true}
}

// --- Background Logic ---

func saveCheckResult(sourceID int, statusCode int, responseTime time.Duration, passed bool, failureClass string, evidence map[string]interface{}) {
	ctx := context.Background()
	timeMs := int(responseTime.Milliseconds())
	var evJSON []byte
	if evidence != nil {
		evJSON, _ = json.Marshal(evidence)
	}
	var fc *string
	if failureClass != "" {
		fc = &failureClass
	}
	var ev any
	if evJSON != nil {
		ev = string(evJSON)
	}
	db.Exec(ctx,
		`INSERT INTO monitoring_history (source_id, status_code, response_time_ms, passed, failure_class, evidence)
		 VALUES ($1, $2, $3, $4, $5, $6::jsonb)`,
		sourceID, statusCode, timeMs, passed, fc, ev)
}

func createIncidentWithClass(sourceID int, failureClass string, severity string, description string, evidence map[string]interface{}) {
	ctx := context.Background()
	var existingID int
	err := db.QueryRow(ctx,
		`SELECT id FROM incidents WHERE source_id = $1 AND failure_class = $2 AND status = 'open' LIMIT 1`,
		sourceID, failureClass).Scan(&existingID)
	if err == nil {
		_, _ = db.Exec(ctx,
			`UPDATE incidents SET occurrences = occurrences + 1, last_seen_at = NOW() WHERE id = $1`,
			existingID)
		return
	}
	var evJSON []byte
	if evidence != nil {
		evJSON, _ = json.Marshal(evidence)
	}
	_, err = db.Exec(ctx,
		`INSERT INTO incidents (source_id, description, status, failure_class, severity, first_evidence)
		 VALUES ($1, $2, 'open', $3, $4, $5::jsonb)`,
		sourceID, description, failureClass, severity, string(evJSON))
	if err == nil {
		fmt.Printf("🚨 INCIDENT CREATED [%s]: %s\n", failureClass, description)
	}
}

func resolveIncidents(sourceID int) {
	ctx := context.Background()
	_, err := db.Exec(ctx,
		`UPDATE incidents SET status = 'resolved', resolved_at = CURRENT_TIMESTAMP
		 WHERE source_id = $1 AND status = 'open'`, sourceID)
	if err == nil {
		fmt.Printf("✅ INCIDENT RESOLVED for source ID %d\n", sourceID)
	}
}

func getPreviousKeys(sourceID int) []string {
	ctx := context.Background()
	var keysJson []byte
	err := db.QueryRow(ctx, "SELECT keys_json FROM schema_snapshots WHERE source_id = $1 ORDER BY created_at DESC LIMIT 1", sourceID).Scan(&keysJson)
	if err != nil {
		return nil
	}
	var keys []string
	json.Unmarshal(keysJson, &keys)
	return keys
}

func saveCurrentKeys(sourceID int, keys []string) {
	ctx := context.Background()
	keysJson, _ := json.Marshal(keys)
	db.Exec(ctx, "INSERT INTO schema_snapshots (source_id, keys_json) VALUES ($1, $2)", sourceID, keysJson)
}

func loadRule(sourceID int) (SourceRule, error) {
	ctx := context.Background()
	var rule SourceRule
	var requiredRaw, fieldTypesRaw []byte
	err := db.QueryRow(ctx,
		`SELECT id, url, method, timeout_ms, required_fields, field_types,
		        COALESCE(freshness_field,''), freshness_max_age_s
		 FROM monitored_sources WHERE id = $1`, sourceID).Scan(
		&rule.ID, &rule.URL, &rule.Method, &rule.TimeoutMs,
		&requiredRaw, &fieldTypesRaw, &rule.FreshnessField, &rule.FreshnessMaxAgeS)
	if err != nil {
		return rule, err
	}
	if len(requiredRaw) > 0 {
		json.Unmarshal(requiredRaw, &rule.RequiredFields)
	}
	if len(fieldTypesRaw) > 0 {
		json.Unmarshal(fieldTypesRaw, &rule.FieldTypes)
	}
	return rule, nil
}

func checkAPI(sourceID int) {
	rule, err := loadRule(sourceID)
	if err != nil {
		fmt.Printf("❌ Could not load source rule for id %d: %v\n", sourceID, err)
		return
	}

	client := &http.Client{Timeout: time.Duration(rule.TimeoutMs+2000) * time.Millisecond}
	start := time.Now()
	resp, err := client.Get(rule.URL)
	if err != nil {
		duration := time.Since(start)
		fmt.Printf("❌ Failed to reach %s: %v\n", rule.URL, err)
		saveCheckResult(sourceID, 0, duration, false, "F1_API_UNAVAILABLE",
			map[string]interface{}{"error": err.Error()})
		createIncidentWithClass(sourceID, "F1_API_UNAVAILABLE", "HIGH",
			fmt.Sprintf("API unreachable: %v", err),
			map[string]interface{}{"url": rule.URL})
		return
	}
	defer resp.Body.Close()
	duration := time.Since(start)
	durationMs := duration.Milliseconds()

	if resp.StatusCode >= 400 {
		fmt.Printf("❌ %s returned HTTP %d\n", rule.URL, resp.StatusCode)
		saveCheckResult(sourceID, resp.StatusCode, duration, false, "F2_HTTP_ERROR",
			map[string]interface{}{"status_code": resp.StatusCode})
		sev := "MEDIUM"
		if resp.StatusCode >= 500 {
			sev = "HIGH"
		}
		createIncidentWithClass(sourceID, "F2_HTTP_ERROR", sev,
			fmt.Sprintf("API returned HTTP %d", resp.StatusCode),
			map[string]interface{}{"status_code": resp.StatusCode})
		return
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}
	var jsonData map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &jsonData); err != nil {
		fmt.Printf("⚠️ %s returned non-JSON body\n", rule.URL)
		saveCheckResult(sourceID, resp.StatusCode, duration, false, "F2_HTTP_ERROR",
			map[string]interface{}{"error": "non-JSON body"})
		return
	}

	result := validateResponse(rule, jsonData, durationMs)
	saveCheckResult(sourceID, resp.StatusCode, duration, result.Passed, result.FailureClass, result.Evidence)

	if !result.Passed {
		fmt.Printf("🚨 %s failed: %s — %s\n", rule.URL, result.FailureClass, result.Description)
		createIncidentWithClass(sourceID, result.FailureClass, result.Severity,
			result.Description, result.Evidence)
		return
	}

	resolveIncidents(sourceID)

	var currentKeys []string
	for key := range jsonData {
		currentKeys = append(currentKeys, key)
	}
	previousKeys := getPreviousKeys(sourceID)
	if previousKeys != nil {
		for _, oldKey := range previousKeys {
			found := false
			for _, newKey := range currentKeys {
				if oldKey == newKey {
					found = true
					break
				}
			}
			if !found {
				createIncidentWithClass(sourceID, "F3_SCHEMA_MISSING_FIELD", "HIGH",
					fmt.Sprintf("Missing schema field: %s", oldKey),
					map[string]interface{}{"field": oldKey})
			}
		}
	}
	saveCurrentKeys(sourceID, currentKeys)
	fmt.Printf("✅ Checked %s | Status: %d | Time: %v\n", rule.URL, resp.StatusCode, duration)
}

func startMonitoring() {
	ticker := time.NewTicker(10 * time.Second)
	for range ticker.C {
		ctx := context.Background()
		rows, err := db.Query(ctx, "SELECT id FROM monitored_sources WHERE status = 'active'")
		if err != nil {
			continue
		}
		ids := []int{}
		for rows.Next() {
			var id int
			rows.Scan(&id)
			ids = append(ids, id)
		}
		rows.Close()
		for _, id := range ids {
			checkAPI(id)
		}
	}
}

// --- Step 4: replay a recorded incident ---

type ReplayResponse struct {
	IncidentID           int                    `json:"incident_id"`
	SourceID             int                    `json:"source_id"`
	URL                  string                 `json:"url"`
	OriginalFailureClass string                 `json:"original_failure_class"`
	Replayed             bool                   `json:"replayed"`
	StillFailing         bool                   `json:"still_failing"`
	CurrentFailureClass  string                 `json:"current_failure_class,omitempty"`
	CurrentDescription   string                 `json:"current_description,omitempty"`
	Evidence             map[string]interface{} `json:"evidence,omitempty"`
	Timestamp            time.Time              `json:"timestamp"`
}

func replayIncidentHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := strings.Trim(r.URL.Path, "/")
	parts := strings.Split(path, "/")
	if len(parts) != 4 || parts[0] != "api" || parts[1] != "incidents" || parts[3] != "replay" {
		http.Error(w, "Bad path. Use POST /api/incidents/<id>/replay", http.StatusBadRequest)
		return
	}
	incidentIDStr := parts[2]

	ctx := context.Background()

	var sourceID int
	var originalFailureClass *string
	err := db.QueryRow(ctx,
		`SELECT source_id, failure_class FROM incidents WHERE id = $1`, incidentIDStr).
		Scan(&sourceID, &originalFailureClass)
	if err != nil {
		http.Error(w, "Incident not found", http.StatusNotFound)
		return
	}

	rule, err := loadRule(sourceID)
	if err != nil {
		http.Error(w, "Source rule not found", http.StatusNotFound)
		return
	}

	client := &http.Client{Timeout: time.Duration(rule.TimeoutMs+2000) * time.Millisecond}
	start := time.Now()
	resp, err := client.Get(rule.URL)
	duration := time.Since(start)
	durationMs := duration.Milliseconds()

	result := ReplayResponse{
		IncidentID: atoiSafe(incidentIDStr),
		SourceID:   sourceID,
		URL:        rule.URL,
		Replayed:   true,
		Timestamp:  time.Now(),
	}
	if originalFailureClass != nil {
		result.OriginalFailureClass = *originalFailureClass
	}

	if err != nil {
		result.StillFailing = true
		result.CurrentFailureClass = "F1_API_UNAVAILABLE"
		result.CurrentDescription = fmt.Sprintf("API unreachable: %v", err)
		result.Evidence = map[string]interface{}{"error": err.Error()}
		saveCheckResult(sourceID, 0, duration, false, "F1_API_UNAVAILABLE", result.Evidence)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		result.StillFailing = true
		result.CurrentFailureClass = "F2_HTTP_ERROR"
		result.CurrentDescription = fmt.Sprintf("API returned HTTP %d", resp.StatusCode)
		result.Evidence = map[string]interface{}{"status_code": resp.StatusCode}
		saveCheckResult(sourceID, resp.StatusCode, duration, false, "F2_HTTP_ERROR", result.Evidence)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
		return
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, "Failed to read response", http.StatusInternalServerError)
		return
	}
	var jsonData map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &jsonData); err != nil {
		result.StillFailing = true
		result.CurrentFailureClass = "F2_HTTP_ERROR"
		result.CurrentDescription = "non-JSON body"
		result.Evidence = map[string]interface{}{"error": "non-JSON body"}
		saveCheckResult(sourceID, resp.StatusCode, duration, false, "F2_HTTP_ERROR", result.Evidence)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
		return
	}

	validation := validateResponse(rule, jsonData, durationMs)
	saveCheckResult(sourceID, resp.StatusCode, duration, validation.Passed, validation.FailureClass, validation.Evidence)

	if validation.Passed {
		result.StillFailing = false
	} else {
		result.StillFailing = true
		result.CurrentFailureClass = validation.FailureClass
		result.CurrentDescription = validation.Description
		result.Evidence = validation.Evidence
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func atoiSafe(s string) int {
	var n int
	fmt.Sscanf(s, "%d", &n)
	return n
}

func main() {
	godotenv.Load()
	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		log.Fatal("❌ DATABASE_URL is not set!")
	}

	ctx := context.Background()
	var dbErr error
	db, dbErr = pgxpool.New(ctx, dbUrl)
	if dbErr != nil {
		log.Fatalf("Unable to connect to database: %v\n", dbErr)
	}
	defer db.Close()

	go startMonitoring()
	fmt.Println("✅ Connected to PostgreSQL!")

	http.HandleFunc("/api/sources", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			addSourceHandler(w, r)
		} else if r.Method == http.MethodGet {
			getSourcesHandler(w, r)
		} else if r.Method == http.MethodOptions {
			enableCORS(w)
			return
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/api/incidents/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/replay") && r.Method == http.MethodPost {
			replayIncidentHandler(w, r)
		} else {
			getIncidentsHandler(w, r)
		}
	})
	http.HandleFunc("/api/ai-systems", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			createAISystemHandler(w, r)
		} else if r.Method == http.MethodGet {
			listAISystemsHandler(w, r)
		} else if r.Method == http.MethodOptions {
			enableCORS(w)
			return
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/api/ai-systems/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			getAISystemHandler(w, r)
		} else if r.Method == http.MethodPut {
			updateAISystemHandler(w, r)
		} else if r.Method == http.MethodOptions {
			enableCORS(w)
			return
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/api/security-incidents", listSecurityIncidentsHandler)
	http.HandleFunc("/api/security-incidents/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/resolve") && r.Method == http.MethodPost {
			resolveSecurityIncidentHandler(w, r)
		} else if r.Method == http.MethodGet {
			getSecurityIncidentHandler(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		enableCORS(w)
		status := "ok"
		if err := db.Ping(r.Context()); err != nil {
			status = "db_error"
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"%s","service":"norguard-api","version":"0.1.0-mvp"}`, status)
	})
	http.HandleFunc("/api/policies", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			createPolicyHandler(w, r)
		} else if r.Method == http.MethodGet {
			listPoliciesHandler(w, r)
		} else if r.Method == http.MethodOptions {
			enableCORS(w)
			return
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/api/agents", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			createAgentHandler(w, r)
		} else if r.Method == http.MethodGet {
			listAgentsHandler(w, r)
		} else if r.Method == http.MethodOptions {
			enableCORS(w)
			return
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/api/external-apis", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			listExternalAPIsHandler(w, r)
			return
		}
		if r.Method == http.MethodPost {
			createExternalAPIHandler(w, r)
			return
		}
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})
	http.HandleFunc("/api/external-apis/", checkExternalAPIHandler)

	http.HandleFunc("/api/agents-list", listAgentsHandler) // ← separate path — not to clash with POST /api/agents
	http.HandleFunc("/api/evaluations", getEvaluationsHandler)

	http.HandleFunc("/api/incidents", getIncidentsHandler)
	http.HandleFunc("/api/agent-actions", listAgentActionsHandler)
	http.HandleFunc("/api/incidents-all", listIncidentsAllHandler)
	http.HandleFunc("/v1/chat/completions", chatCompletionsHandler)

	http.HandleFunc("/api/agents/", addAgentToolHandler)
	http.HandleFunc("/api/agent-call", agentCallHandler)
	http.HandleFunc("/api/history", getHistoryHandler)
	http.HandleFunc("/api/investigate", investigateHandler)
	http.HandleFunc("/api/testcases", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			addTestCaseHandler(w, r)
		} else if r.Method == http.MethodGet {
			listTestCasesHandler(w, r)
		} else if r.Method == http.MethodOptions {
			enableCORS(w)
			return
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if handleCORS(w, r) {
			return
		}
		http.DefaultServeMux.ServeHTTP(w, r)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Printf("🚀 Server starting on port %s\n", port)
	http.ListenAndServe("0.0.0.0:"+port, handler)
}
