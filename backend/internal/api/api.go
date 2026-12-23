// Package api is the HTTP layer. It parses requests, asks the engine and the
// store for answers, and writes JSON. It contains no SQL and no detection logic.
package api

import (
    "bytes"
    "encoding/json"
    "errors"
    "fmt"
    "io"
    "net/http"
    "strconv"
    "strings"
    "unicode/utf8"

    "norguard/internal/detect"
    "norguard/internal/policy"
    "norguard/internal/store"
)

// maxPromptBytes keeps a single request from eating all memory.
const maxPromptBytes = 100 * 1024 // 100 KB

type Server struct {
    store *store.Store
}

func New(s *store.Store) *Server { return &Server{store: s} }

// Routes wires the endpoints to the handlers. Go 1.22+ understands "METHOD /path".
func (s *Server) Routes() http.Handler {
    mux := http.NewServeMux()
    mux.HandleFunc("GET /health", s.handleHealth)
    mux.HandleFunc("POST /api/check", s.handleCheck)
    mux.HandleFunc("GET /api/events", s.handleEvents)
    mux.HandleFunc("GET /api/stats", s.handleStats)
    mux.HandleFunc("GET /api/policies", s.handleGetPolicies)
    mux.HandleFunc("PUT /api/policies", s.handlePutPolicy)
    return withCORS(mux)
}

// withCORS lets the Next.js dashboard on another port call this server from the browser.
func withCORS(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
        if r.Method == http.MethodOptions {
            w.WriteHeader(http.StatusNoContent)
            return
        }
        next.ServeHTTP(w, r)
    })
}

// ---- helpers -------------------------------------------------------------

func writeJSON(w http.ResponseWriter, status int, v any) {
    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
    writeJSON(w, status, map[string]string{"error": msg})
}

// decodeJSON reads the request body with a size limit and rejects unknown fields,
// trailing garbage and invalid UTF-8. A bad body always produces a clear 400, never a crash.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
    // Read the body with a size limit first, so we can validate UTF-8 and
    // still let the JSON decoder see the whole thing.
    body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxPromptBytes))
    if err != nil {
        return err
    }
    if !utf8.Valid(body) {
        return errors.New("request body is not valid UTF-8")
    }

    dec := json.NewDecoder(bytes.NewReader(body))
    dec.DisallowUnknownFields()
    if err := dec.Decode(dst); err != nil {
        return err
    }
    if err := dec.Decode(&struct{}{}); err != io.EOF {
        return errors.New("request body must contain exactly one JSON object")
    }
    return nil
}

// ---- handlers ------------------------------------------------------------

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
    if err := s.store.Ping(); err != nil {
        writeJSON(w, http.StatusServiceUnavailable, map[string]any{
            "status":   "down",
            "database": err.Error(),
        })
        return
    }
    writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "database": "ok"})
}

type checkRequest struct {
    Prompt string `json:"prompt"`
}

type checkResponse struct {
    ID             int              `json:"id"`
    Decision       string           `json:"decision"`
    Reasons        []string         `json:"reasons"`
    Findings       []detect.Finding `json:"findings"`
    RedactedPrompt string           `json:"redacted_prompt"`
}

func (s *Server) handleCheck(w http.ResponseWriter, r *http.Request) {
    var req checkRequest
    if err := decodeJSON(w, r, &req); err != nil {
        writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
        return
    }

    rules, err := s.store.LoadRules()
    if err != nil {
        writeError(w, http.StatusInternalServerError, "could not load rules: "+err.Error())
        return
    }

    findings := detect.Scan(req.Prompt)
    decision := policy.Evaluate(req.Prompt, findings, rules)
    redacted := detect.Redact(req.Prompt, findings)

    id, err := s.store.SaveEvent(decision, findings, redacted)
    if err != nil {
        writeError(w, http.StatusInternalServerError, "could not save event: "+err.Error())
        return
    }

    reasons := decision.Reasons
    if reasons == nil {
        reasons = []string{}
    }
    if findings == nil {
        findings = []detect.Finding{}
    }

    writeJSON(w, http.StatusOK, checkResponse{
        ID:             id,
        Decision:       string(decision.Action),
        Reasons:        reasons,
        Findings:       findings,
        RedactedPrompt: redacted,
    })
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
    filter := r.URL.Query().Get("filter")
    limit := 50
    if v := r.URL.Query().Get("limit"); v != "" {
        n, err := strconv.Atoi(v)
        if err != nil || n < 1 {
            writeError(w, http.StatusBadRequest, "limit must be a positive number")
            return
        }
        limit = n
    }

    events, err := s.store.ListEvents(filter, limit)
    if err != nil {
        if strings.Contains(err.Error(), "unknown filter") {
            writeError(w, http.StatusBadRequest, err.Error())
            return
        }
        writeError(w, http.StatusInternalServerError, "could not list events: "+err.Error())
        return
    }
    writeJSON(w, http.StatusOK, events)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
    st, err := s.store.Stats()
    if err != nil {
        writeError(w, http.StatusInternalServerError, "could not compute stats: "+err.Error())
        return
    }
    writeJSON(w, http.StatusOK, st)
}

func (s *Server) handleGetPolicies(w http.ResponseWriter, r *http.Request) {
    rules, err := s.store.LoadRules()
    if err != nil {
        writeError(w, http.StatusInternalServerError, "could not load rules: "+err.Error())
        return
    }
    writeJSON(w, http.StatusOK, rules)
}

type policyRequest struct {
    FindingType string `json:"finding_type"`
    Action      string `json:"action"`
}

func (s *Server) handlePutPolicy(w http.ResponseWriter, r *http.Request) {
    var req policyRequest
    if err := decodeJSON(w, r, &req); err != nil {
        writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
        return
    }
    if req.FindingType == "" || req.Action == "" {
        writeError(w, http.StatusBadRequest, "finding_type and action are required")
        return
    }

    err := s.store.SetRule(req.FindingType, policy.Action(req.Action))
    switch {
    case errors.Is(err, store.ErrBadAction), errors.Is(err, store.ErrUnknownType):
        writeError(w, http.StatusBadRequest, err.Error())
        return
    case err != nil:
        writeError(w, http.StatusInternalServerError, "could not save rule: "+err.Error())
        return
    }

    rules, err := s.store.LoadRules()
    if err != nil {
        writeError(w, http.StatusInternalServerError, "could not reload rules: "+err.Error())
        return
    }
    writeJSON(w, http.StatusOK, rules)
}

// Keep fmt imported for future error formatting; remove if it ever bothers the linter.
var _ = fmt.Sprintf
