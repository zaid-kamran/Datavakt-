package policy

import (
    "testing"

    "norguard/internal/detect"
)

func run(prompt string, rules Rules) Decision {
    return Evaluate(prompt, detect.Scan(prompt), rules)
}

func TestBlocksFodselsnummer(t *testing.T) {
    if d := run("Analyse customer 01019010046", Default()); d.Action != Block {
        t.Errorf("got %s", d.Action)
    }
}

func TestWarnsOnEmail(t *testing.T) {
    if d := run("Write to kari@example.no", Default()); d.Action != Warn {
        t.Errorf("got %s", d.Action)
    }
}

func TestWarnsOnPossibleFodselsnummer(t *testing.T) {
    if d := run("number 01019012345", Default()); d.Action != Warn {
        t.Errorf("got %s", d.Action)
    }
}

func TestAllowsNormalText(t *testing.T) {
    d := run("Summarise this meeting", Default())
    if d.Action != Allow || len(d.Reasons) != 0 {
        t.Errorf("got %s %v", d.Action, d.Reasons)
    }
}

func TestBlocksEmptyRequest(t *testing.T) {
    for _, p := range []string{"", "   ", "\n\t"} {
        if d := run(p, Default()); d.Action != Block {
            t.Errorf("%q: got %s", p, d.Action)
        }
    }
}

func TestWorstActionWins(t *testing.T) {
    if d := run("kari@example.no has 01019010046", Default()); d.Action != Block {
        t.Errorf("got %s", d.Action)
    }
}

func TestChangingARuleChangesTheDecision(t *testing.T) {
    rules := Default()
    rules[detect.Email] = Block
    if d := run("Write to kari@example.no", rules); d.Action != Block {
        t.Errorf("got %s", d.Action)
    }
    rules[detect.Email] = Allow
    if d := run("Write to kari@example.no", rules); d.Action != Allow {
        t.Errorf("got %s", d.Action)
    }
}

func TestUnknownTypeIsBlocked(t *testing.T) {
    findings := []detect.Finding{{Type: "something_new", Start: 0, End: 3}}
    if d := Evaluate("abc", findings, Default()); d.Action != Block {
        t.Errorf("got %s", d.Action)
    }
}
