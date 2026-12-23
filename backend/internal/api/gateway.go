package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"norguard/internal/detect"
	"norguard/internal/policy"
)

// Ollama defaults; override with environment variables.
func ollamaURL() string {
	if v := os.Getenv("OLLAMA_URL"); v != "" {
		return strings.TrimRight(v, "/")
	}
	return "http://localhost:11434"
}

func ollamaModel() string {
	if v := os.Getenv("OLLAMA_MODEL"); v != "" {
		return v
	}
	return "qwen2.5:1.5b"
}

// upstreamURL supports both base URLs ("http://localhost:11434") and "/v1" URLs.
func upstreamURL() string {
	base := ollamaURL()
	if strings.HasSuffix(base, "/v1") {
		return base + "/chat/completions"
	}
	return base + "/v1/chat/completions"
}

// ---- OpenAI-compatible request/response shapes ---------------------------

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
	Stream   bool          `json:"stream,omitempty"`
}

type chatResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index        int         `json:"index"`
		Message      chatMessage `json:"message"`
		FinishReason string      `json:"finish_reason"`
	} `json:"choices"`
}

func (s *Server) handleChatCompletions(w http.ResponseWriter, r *http.Request) {
	var req chatRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if req.Stream {
		writeError(w, http.StatusBadRequest, "stream=true is not supported yet")
		return
	}
	if len(req.Messages) == 0 {
		writeError(w, http.StatusBadRequest, "messages is required and must contain at least one message")
		return
	}

	hasUser := false
	contents := make([]string, len(req.Messages))
	messageFindings := make([][]detect.Finding, len(req.Messages))
	redactedMessages := make([]string, len(req.Messages))
	var allFindings []detect.Finding

	for i, msg := range req.Messages {
		if msg.Role == "user" {
			hasUser = true
		}
		contents[i] = msg.Content
		findings := detect.Scan(msg.Content)
		messageFindings[i] = findings
		if len(findings) > 0 {
			allFindings = append(allFindings, findings...)
			redactedMessages[i] = detect.Redact(msg.Content, findings)
		} else {
			redactedMessages[i] = msg.Content
		}
	}
	if !hasUser {
		writeError(w, http.StatusBadRequest, "messages must contain at least one message with role \"user\"")
		return
	}

	combinedPrompt := strings.Join(contents, "\n\n")
	redactedCombined := strings.Join(redactedMessages, "\n\n")

	rules, err := s.store.LoadRules()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load rules: "+err.Error())
		return
	}

	decision := policy.Evaluate(combinedPrompt, allFindings, rules)

	// Always save the event, whatever the decision.
	if _, err := s.store.SaveEvent(decision, allFindings, redactedCombined); err != nil {
		writeError(w, http.StatusInternalServerError, "could not save event: "+err.Error())
		return
	}

	if decision.Action == policy.Block {
		// Never forward. Return 403 with the reasons so the caller can show why.
		writeJSON(w, http.StatusForbidden, map[string]any{
			"error": map[string]any{
				"message": "prompt blocked by NORGUARD policy",
				"type":    "norguard_blocked",
				"reasons": decision.Reasons,
			},
		})
		return
	}

	// Replace every message with its REDACTED version before forwarding.
	for i := range req.Messages {
		if len(messageFindings[i]) > 0 {
			req.Messages[i].Content = redactedMessages[i]
		}
	}

	// Ollama's OpenAI-compatible endpoint.
	target := upstreamURL()
	if req.Model == "" {
		req.Model = ollamaModel()
	}
	bodyBytes, _ := json.Marshal(req)

	client := &http.Client{Timeout: 120 * time.Second}
	upstream, err := http.NewRequestWithContext(r.Context(), http.MethodPost, target, bytes.NewReader(bodyBytes))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not build upstream request: "+err.Error())
		return
	}
	upstream.Header.Set("Content-Type", "application/json")
	if key := os.Getenv("OLLAMA_API_KEY"); key != "" {
		upstream.Header.Set("Authorization", "Bearer "+key)
	}

	resp, err := client.Do(upstream)
	if err != nil {
		writeError(w, http.StatusBadGateway, "could not reach the model at "+ollamaURL()+": "+err.Error())
		return
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		writeError(w, http.StatusBadGateway, "error reading model response: "+err.Error())
		return
	}

	if resp.StatusCode >= 400 {
		// Pass through the model's error body so the caller can see what went wrong
		// (e.g. "model not found").
		var upstreamErr map[string]any
		if json.Unmarshal(respBytes, &upstreamErr) == nil {
			writeJSON(w, resp.StatusCode, upstreamErr)
		} else {
			writeError(w, resp.StatusCode, fmt.Sprintf("model returned %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes))))
		}
		return
	}

	// Pass the model's JSON response through unchanged, so clients see the OpenAI shape.
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Norguard-Decision", string(decision.Action))
	w.WriteHeader(resp.StatusCode)
	w.Write(respBytes)
}

// Keep errors imported; it may be useful for future checks.
var _ = errors.New
