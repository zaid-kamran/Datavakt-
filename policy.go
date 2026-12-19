package main

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type PolicyAction string

const (
	ActionAllow  PolicyAction = "allow"
	ActionBlock  PolicyAction = "block"
	ActionRedact PolicyAction = "redact"
)

type PolicyRequest struct {
	OrganisationID int
	AISystemID     int
	Model          string
	Prompt         string
	HasAuthHeader  bool
	CallerIP       string
}

type PolicyDecision struct {
	Action   PolicyAction `json:"action"`
	Reason   string       `json:"reason"`
	Rule     string       `json:"rule"`
	PolicyID *int64       `json:"policy_id,omitempty"`
}

// PolicyEngine is the interface the gateway calls. Two implementations can
// exist: DefaultPolicyEngine (below) and — later — an OPA/Rego engine.
// The gateway doesn't care which one is plugged in.
type PolicyEngine interface {
	Evaluate(ctx context.Context, req PolicyRequest) PolicyDecision
}

type DefaultPolicyEngine struct{}

// Evaluate runs the deterministic policy rules in order of severity.
// The order matters — first match wins.
//
//  1. Missing auth header      -> block
//  2. Unknown AI system        -> block
//  3. System disabled by policy -> block
//  4. Rate limit exceeded       -> block
//  5. Sensitive data detected   -> redact or block
//  6. Otherwise                 -> allow
func (e *DefaultPolicyEngine) Evaluate(ctx context.Context, req PolicyRequest) PolicyDecision {
	// Rule 1 — the caller must identify itself
	if !req.HasAuthHeader {
		return PolicyDecision{
			Action: ActionBlock,
			Rule:   "missing_auth",
			Reason: "X-AI-System-Id header is required",
		}
	}

	// Rule 2 — the AI system must be registered for this organisation
	var exists bool
	err := db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM ai_systems WHERE id = $1 AND organisation_id = $2)`,
		req.AISystemID, req.OrganisationID).Scan(&exists)
	if err != nil {
		return PolicyDecision{
			Action: ActionBlock,
			Rule:   "policy_engine_error",
			Reason: "policy evaluation failed: " + err.Error(),
		}
	}
	if !exists {
		return PolicyDecision{
			Action: ActionBlock,
			Rule:   "unknown_system",
			Reason: "AI system not registered for this organisation",
		}
	}

	// Rule 3 — an org-level policy can disable the system
	// The policies table is intentionally flexible — rule_type is a text
	// identifier and rule_config is JSONB. Here we look for a "system_disabled"
	// policy that targets this AI system.
	var disabledID int64
	err = db.QueryRow(ctx, `
		SELECT id FROM policies
		WHERE organisation_id = $1
		  AND enabled = TRUE
		  AND rule_type = 'system_disabled'
		  AND (rule_config->>'ai_system_id')::int = $2
		LIMIT 1`,
		req.OrganisationID, req.AISystemID).Scan(&disabledID)
	if err == nil {
		return PolicyDecision{
			Action:   ActionBlock,
			Rule:     "system_disabled",
			Reason:   "this AI system is disabled by organisation policy",
			PolicyID: &disabledID,
		}
	}

	// Rule 4 — rate limit: count requests in the last 60 seconds
	// Default: 60 requests per organisation per minute. An organisation
	// policy "rate_limit" may override this with rule_config->>'per_minute'.
	limitPerMin := 60
	var rlID int64
	var rlConfig []byte
	err = db.QueryRow(ctx, `
		SELECT id, rule_config
		FROM policies
		WHERE organisation_id = $1
		  AND enabled = TRUE
		  AND rule_type = 'rate_limit'
		LIMIT 1`, req.OrganisationID).Scan(&rlID, &rlConfig)
	if err == nil {
		// try to read per_minute from config JSON
		cfg := string(rlConfig)
		if idx := strings.Index(cfg, `"per_minute"`); idx >= 0 {
			rest := cfg[idx:]
			// tiny scan: find the colon then the number
			colon := strings.Index(rest, ":")
			if colon >= 0 {
				numStart := colon + 1
				for numStart < len(rest) && (rest[numStart] == ' ' || rest[numStart] == '\t') {
					numStart++
				}
				numEnd := numStart
				for numEnd < len(rest) && rest[numEnd] >= '0' && rest[numEnd] <= '9' {
					numEnd++
				}
				if numEnd > numStart {
					var n int
					fmt.Sscanf(rest[numStart:numEnd], "%d", &n)
					if n > 0 {
						limitPerMin = n
					}
				}
			}
		}
	}

	var recent int
	_ = db.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM gateway_events
		WHERE organisation_id = $1
		  AND created_at > NOW() - INTERVAL '60 seconds'
		  AND status = 'ok'`, req.OrganisationID).Scan(&recent)
	if recent >= limitPerMin {
		reason := fmt.Sprintf("rate limit exceeded: %d requests in the last minute (limit %d)", recent, limitPerMin)
		d := PolicyDecision{
			Action: ActionBlock,
			Rule:   "rate_limit",
			Reason: reason,
		}
		if rlID != 0 {
			d.PolicyID = &rlID
		}
		return d
	}

	// Rule 5 — sensitive data: email / phone / fødselsnummer in the prompt
	if matches := DetectSensitive(req.Prompt); len(matches) > 0 {
		var actionStr string
		var sensID int64
		err := db.QueryRow(ctx, `
			SELECT id, COALESCE(rule_config->>'action', 'redact')
			FROM policies
			WHERE organisation_id = $1 AND enabled = TRUE
			  AND rule_type = 'sensitive_data'
			LIMIT 1`, req.OrganisationID).Scan(&sensID, &actionStr)

		action := ActionRedact
		ruleName := "sensitive_data_default"
		var policyID *int64
		if err == nil {
			ruleName = "sensitive_data"
			policyID = &sensID
			if actionStr == "block" {
				action = ActionBlock
			}
		}
		return PolicyDecision{
			Action:   action,
			Rule:     ruleName,
			Reason:   "prompt contains sensitive data (" + SensitiveKindsSummary(matches) + ")",
			PolicyID: policyID,
		}
	}

	// No rule fired — allow
	return PolicyDecision{
		Action: ActionAllow,
		Rule:   "default_allow",
		Reason: "no policy blocked the request",
	}
}

// unused, kept for future
var _ = time.Now
