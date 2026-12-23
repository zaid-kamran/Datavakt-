// Shows the saved events and the counts.
//
//    go run ./cmd/events              all events
//    go run ./cmd/events incidents    only warned and blocked
package main

import (
    "fmt"
    "os"

    "norguard/internal/store"
)

func main() {
    s, err := store.Open(os.Getenv("DATABASE_URL"))
    if err != nil {
        fmt.Println("database error:", err)
        os.Exit(1)
    }
    defer s.Close()

    filter := ""
    if len(os.Args) > 1 {
        filter = os.Args[1]
    }

    st, err := s.Stats()
    if err != nil {
        fmt.Println("error:", err)
        os.Exit(1)
    }
    fmt.Printf("Total %d | allowed %d | warned %d | blocked %d\n\n", st.Total, st.Allowed, st.Warned, st.Blocked)

    events, err := s.ListEvents(filter, 10)
    if err != nil {
        fmt.Println("error:", err)
        os.Exit(1)
    }
    for _, e := range events {
        fmt.Printf("#%-3d %s  %-5s  %s\n", e.ID, e.CreatedAt.Local().Format("15:04:05"), e.Decision, e.RedactedPrompt)
    }
}
