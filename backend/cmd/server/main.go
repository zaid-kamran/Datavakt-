// The NORGUARD web API.
//
//    go run ./cmd/server
//
// Address priority: NORGUARD_ADDR, then PORT (Render/Fly), then :8080.
// Needs DATABASE_URL. If NORGUARD_ADMIN_TOKEN is set, changing rules and using
// the gateway require "Authorization: Bearer <token>".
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
        log.Fatal("DATABASE_URL is not set. Example: $env:DATABASE_URL = \"postgres://norguard:norguard_dev@localhost:5435/norguard?sslmode=disable\"")
    }

    s, err := store.Open(url)
    if err != nil {
        log.Fatalf("database: %v", err)
    }
    defer s.Close()

    addr := os.Getenv("NORGUARD_ADDR")
    if addr == "" {
        if p := os.Getenv("PORT"); p != "" {
            addr = ":" + p
        } else {
            addr = ":8080"
        }
    }

    token := os.Getenv("NORGUARD_ADMIN_TOKEN")
    if token == "" {
        log.Println("WARNING: NORGUARD_ADMIN_TOKEN is not set. Anyone who can reach this server can change the rules.")
    }

    srv := &http.Server{
        Addr:              addr,
        Handler:           withAdminToken(api.New(s).Routes(), token),
        ReadHeaderTimeout: 5 * time.Second,
    }

    log.Printf("NORGUARD API listening on %s", addr)
    if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        log.Fatalf("server: %v", err)
    }
}
