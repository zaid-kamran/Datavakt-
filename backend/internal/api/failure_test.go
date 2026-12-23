package api

import (
    "bytes"
    "net/http"
    "strings"
    "testing"
)

func TestCheckRejectsOversizedBody(t *testing.T) {
    ts, _ := testServer(t)
    // > 100 KB, which is the maxPromptBytes limit.
    big := strings.Repeat("a", 200*1024)
    body := `{"prompt":"` + big + `"}`
    resp, err := http.Post(ts.URL+"/api/check", "application/json", bytes.NewBufferString(body))
    if err != nil {
        t.Fatal(err)
    }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusBadRequest && resp.StatusCode != http.StatusRequestEntityTooLarge {
        t.Errorf("oversized body: status %d", resp.StatusCode)
    }
}

func TestCheckRejectsEmptyBody(t *testing.T) {
    ts, _ := testServer(t)
    resp, err := http.Post(ts.URL+"/api/check", "application/json", bytes.NewBufferString(""))
    if err != nil {
        t.Fatal(err)
    }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusBadRequest {
        t.Errorf("empty body: status %d", resp.StatusCode)
    }
}

func TestCheckRejectsUnknownField(t *testing.T) {
    ts, _ := testServer(t)
    resp, err := http.Post(ts.URL+"/api/check", "application/json",
        bytes.NewBufferString(`{"prompt":"hi","extra":"field"}`))
    if err != nil {
        t.Fatal(err)
    }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusBadRequest {
        t.Errorf("unknown field: status %d", resp.StatusCode)
    }
}

func TestCheckRejectsInvalidUTF8(t *testing.T) {
    ts, _ := testServer(t)
    // Bytes that are not valid UTF-8 inside the JSON string.
    bad := []byte{0xff, 0xfe, 0xfd}
    body := append([]byte(`{"prompt":"`), bad...)
    body = append(body, []byte(`"}`)...)
    resp, err := http.Post(ts.URL+"/api/check", "application/json", bytes.NewBuffer(body))
    if err != nil {
        t.Fatal(err)
    }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusBadRequest {
        t.Errorf("invalid UTF-8: status %d", resp.StatusCode)
    }
}

func TestCheckRejectsWrongContentType(t *testing.T) {
    ts, _ := testServer(t)
    resp, err := http.Post(ts.URL+"/api/check", "text/plain", bytes.NewBufferString(`{"prompt":"hi"}`))
    if err != nil {
        t.Fatal(err)
    }
    defer resp.Body.Close()
    // We accept any content type; what matters is the body parses as JSON.
    if resp.StatusCode != http.StatusOK {
        t.Errorf("wrong content type but valid JSON: status %d", resp.StatusCode)
    }
}
