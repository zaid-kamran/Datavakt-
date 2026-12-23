// The NORGUARD web API.
//
//    go run ./cmd/server
//
// Listens on :8080 (override with NORGUARD_ADDR). Needs DATABASE_URL.
package main

import (
    "log"
    "net/http"
    "os"
    "time"

    "norguard/internal/api"
    "norguard/internal/store"
)

func main() {
    url := os.Getenv("DATABASE_URL")
    if url == "" {
        log.Fatal("DATABASE_URL is not set. Example: set it with $env:DATABASE_URL = \"postgres://norguard:norguard_dev@localhost:5435/norguard?sslmode=disable\"")
    }

    s, err := store.Open(url)
    if err != nil {
        log.Fatalf("database: %v", err)
    }
    defer s.Close()

    addr := os.Getenv("NORGUARD_ADDR")
    if addr == "" {
        addr = ":8080"
    }

    srv := &http.Server{
        Addr:              addr,
        Handler:           api.New(s).Routes(),
        ReadHeaderTimeout: 5 * time.Second,
    }

    log.Printf("NORGUARD API listening on %s", addr)
    if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        log.Fatalf("server: %v", err)
    }
}
