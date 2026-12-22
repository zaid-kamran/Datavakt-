package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var db *pgxpool.Pool

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func parseOrgID(r *http.Request) (int, bool) {
	raw := strings.TrimSpace(r.Header.Get("X-Organisation-Id"))
	if raw == "" {
		return 1, true
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil || parsed <= 0 {
		return 0, false
	}
	return parsed, true
}

func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Organisation-Id")
}

func handleCORS(w http.ResponseWriter, r *http.Request) bool {
	allowedOrigins := map[string]bool{
		"https://datavakt-zbip.vercel.app": true,
		"http://localhost:3000":            true,
	}

	origin := r.Header.Get("Origin")
	if allowedOrigins[origin] {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Vary", "Origin")
	} else {
		w.Header().Set("Access-Control-Allow-Origin", "*")
	}

	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Organisation-Id")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return true
	}
	return false
}

func main() {
	_ = godotenv.Load()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("pgxpool.New failed: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("database ping failed: %v", err)
	}
	db = pool

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		status := "ok"
		code := http.StatusOK
		if err := db.Ping(r.Context()); err != nil {
			status = "db_error"
			code = http.StatusServiceUnavailable
		}
		writeJSON(w, code, map[string]string{
			"status":  status,
			"service": "norguard-api",
			"version": "0.1.0-mvp",
		})
	})

	mux.HandleFunc("GET /v1/policies", func(w http.ResponseWriter, r *http.Request) {
		orgID, ok := parseOrgID(r)
		if !ok {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid X-Organisation-Id"})
			return
		}

		rows, err := db.Query(r.Context(), `
			SELECT id, organisation_id, name, rule_type, rule_config, enabled
			FROM policies
			WHERE organisation_id = $1
			ORDER BY id ASC`, orgID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to query policies"})
			return
		}
		defer rows.Close()

		type policyDTO struct {
			ID             int64           `json:"id"`
			OrganisationID int             `json:"organisation_id"`
			Name           string          `json:"name"`
			RuleType       string          `json:"rule_type"`
			RuleConfig     json.RawMessage `json:"rule_config"`
			Enabled        bool            `json:"enabled"`
		}

		items := make([]policyDTO, 0)
		for rows.Next() {
			var p policyDTO
			if err := rows.Scan(&p.ID, &p.OrganisationID, &p.Name, &p.RuleType, &p.RuleConfig, &p.Enabled); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to scan policy"})
				return
			}
			items = append(items, p)
		}
		if err := rows.Err(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "policy rows error"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{"policies": items})
	})

	mux.HandleFunc("GET /v1/events", func(w http.ResponseWriter, r *http.Request) {
		orgID, ok := parseOrgID(r)
		if !ok {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid X-Organisation-Id"})
			return
		}

		limit := 50
		if rawLimit := strings.TrimSpace(r.URL.Query().Get("limit")); rawLimit != "" {
			parsed, err := strconv.Atoi(rawLimit)
			if err != nil || parsed <= 0 {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid limit"})
				return
			}
			if parsed > 100 {
				parsed = 100
			}
			limit = parsed
		}

		rows, err := db.Query(r.Context(), `
			SELECT id, organisation_id, ai_system_id, model, status, http_status,
			       policy_action, policy_rule, policy_reason, created_at
			FROM gateway_events
			WHERE organisation_id = $1
			ORDER BY id DESC
			LIMIT $2`, orgID, limit)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to query events"})
			return
		}
		defer rows.Close()

		type eventDTO struct {
			ID             int64     `json:"id"`
			OrganisationID int       `json:"organisation_id"`
			AISystemID     *int      `json:"ai_system_id,omitempty"`
			Model          string    `json:"model"`
			Status         string    `json:"status"`
			HTTPStatus     int       `json:"http_status"`
			PolicyAction   string    `json:"policy_action"`
			PolicyRule     string    `json:"policy_rule"`
			PolicyReason   string    `json:"policy_reason"`
			CreatedAt      time.Time `json:"created_at"`
		}

		items := make([]eventDTO, 0)
		for rows.Next() {
			var e eventDTO
			if err := rows.Scan(
				&e.ID, &e.OrganisationID, &e.AISystemID, &e.Model,
				&e.Status, &e.HTTPStatus, &e.PolicyAction, &e.PolicyRule,
				&e.PolicyReason, &e.CreatedAt,
			); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to scan event"})
				return
			}
			items = append(items, e)
		}
		if err := rows.Err(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "event rows error"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{"events": items})
	})

	mux.HandleFunc("POST /v1/chat/completions", chatCompletionsHandler)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if handleCORS(w, r) {
			return
		}
		mux.ServeHTTP(w, r)
	})

	srv := &http.Server{
		Addr:              "0.0.0.0:" + port,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("NORGUARD listening on :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("ListenAndServe failed: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
