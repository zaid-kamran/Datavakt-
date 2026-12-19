package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type chatCompletionsRequest struct {
	Model    string               `json:"model"`
	Messages []chatCompletionsMsg `json:"messages"`
	Stream   bool                 `json:"stream,omitempty"`
}

type chatCompletionsMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

var policyEngine PolicyEngine = &DefaultPolicyEngine{}

func chatCompletionsHandler(w http.ResponseWriter, r *http.Request) {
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

	sysHeader := strings.TrimSpace(r.Header.Get("X-AI-System-Id"))
	if sysHeader == "" {
		http.Error(w, "X-AI-System-Id header is required", http.StatusBadRequest)
		return
	}
	sysID, err := atoiSafeStrict(sysHeader)
	if err != nil || sysID <= 0 {
		http.Error(w, "X-AI-System-Id must be a positive integer", http.StatusBadRequest)
		return
	}

	ctx := context.Background()

	var req chatCompletionsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if len(req.Messages) == 0 {
		http.Error(w, "messages is required", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Model) == "" {
		http.Error(w, "model is required", http.StatusBadRequest)
		return
	}

	var b strings.Builder
	for _, m := range req.Messages {
		b.WriteString(m.Role)
		b.WriteString(": ")
		b.WriteString(m.Content)
		b.WriteString("\n")
	}
	prompt := strings.TrimSpace(b.String())

	decision := policyEngine.Evaluate(ctx, PolicyRequest{
		OrganisationID: orgID,
		AISystemID:     sysID,
		Model:          req.Model,
		Prompt:         prompt,
		HasAuthHeader:  sysHeader != "",
		CallerIP:       r.RemoteAddr,
	})

	if decision.Action == ActionBlock {
		eventID := recordGatewayEvent(ctx, orgID, sysID, req.Model, prompt, "blocked",
			http.StatusForbidden, 0, decision)
		createOrUpdateSecurityIncident(ctx, orgID, sysID, eventID, decision)
		http.Error(w, decision.Reason, http.StatusForbidden)
		return
	}

	// Day 6 — redact if the policy says so
	sendPrompt := prompt
	if decision.Action == ActionRedact {
		matches := DetectSensitive(prompt)
		sendPrompt = RedactSensitive(prompt, matches)
	}

	ollamaReq := map[string]interface{}{
		"model":  req.Model,
		"prompt": sendPrompt,
		"stream": false,
	}
	ollamaBody, _ := json.Marshal(ollamaReq)

	start := time.Now()
	resp, err := http.Post("http://localhost:11434/api/generate", "application/json", bytes.NewBuffer(ollamaBody))
	latency := time.Since(start).Milliseconds()

	status := "ok"
	httpStatus := http.StatusOK
	if err != nil {
		status = "error"
		httpStatus = http.StatusBadGateway
	}
	recordGatewayEvent(ctx, orgID, sysID, req.Model, sendPrompt, status, httpStatus, latency, decision)

	if err != nil {
		http.Error(w, "Ollama unreachable: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	var ollamaResp struct {
		Response string `json:"response"`
	}
	json.Unmarshal(bodyBytes, &ollamaResp)

	out := map[string]interface{}{
		"id":      "chatcmpl-gateway",
		"object":  "chat.completion",
		"created": time.Now().Unix(),
		"model":   req.Model,
		"choices": []map[string]interface{}{
			{
				"index": 0,
				"message": map[string]string{
					"role":    "assistant",
					"content": ollamaResp.Response,
				},
				"finish_reason": "stop",
			},
		},
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

func atoiSafeStrict(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	if err != nil {
		return 0, err
	}
	return n, nil
}

func recordGatewayEvent(ctx context.Context, orgID int, sysID int, model string, prompt string, status string, httpStatus int, latencyMs int64, decision PolicyDecision) int64 {
	preview := prompt
	if len(preview) > 200 {
		preview = preview[:200] + "..."
	}

	// Unregistered AI systems (e.g. 99999) violate the ai_systems foreign key;
	// store NULL so the audit event still commits and returns a valid ID.
	var aiSystemArg interface{}
	var exists bool
	if err := db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM ai_systems WHERE id = $1 AND organisation_id = $2)`,
		sysID, orgID).Scan(&exists); err == nil && exists {
		aiSystemArg = sysID
	}

	var id int64
	if err := db.QueryRow(ctx,
		`INSERT INTO gateway_events
		   (organisation_id, ai_system_id, model, prompt_preview, prompt_length,
		    status, http_status, latency_ms, policy_action, policy_rule, policy_reason)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		 RETURNING id`,
		orgID, aiSystemArg, model, preview, len(prompt), status, httpStatus, latencyMs,
		string(decision.Action), decision.Rule, decision.Reason).Scan(&id); err != nil {
		fmt.Printf("⚠️ GATEWAY EVENT INSERT FAILED: %v\n", err)
		return 0
	}
	return id
}
