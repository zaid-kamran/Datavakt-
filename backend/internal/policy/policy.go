// Package policy turns findings into a decision: allow, warn or block.
// The rules are data (a map), so an administrator can change them without changing code.
package policy

import (
    "strings"

    "norguard/internal/detect"
)

type Action string

const (
    Allow Action = "allow"
    Warn  Action = "warn"
    Block Action = "block"
)

// Rules maps a finding type to what we do about it.
type Rules map[string]Action

// Default is what a new installation starts with.
func Default() Rules {
    return Rules{
        detect.Fodselsnummer:         Block,
        detect.PossibleFodselsnummer: Warn,
        detect.Email:                 Warn,
        detect.ConfidentialMarker:    Block,
    }
}

// Decision is the final answer for one prompt.
type Decision struct {
    Action  Action   `json:"action"`
    Reasons []string `json:"reasons"`
}

var labels = map[string]string{
    detect.Fodselsnummer:         "a Norwegian national ID number (fødselsnummer)",
    detect.PossibleFodselsnummer: "an 11-digit number that looks like a fødselsnummer",
    detect.Email:                 "an email address",
    detect.ConfidentialMarker:    "a confidentiality marker such as \"konfidensielt\"",
}

// severity lets us pick the worst action when several rules match.
var severity = map[Action]int{Allow: 0, Warn: 1, Block: 2}

// Evaluate decides what to do with a prompt. The worst matching rule wins.
func Evaluate(prompt string, findings []detect.Finding, rules Rules) Decision {
    if strings.TrimSpace(prompt) == "" {
        return Decision{Block, []string{"The request is empty."}}
    }

    result := Allow
    reasons := []string{}
    seen := map[string]bool{}
    for _, f := range findings {
        if seen[f.Type] {
            continue
        }
        seen[f.Type] = true

        action, known := rules[f.Type]
        if !known {
            action = Block // no rule for it? the safe answer is no
        }
        if action == Allow {
            continue
        }
        label := labels[f.Type]
        if label == "" {
            label = f.Type
        }
        reasons = append(reasons, "Found "+label+" (rule: "+string(action)+").")
        if severity[action] > severity[result] {
            result = action
        }
    }
    return Decision{result, reasons}
}
