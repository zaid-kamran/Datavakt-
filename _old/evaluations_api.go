package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
)

func getEvaluationsHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Where the report lives — relative to the binary / repo root.
	// On Render — files are in the repo root — path is ./ai-engine/eval_report.json
	// Locally — same.
	candidates := []string{
		"ai-engine/eval_report.json",
		"./ai-engine/eval_report.json",
		filepath.Join("..", "ai-engine", "eval_report.json"),
	}

	for _, c := range candidates {
		if data, err := os.ReadFile(c); err == nil {
			w.Header().Set("Content-Type", "application/json")
			w.Write(data)
			return
		}
	}

	// Fallback — if the report is not present — a small explicit response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error": "eval_report.json not found — run the evaluation lab first",
	})
}
