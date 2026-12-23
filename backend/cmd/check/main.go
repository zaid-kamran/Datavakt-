// A command-line tool to try the security engine.
//
//    go run ./cmd/check "My customer's number is 01019010046"
//
// If DATABASE_URL is set, it uses the rules from the database and saves the event.
package main

import (
    "fmt"
    "os"
    "strings"

    "norguard/internal/detect"
    "norguard/internal/policy"
    "norguard/internal/store"
)

func main() {
    prompt := strings.Join(os.Args[1:], " ")
    rules := policy.Default()

    var db *store.Store
    if url := os.Getenv("DATABASE_URL"); url != "" {
        s, err := store.Open(url)
        if err != nil {
            fmt.Println("database error:", err)
            os.Exit(1)
        }
        defer s.Close()
        db = s
        if r, err := s.LoadRules(); err == nil {
            rules = r
        }
    }

    findings := detect.Scan(prompt)
    decision := policy.Evaluate(prompt, findings, rules)
    redacted := detect.Redact(prompt, findings)

    fmt.Println("Decision :", strings.ToUpper(string(decision.Action)))
    for _, r := range decision.Reasons {
        fmt.Println("  reason :", r)
    }
    fmt.Println("Findings :", len(findings))
    fmt.Println("Redacted :", redacted)

    if db != nil {
        id, err := db.SaveEvent(decision, findings, redacted)
        if err != nil {
            fmt.Println("could not save the event:", err)
            os.Exit(1)
        }
        fmt.Println("Saved    : event", id)
    }
}
