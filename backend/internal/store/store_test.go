package store

import (
    "database/sql"
    "fmt"
    "net/url"
    "os"
    "testing"
    "time"

    "norguard/internal/detect"
    "norguard/internal/policy"
)

// testStore opens a store in its own temporary schema, so the tests never touch your real data.
// It is skipped when DATABASE_URL is not set.
func testStore(t *testing.T) *Store {
    t.Helper()
    base := os.Getenv("DATABASE_URL")
    if base == "" {
        t.Skip("set DATABASE_URL to run the database tests")
    }
    schemaName := fmt.Sprintf("test_%d", time.Now().UnixNano())

    admin, err := sql.Open("postgres", base)
    if err != nil {
        t.Fatal(err)
    }
    if _, err := admin.Exec("CREATE SCHEMA " + schemaName); err != nil {
        t.Fatal(err)
    }
    t.Cleanup(func() {
        admin.Exec("DROP SCHEMA " + schemaName + " CASCADE")
        admin.Close()
    })

    u, err := url.Parse(base)
    if err != nil {
        t.Fatal(err)
    }
    q := u.Query()
    q.Set("search_path", schemaName)
    u.RawQuery = q.Encode()

    s, err := Open(u.String())
    if err != nil {
        t.Fatal(err)
    }
    t.Cleanup(s.Close)
    return s
}

func TestOpenSeedsDefaultRules(t *testing.T) {
    s := testStore(t)
    rules, err := s.LoadRules()
    if err != nil {
        t.Fatal(err)
    }
    for k, want := range policy.Default() {
        if rules[k] != want {
            t.Errorf("rule %s: got %q, want %q", k, rules[k], want)
        }
    }
}

func TestSetRuleChangesTheRule(t *testing.T) {
    s := testStore(t)
    if err := s.SetRule(detect.Email, policy.Block); err != nil {
        t.Fatal(err)
    }
    rules, _ := s.LoadRules()
    if rules[detect.Email] != policy.Block {
        t.Errorf("got %q", rules[detect.Email])
    }
}

func TestSetRuleRejectsBadInput(t *testing.T) {
    s := testStore(t)
    if err := s.SetRule(detect.Email, "explode"); err != ErrBadAction {
        t.Errorf("bad action: got %v", err)
    }
    if err := s.SetRule("made_up_type", policy.Block); err != ErrUnknownType {
        t.Errorf("unknown type: got %v", err)
    }
}

func save(t *testing.T, s *Store, prompt string) int {
    t.Helper()
    findings := detect.Scan(prompt)
    d := policy.Evaluate(prompt, findings, policy.Default())
    id, err := s.SaveEvent(d, findings, detect.Redact(prompt, findings))
    if err != nil {
        t.Fatal(err)
    }
    return id
}

func TestSaveAndListEvents(t *testing.T) {
    s := testStore(t)
    save(t, s, "Summarise this meeting")
    save(t, s, "Customer 01019010046 wrote to kari@example.no")

    events, err := s.ListEvents("", 10)
    if err != nil {
        t.Fatal(err)
    }
    if len(events) != 2 {
        t.Fatalf("got %d events", len(events))
    }
    newest := events[0] // newest first
    if newest.Decision != "block" || len(newest.Findings) != 2 || len(newest.Reasons) != 2 {
        t.Errorf("unexpected newest event: %+v", newest)
    }
    if newest.RedactedPrompt != "Customer [FODSELSNUMMER] wrote to [EMAIL]" {
        t.Errorf("redacted prompt: %q", newest.RedactedPrompt)
    }
    if events[1].Decision != "allow" || len(events[1].Findings) != 0 {
        t.Errorf("unexpected oldest event: %+v", events[1])
    }
}

func TestListFilters(t *testing.T) {
    s := testStore(t)
    save(t, s, "Summarise this meeting")       // allow
    save(t, s, "Write to kari@example.no")     // warn
    save(t, s, "Analyse customer 01019010046") // block

    count := func(filter string) int {
        ev, err := s.ListEvents(filter, 10)
        if err != nil {
            t.Fatal(err)
        }
        return len(ev)
    }
    if count("") != 3 || count("allow") != 1 || count("warn") != 1 || count("block") != 1 || count("incidents") != 2 {
        t.Error("a filter returned the wrong number of events")
    }
    if _, err := s.ListEvents("nonsense", 10); err == nil {
        t.Error("an unknown filter was accepted")
    }
}

func TestStats(t *testing.T) {
    s := testStore(t)
    save(t, s, "Summarise this meeting")
    save(t, s, "Summarise this other meeting")
    save(t, s, "Write to kari@example.no")
    save(t, s, "Analyse customer 01019010046")

    st, err := s.Stats()
    if err != nil {
        t.Fatal(err)
    }
    if st != (Stats{Total: 4, Allowed: 2, Warned: 1, Blocked: 1}) {
        t.Errorf("got %+v", st)
    }
}

func TestOpenFailsWhenDatabaseIsDown(t *testing.T) {
    old := retries
    retries = 1
    defer func() { retries = old }()

    _, err := Open("postgres://nobody:nothing@localhost:1/none?sslmode=disable")
    if err == nil {
        t.Error("expected an error when the database is unreachable")
    }
}
