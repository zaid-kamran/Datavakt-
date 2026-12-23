// A tiny command-line tool to try the security engine without a database or a web server.
//
//    go run ./cmd/check "My customer's number is 01019010046"
package main

import (
    "fmt"
    "os"
    "strings"

    "norguard/internal/detect"
    "norguard/internal/policy"
)

func main() {
    prompt := strings.Join(os.Args[1:], " ")
    findings := detect.Scan(prompt)
    decision := policy.Evaluate(prompt, findings, policy.Default())

    fmt.Println("Decision :", strings.ToUpper(string(decision.Action)))
    for _, r := range decision.Reasons {
        fmt.Println("  reason :", r)
    }
    fmt.Println("Findings :", len(findings))
    fmt.Println("Redacted :", detect.Redact(prompt, findings))
}
