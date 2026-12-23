package main

import (
	"context"
	"encoding/json"
	"testing"
)

func TestMissingAuthIsBlocked(t *testing.T) {
	e := &DefaultPolicyEngine{}
	d := e.Evaluate(context.Background(), PolicyRequest{
		OrganisationID: 1,
		AISystemID:     1,
		Prompt:         "hello",
		HasAuthHeader:  false,
	})
	if d.Action != ActionBlock || d.Rule != "missing_auth" {
		t.Fatalf("expected block/missing_auth, got %+v", d)
	}
}

func TestMissingAuthBlockedEvenWithSensitiveData(t *testing.T) {
	e := &DefaultPolicyEngine{}
	d := e.Evaluate(context.Background(), PolicyRequest{
		OrganisationID: 1,
		AISystemID:     1,
		Prompt:         "my email is test@example.no",
		HasAuthHeader:  false,
	})
	if d.Action != ActionBlock || d.Rule != "missing_auth" {
		t.Fatalf("auth must be checked first, got %+v", d)
	}
}

func TestEmptyPromptIsBlocked(t *testing.T) {
	e := &DefaultPolicyEngine{}
	d := e.Evaluate(context.Background(), PolicyRequest{
		OrganisationID: 1,
		AISystemID:     1,
		Prompt:         "   ",
		HasAuthHeader:  true,
	})
	if d.Action != ActionBlock || d.Rule != "empty_prompt" {
		t.Fatalf("expected block/empty_prompt, got %+v", d)
	}
}

func TestSensitiveDataConfig_ActionAndPerKindOverride(t *testing.T) {
	tests := []struct {
		name    string
		rawCFG  string
		prompt  string
		wantAct PolicyAction
	}{
		{
			name:    "default redact when no per-kind block",
			rawCFG:  `{"action":"redact"}`,
			prompt:  "email me at test@example.no",
			wantAct: ActionRedact,
		},
		{
			name:    "org-level block action",
			rawCFG:  `{"action":"block"}`,
			prompt:  "email me at test@example.no",
			wantAct: ActionBlock,
		},
		{
			name:    "per-kind block overrides redact",
			rawCFG:  `{"action":"redact","kinds":{"fodselsnummer":"block"}}`,
			prompt:  "Customer fodselsnummer is 01019012345",
			wantAct: ActionBlock,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var cfg sensitiveDataConfig
			if err := json.Unmarshal([]byte(tc.rawCFG), &cfg); err != nil {
				t.Fatalf("unmarshal failed: %v", err)
			}

			action := ActionRedact
			if cfg.Action == "block" {
				action = ActionBlock
			}
			for _, m := range DetectSensitive(tc.prompt) {
				if cfg.Kinds[m.Kind] == "block" {
					action = ActionBlock
					break
				}
			}

			if action != tc.wantAct {
				t.Fatalf("expected %s, got %s", tc.wantAct, action)
			}
		})
	}
}
func TestDecideSensitive(t *testing.T) {
	email := []SensitiveMatch{{Kind: "email"}}
	fnr := []SensitiveMatch{{Kind: "fodselsnummer"}}

	tests := []struct {
		name    string
		cfg     sensitiveDataConfig
		matches []SensitiveMatch
		want    PolicyAction
	}{
		{"default is redact", sensitiveDataConfig{}, email, ActionRedact},
		{"org-level block", sensitiveDataConfig{Action: "block"}, email, ActionBlock},
		{"per-kind block", sensitiveDataConfig{Kinds: map[string]string{"fodselsnummer": "block"}}, fnr, ActionBlock},
		{"per-kind block ignores other kinds", sensitiveDataConfig{Kinds: map[string]string{"fodselsnummer": "block"}}, email, ActionRedact},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := decideSensitive(tc.cfg, tc.matches); got != tc.want {
				t.Fatalf("expected %s, got %s", tc.want, got)
			}
		})
	}
}
