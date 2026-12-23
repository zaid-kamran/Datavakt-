package api

import (
    "bytes"
    "database/sql"
    "encoding/json"
    "fmt"
    "net/http"
    "net/http/httptest"
    "net/url"
    "os"
    "testing"
    "time"

    "norguard/internal/store"
)

// testServer starts a real store in a temporary schema and wraps it in the API.
// Skipped when DATABASE_URL is not set.
func testServer(t *testing.T) (*httptest.Server, *store.Store) {
    t.Helper()
    s := testStore(t)
    ts := httptest.NewServer(New(s).Routes())
    t.Cleanup(ts.Close)
    return ts, s
}

func testStore(t *testing.T) *store.Store {
    t.Helper()
    base := os.Getenv("DATABASE_URL")
    if base == "" {
        t.Skip("set DATABASE_URL to run the API tests")
    }
    schemaName := fmt.Sprintf("apitest_%d", time.Now().UnixNano())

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

    s, err := store.Open(u.String())
    if err != nil {
        t.Fatal(err)
    }
    t.Cleanup(s.Close)
    return s
}

func TestHealth(t *testing.T) {
    ts, _ := testServer(t)
    resp, err := http.Get(ts.URL + "/health")
    if err != nil {
        t.Fatal(err)
    }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        t.Errorf("status %d", resp.StatusCode)
    }
    var body map[string]string
    json.NewDecoder(resp.Body).Decode(&body)
    if body["status"] != "ok" || body["database"] != "ok" {
        t.Errorf("got %v", body)
    }
}

func TestCheckBlocksAndSaves(t *testing.T) {
    ts, _ := testServer(t)
    body := `{"prompt":"Customer 01019010046 wrote to kari@example.no"}`
    resp, err := http.Post(ts.URL+"/api/check", "application/json", bytes.NewBufferString(body))
    if err != nil {
        t.Fatal(err)
    }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        t.Fatalf("status %d", resp.StatusCode)
    }
    var out checkResponse
    json.NewDecoder(resp.Body).Decode(&out)
    if out.Decision != "block" {
        t.Errorf("decision %q", out.Decision)
    }
    if len(out.Reasons) != 2 {
        t.Errorf("reasons %v", out.Reasons)
    }
    if out.RedactedPrompt != "Customer [FODSELSNUMMER] wrote to [EMAIL]" {
        t.Errorf("redacted %q", out.RedactedPrompt)
    }
    if out.ID == 0 {
        t.Error("no event id returned")
    }
}

func TestCheckRejectsBadJSON(t *testing.T) {
    ts, _ := testServer(t)
    resp, err := http.Post(ts.URL+"/api/check", "application/json", bytes.NewBufferString("{not json"))
    if err != nil {
        t.Fatal(err)
    }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusBadRequest {
        t.Errorf("status %d", resp.StatusCode)
    }
}

func TestCheckRejectsTrailingGarbage(t *testing.T) {
    ts, _ := testServer(t)
    resp, err := http.Post(ts.URL+"/api/check", "application/json",
        bytes.NewBufferString(`{"prompt":"a"}{"prompt":"b"}`))
    if err != nil {
        t.Fatal(err)
    }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusBadRequest {
        t.Errorf("status %d", resp.StatusCode)
    }
}

func TestStats(t *testing.T) {
    ts, _ := testServer(t)
    http.Post(ts.URL+"/api/check", "application/json", bytes.NewBufferString(`{"prompt":"hi"}`))
    resp, err := http.Get(ts.URL + "/api/stats")
    if err != nil {
        t.Fatal(err)
    }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        t.Fatalf("status %d", resp.StatusCode)
    }
    var st store.Stats
    json.NewDecoder(resp.Body).Decode(&st)
    if st.Total < 1 {
        t.Errorf("got %+v", st)
    }
}

func TestPoliciesGetAndPut(t *testing.T) {
    ts, _ := testServer(t)

    resp, err := http.Get(ts.URL + "/api/policies")
    if err != nil {
        t.Fatal(err)
    }
    var rules map[string]string
    json.NewDecoder(resp.Body).Decode(&rules)
    resp.Body.Close()
    if rules["email"] == "" {
        t.Errorf("email rule missing: %v", rules)
    }

    req, _ := http.NewRequest(http.MethodPut, ts.URL+"/api/policies",
        bytes.NewBufferString(`{"finding_type":"email","action":"block"}`))
    req.Header.Set("Content-Type", "application/json")
    resp, err = http.DefaultClient.Do(req)
    if err != nil {
        t.Fatal(err)
    }
    resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        t.Fatalf("put status %d", resp.StatusCode)
    }

    body := `{"prompt":"Write to kari@example.no"}`
    resp, _ = http.Post(ts.URL+"/api/check", "application/json", bytes.NewBufferString(body))
    var out checkResponse
    json.NewDecoder(resp.Body).Decode(&out)
    resp.Body.Close()
    if out.Decision != "block" {
        t.Errorf("after rule change, decision %q", out.Decision)
    }

    req, _ = http.NewRequest(http.MethodPut, ts.URL+"/api/policies",
        bytes.NewBufferString(`{"finding_type":"email","action":"warn"}`))
    req.Header.Set("Content-Type", "application/json")
    http.DefaultClient.Do(req)
}

func TestPutPoliciesRejectsBadAction(t *testing.T) {
    ts, _ := testServer(t)
    req, _ := http.NewRequest(http.MethodPut, ts.URL+"/api/policies",
        bytes.NewBufferString(`{"finding_type":"email","action":"explode"}`))
    req.Header.Set("Content-Type", "application/json")
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        t.Fatal(err)
    }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusBadRequest {
        t.Errorf("status %d", resp.StatusCode)
    }
}

func TestEventsFilter(t *testing.T) {
    ts, _ := testServer(t)
    http.Post(ts.URL+"/api/check", "application/json", bytes.NewBufferString(`{"prompt":"hello"}`))
    http.Post(ts.URL+"/api/check", "application/json", bytes.NewBufferString(`{"prompt":"customer 01019010046"}`))

    resp, err := http.Get(ts.URL + "/api/events?filter=block")
    if err != nil {
        t.Fatal(err)
    }
    defer resp.Body.Close()
    var events []store.Event
    json.NewDecoder(resp.Body).Decode(&events)
    if len(events) == 0 {
        t.Error("expected at least one blocked event")
    }
    for _, e := range events {
        if e.Decision != "block" {
            t.Errorf("filter leaked %q", e.Decision)
        }
    }
}

func TestEventsRejectsUnknownFilter(t *testing.T) {
    ts, _ := testServer(t)
    resp, err := http.Get(ts.URL + "/api/events?filter=nonsense")
    if err != nil {
        t.Fatal(err)
    }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusBadRequest {
        t.Errorf("status %d", resp.StatusCode)
    }
}
