// Package store is the only code that talks to PostgreSQL.
// Everything else asks the store to save or load things.
package store

import (
    "database/sql"
    "encoding/json"
    "errors"
    "fmt"
    "time"

    _ "github.com/lib/pq" // the PostgreSQL driver for database/sql

    "norguard/internal/detect"
    "norguard/internal/policy"
)

var (
    ErrBadAction   = errors.New("action must be allow, warn or block")
    ErrUnknownType = errors.New("unknown finding type")
)

// How many times Open tries to reach the database (one try per second).
// The database container may still be starting when the program starts.
var retries = 15

// schema is plain SQL. "IF NOT EXISTS" means it is safe to run on every start.
const schema = `
CREATE TABLE IF NOT EXISTS policies (
    finding_type TEXT PRIMARY KEY,
    action       TEXT NOT NULL CHECK (action IN ('allow', 'warn', 'block'))
);

CREATE TABLE IF NOT EXISTS events (
    id              SERIAL PRIMARY KEY,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    decision        TEXT NOT NULL CHECK (decision IN ('allow', 'warn', 'block')),
    findings        JSONB NOT NULL DEFAULT '[]',
    reasons         JSONB NOT NULL DEFAULT '[]',
    redacted_prompt TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS events_created_idx  ON events (created_at DESC);
CREATE INDEX IF NOT EXISTS events_decision_idx ON events (decision);
`

type Store struct{ db *sql.DB }

// Event is one checked prompt. Note: there is no field for the original prompt.
type Event struct {
    ID             int              `json:"id"`
    CreatedAt      time.Time        `json:"created_at"`
    Decision       string           `json:"decision"`
    Findings       []detect.Finding `json:"findings"`
    Reasons        []string         `json:"reasons"`
    RedactedPrompt string           `json:"redacted_prompt"`
}

type Stats struct {
    Total   int `json:"total"`
    Allowed int `json:"allowed"`
    Warned  int `json:"warned"`
    Blocked int `json:"blocked"`
}

// Open connects to the database, creates the tables if needed and adds the default rules.
func Open(url string) (*Store, error) {
    db, err := sql.Open("postgres", url)
    if err != nil {
        return nil, err
    }
    var last error
    for i := 0; i < retries; i++ {
        if last = db.Ping(); last == nil {
            break
        }
        time.Sleep(time.Second)
    }
    if last != nil {
        db.Close()
        return nil, fmt.Errorf("cannot reach the database: %w", last)
    }
    if _, err := db.Exec(schema); err != nil {
        db.Close()
        return nil, fmt.Errorf("cannot create tables: %w", err)
    }
    // Add the default rules, but never overwrite rules an administrator has changed.
    for findingType, action := range policy.Default() {
        _, err := db.Exec(
            `INSERT INTO policies (finding_type, action) VALUES ($1, $2) ON CONFLICT (finding_type) DO NOTHING`,
            findingType, string(action))
        if err != nil {
            db.Close()
            return nil, err
        }
    }
    return &Store{db}, nil
}

func (s *Store) Close() { s.db.Close() }

// Ping tells us whether the database is still reachable.
func (s *Store) Ping() error { return s.db.Ping() }

// ---- Policies ------------------------------------------------------------

func (s *Store) LoadRules() (policy.Rules, error) {
    rows, err := s.db.Query(`SELECT finding_type, action FROM policies`)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    rules := policy.Rules{}
    for rows.Next() {
        var t, a string
        if err := rows.Scan(&t, &a); err != nil {
            return nil, err
        }
        rules[t] = policy.Action(a)
    }
    return rules, rows.Err()
}

// SetRule changes what happens for one finding type.
func (s *Store) SetRule(findingType string, action policy.Action) error {
    if action != policy.Allow && action != policy.Warn && action != policy.Block {
        return ErrBadAction
    }
    if _, known := policy.Default()[findingType]; !known {
        return ErrUnknownType
    }
    _, err := s.db.Exec(
        `INSERT INTO policies (finding_type, action) VALUES ($1, $2)
         ON CONFLICT (finding_type) DO UPDATE SET action = EXCLUDED.action`,
        findingType, string(action))
    return err
}

// ---- Events --------------------------------------------------------------

// SaveEvent stores one decision. It receives the REDACTED prompt only.
func (s *Store) SaveEvent(d policy.Decision, findings []detect.Finding, redacted string) (int, error) {
    if findings == nil {
        findings = []detect.Finding{}
    }
    reasons := d.Reasons
    if reasons == nil {
        reasons = []string{}
    }
    fj, _ := json.Marshal(findings)
    rj, _ := json.Marshal(reasons)

    var id int
    err := s.db.QueryRow(
        `INSERT INTO events (decision, findings, reasons, redacted_prompt)
         VALUES ($1, $2, $3, $4) RETURNING id`,
        string(d.Action), string(fj), string(rj), redacted).Scan(&id)
    return id, err
}

// ListEvents returns the newest events first.
// filter: "" (all), "allow", "warn", "block", or "incidents" (warn and block).
func (s *Store) ListEvents(filter string, limit int) ([]Event, error) {
    if limit <= 0 || limit > 500 {
        limit = 50
    }
    where := ""
    args := []any{limit}
    switch filter {
    case "":
    case "incidents":
        where = "WHERE decision IN ('warn', 'block')"
    case "allow", "warn", "block":
        where = "WHERE decision = $2"
        args = append(args, filter)
    default:
        return nil, fmt.Errorf("unknown filter %q", filter)
    }

    rows, err := s.db.Query(
        `SELECT id, created_at, decision, findings, reasons, redacted_prompt
         FROM events `+where+` ORDER BY created_at DESC, id DESC LIMIT $1`, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    events := []Event{}
    for rows.Next() {
        var e Event
        var fj, rj []byte
        if err := rows.Scan(&e.ID, &e.CreatedAt, &e.Decision, &fj, &rj, &e.RedactedPrompt); err != nil {
            return nil, err
        }
        json.Unmarshal(fj, &e.Findings)
        json.Unmarshal(rj, &e.Reasons)
        events = append(events, e)
    }
    return events, rows.Err()
}

func (s *Store) Stats() (Stats, error) {
    var st Stats
    err := s.db.QueryRow(`
        SELECT COUNT(*),
               COUNT(*) FILTER (WHERE decision = 'allow'),
               COUNT(*) FILTER (WHERE decision = 'warn'),
               COUNT(*) FILTER (WHERE decision = 'block')
        FROM events`).Scan(&st.Total, &st.Allowed, &st.Warned, &st.Blocked)
    return st, err
}
