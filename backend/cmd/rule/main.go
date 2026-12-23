// Changes a rule in the database.
//
//    go run ./cmd/rule email block
//    go run ./cmd/rule email warn
package main

import (
    "fmt"
    "os"

    "norguard/internal/policy"
    "norguard/internal/store"
)

func main() {
    if len(os.Args) != 3 {
        fmt.Println("usage: go run ./cmd/rule <finding_type> <allow|warn|block>")
        fmt.Println("types: fodselsnummer, possible_fodselsnummer, email, confidential_marker")
        os.Exit(1)
    }
    s, err := store.Open(os.Getenv("DATABASE_URL"))
    if err != nil {
        fmt.Println("database error:", err)
        os.Exit(1)
    }
    defer s.Close()

    if err := s.SetRule(os.Args[1], policy.Action(os.Args[2])); err != nil {
        fmt.Println("error:", err)
        os.Exit(1)
    }
    rules, _ := s.LoadRules()
    for t, a := range rules {
        fmt.Printf("%-24s %s\n", t, a)
    }
}
