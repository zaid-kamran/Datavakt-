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
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var db *pgxpool.Pool

// --- Structs ---
type APIRequest struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	Status string `json:"status"`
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

// --- CORS Helper ---
func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

// --- Day 3 & 10: Handlers ---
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
	ctx := context.Background()
	_, err := db.Exec(ctx, "INSERT INTO monitored_sources (name, url, status) VALUES ($1, $2, $3)", req.Name, req.URL, req.Status)
	if err != nil {
		http.Error(w, "Failed to save to database", http.StatusInternalServerError)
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

// --- UPDATED: AI AGENT HANDLER WITH CONTEXT ---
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

	// 1. Fetch the incident AND the API URL associated with it
	var desc string
	var url string
	query := `
		SELECT i.description, s.url 
		FROM incidents i 
		JOIN monitored_sources s ON i.source_id = s.id 
		WHERE i.id = $1`
	err := db.QueryRow(ctx, query, incidentID).Scan(&desc, &url)
	if err != nil {
		http.Error(w, "Incident not found", http.StatusNotFound)
		return
	}

	// 2. Create a much smarter prompt with context
	prompt := fmt.Sprintf(`You are DataVakt, an expert AI Site Reliability Engineer (SRE). 
A monitoring incident has occurred. 
Target URL: %s
Incident Details: "%s"

Provide a professional, short investigation report. Use exactly this format:
**Possible Cause:** (1 sentence)
**Recommended Action:** (1 sentence)
Keep your answer under 3 sentences total.`, url, desc)

	// 3. Send the request to Ollama (Local AI)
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

	// 4. Read the AI's response
	bodyBytes, _ := io.ReadAll(resp.Body)
	var ollamaResp struct {
		Response string `json:"response"`
	}
	json.Unmarshal(bodyBytes, &ollamaResp)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"report": ollamaResp.Response})
}

// --- Background Logic ---
func saveCheckResult(sourceID int, statusCode int, responseTime time.Duration) {
	ctx := context.Background()
	timeMs := int(responseTime.Milliseconds())
	db.Exec(ctx, "INSERT INTO monitoring_history (source_id, status_code, response_time_ms) VALUES ($1, $2, $3)", sourceID, statusCode, timeMs)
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

func createIncident(sourceID int, description string) {
	ctx := context.Background()
	var existingID int
	err := db.QueryRow(ctx, "SELECT id FROM incidents WHERE source_id = $1 AND status = 'open' LIMIT 1", sourceID).Scan(&existingID)
	if err == nil {
		return
	}
	_, err = db.Exec(ctx, "INSERT INTO incidents (source_id, description) VALUES ($1, $2)", sourceID, description)
	if err == nil {
		fmt.Printf("🚨 INCIDENT CREATED: %s\n", description)
	}
}

func resolveIncidents(sourceID int) {
	ctx := context.Background()
	_, err := db.Exec(ctx, "UPDATE incidents SET status = 'resolved', resolved_at = CURRENT_TIMESTAMP WHERE source_id = $1 AND status = 'open'", sourceID)
	if err == nil {
		fmt.Printf("✅ INCIDENT RESOLVED for source ID %d\n", sourceID)
	}
}

func checkAPI(sourceID int, url string) {
	client := &http.Client{Timeout: 5 * time.Second}
	start := time.Now()
	resp, err := client.Get(url)
	if err != nil {
		duration := time.Since(start)
		fmt.Printf("❌ Failed to reach %s: %v\n", url, err)
		saveCheckResult(sourceID, 0, duration)
		createIncident(sourceID, fmt.Sprintf("API unreachable: %v", err))
		return
	}
	defer resp.Body.Close()
	duration := time.Since(start)
	saveCheckResult(sourceID, resp.StatusCode, duration)
	if resp.StatusCode >= 400 {
		createIncident(sourceID, fmt.Sprintf("API returned HTTP %d", resp.StatusCode))
		return
	}
	resolveIncidents(sourceID)
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}
	var jsonData map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &jsonData); err != nil {
		return
	}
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
				createIncident(sourceID, fmt.Sprintf("Missing schema field: %s", oldKey))
			}
		}
	}
	saveCurrentKeys(sourceID, currentKeys)
	fmt.Printf("✅ Checked %s | Status: %d | Time: %v\n", url, resp.StatusCode, duration)
}

func startMonitoring() {
	ticker := time.NewTicker(10 * time.Second)
	for range ticker.C {
		ctx := context.Background()
		rows, err := db.Query(ctx, "SELECT id, url FROM monitored_sources WHERE status = 'active'")
		if err != nil {
			continue
		}
		for rows.Next() {
			var id int
			var url string
			rows.Scan(&id, &url)
			checkAPI(id, url)
		}
		rows.Close()
	}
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
	http.HandleFunc("/api/incidents", getIncidentsHandler)
	http.HandleFunc("/api/history", getHistoryHandler)

	// AI ROUTE
	http.HandleFunc("/api/investigate", investigateHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Printf("🚀 Server starting on port %s\n", port)
	http.ListenAndServe("0.0.0.0:"+port, nil)
}
