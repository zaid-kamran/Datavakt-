package main

import (
    "crypto/subtle"
    "net/http"
    "strings"
)

func withAdminToken(next http.Handler, token string) http.Handler {
    if token == "" {
        return next
    }
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if protected(r) && !tokenOK(r, token) {
            w.Header().Set("Content-Type", "application/json; charset=utf-8")
            w.Header().Set("WWW-Authenticate", "Bearer")
            w.WriteHeader(http.StatusUnauthorized)
            _, _ = w.Write([]byte(`{"error":"missing or wrong admin token"}`))
            return
        }
        next.ServeHTTP(w, r)
    })
}

func protected(r *http.Request) bool {
    if r.URL.Path == "/v1/chat/completions" && r.Method == http.MethodPost {
        return true
    }
    if strings.HasPrefix(r.URL.Path, "/api/policies") {
        switch r.Method {
        case http.MethodGet, http.MethodHead, http.MethodOptions:
            return false
        }
        return true
    }
    return false
}

func tokenOK(r *http.Request, token string) bool {
    auth := r.Header.Get("Authorization")
    if !strings.HasPrefix(auth, "Bearer ") {
        return false
    }
    got := strings.TrimPrefix(auth, "Bearer ")
    return subtle.ConstantTimeCompare([]byte(got), []byte(token)) == 1
}
