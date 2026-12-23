package api

import (
    "bytes"
    "encoding/json"
    "io"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
)

// fakeOllama returns a test server that looks like Ollama's OpenAI-compatible
// endpoint. It records the last request body so tests can inspect what was
// forwarded.
func fakeOllama(t *testing.T) (*httptest.Server, *string) {
    t.Helper()
    var lastBody string
    ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path != "/v1/chat/completions" {
            http.NotFound(w, r)
            return
        }
        b, _ := io.ReadAll(r.Body)
        lastBody = string(b)
        w.Header().Set("Content-Type", "application/json")
        w.Write([]byte(`{
            "id": "chatcmpl-test",
            "object": "chat.completion",
            "created": 1,
            "model": "qwen2.5:1.5b",
            "choices": [{"index":0,"message":{"role":"assistant","content":"Hello from fake Ollama"},"finish_reason":"stop"}]
        }`))
    }))
    t.Cleanup(ts.Close)
    return ts, &lastBody
}

func TestGatewayBlocksFodselsnummerAndDoesNotCallModel(t *testing.T) {
    ts, _ := testServer(t)
    fake, lastBody := fakeOllama(t)
    t.Setenv("OLLAMA_URL", fake.URL)

    body := `{"model":"qwen2.5:1.5b","messages":[{"role":"user","content":"Analyse customer 01019010046"}]}`
    resp, err := http.Post(ts.URL+"/v1/chat/completions", "application/json", bytes.NewBufferString(body))
    if err != nil {
        t.Fatal(err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusForbidden {
        t.Fatalf("expected 403, got %d", resp.StatusCode)
    }
    if *lastBody != "" {
        t.Errorf("blocked prompt reached the model: %s", *lastBody)
    }

    var out map[string]any
    json.NewDecoder(resp.Body).Decode(&out)
    errObj, ok := out["error"].(map[string]any)
    if !ok {
        t.Fatalf("no error object in response: %v", out)
    }
    if errObj["type"] != "norguard_blocked" {
        t.Errorf("error type: %v", errObj["type"])
    }
}

func TestGatewayForwardsAllowedAndRedacts(t *testing.T) {
    ts, _ := testServer(t)
    fake, lastBody := fakeOllama(t)
    t.Setenv("OLLAMA_URL", fake.URL)

    // Email only -> warn -> forwarded, but with [EMAIL] in place of the address.
    body := `{"model":"qwen2.5:1.5b","messages":[{"role":"user","content":"Write to kari@example.no"}]}`
    resp, err := http.Post(ts.URL+"/v1/chat/completions", "application/json", bytes.NewBufferString(body))
    if err != nil {
        t.Fatal(err)
    }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        got, _ := io.ReadAll(resp.Body)
        t.Fatalf("expected 200, got %d: %s", resp.StatusCode, got)
    }
    if resp.Header.Get("X-Norguard-Decision") != "warn" {
        t.Errorf("decision header: %q", resp.Header.Get("X-Norguard-Decision"))
    }
    if strings.Contains(*lastBody, "kari@example.no") {
        t.Errorf("the real email reached the model: %s", *lastBody)
    }
    if !strings.Contains(*lastBody, "[EMAIL]") {
        t.Errorf("redacted form not forwarded: %s", *lastBody)
    }
}

func TestGatewayForwardsCleanPrompt(t *testing.T) {
    ts, _ := testServer(t)
    fake, _ := fakeOllama(t)
    t.Setenv("OLLAMA_URL", fake.URL)

    body := `{"model":"qwen2.5:1.5b","messages":[{"role":"user","content":"Summarise this meeting"}]}`
    resp, err := http.Post(ts.URL+"/v1/chat/completions", "application/json", bytes.NewBufferString(body))
    if err != nil {
        t.Fatal(err)
    }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        got, _ := io.ReadAll(resp.Body)
        t.Fatalf("expected 200, got %d: %s", resp.StatusCode, got)
    }
    var out chatResponse
    if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
        t.Fatal(err)
    }
    if len(out.Choices) == 0 || out.Choices[0].Message.Content != "Hello from fake Ollama" {
        t.Errorf("unexpected response: %+v", out)
    }
}

func TestGatewayRejectsStream(t *testing.T) {
    ts, _ := testServer(t)
    fake, _ := fakeOllama(t)
    t.Setenv("OLLAMA_URL", fake.URL)

    body := `{"stream":true,"messages":[{"role":"user","content":"hi"}]}`
    resp, err := http.Post(ts.URL+"/v1/chat/completions", "application/json", bytes.NewBufferString(body))
    if err != nil {
        t.Fatal(err)
    }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusBadRequest {
        t.Errorf("expected 400 for stream=true, got %d", resp.StatusCode)
    }
}

func TestGatewayRequiresUserMessage(t *testing.T) {
    ts, _ := testServer(t)
    fake, _ := fakeOllama(t)
    t.Setenv("OLLAMA_URL", fake.URL)

    body := `{"messages":[{"role":"system","content":"you are helpful"}]}`
    resp, err := http.Post(ts.URL+"/v1/chat/completions", "application/json", bytes.NewBufferString(body))
    if err != nil {
        t.Fatal(err)
    }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusBadRequest {
        t.Errorf("expected 400, got %d", resp.StatusCode)
    }
}

func TestGatewayReturns502WhenModelIsDown(t *testing.T) {
    ts, _ := testServer(t)
    // Point OLLAMA_URL at a port where nothing is listening.
    t.Setenv("OLLAMA_URL", "http://127.0.0.1:1")

    body := `{"messages":[{"role":"user","content":"hi"}]}`
    resp, err := http.Post(ts.URL+"/v1/chat/completions", "application/json", bytes.NewBufferString(body))
    if err != nil {
        t.Fatal(err)
    }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusBadGateway {
        got, _ := io.ReadAll(resp.Body)
        t.Errorf("expected 502, got %d: %s", resp.StatusCode, got)
    }
}
