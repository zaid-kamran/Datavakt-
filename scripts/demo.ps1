# NORGUARD end-to-end demo.
#
# Prerequisites:
#   - PostgreSQL container norguard-db is running (docker compose up -d)
#   - The API server is running on :8081 (go run ./cmd/server)
#   - Ollama is running with the model in $env:OLLAMA_MODEL (default qwen2.5:1.5b)
#
# Usage:
#   .\scripts\demo.ps1

$ErrorActionPreference = "Stop"
$api = if ($env:NORGUARD_API_URL) { $env:NORGUARD_API_URL } else { "http://localhost:8081" }
$model = if ($env:OLLAMA_MODEL) { $env:OLLAMA_MODEL } else { "qwen2.5:1.5b" }
$bodyFile = Join-Path $PSScriptRoot "demo-body.json"

function Section($title) {
    Write-Host ""
    Write-Host "============================================================" -ForegroundColor DarkGray
    Write-Host "  $title" -ForegroundColor Cyan
    Write-Host "============================================================" -ForegroundColor DarkGray
}

function PostJson($path, $json) {
    [IO.File]::WriteAllText($bodyFile, $json, [Text.UTF8Encoding]::new($false))
    $out = curl.exe -s -i -X POST "$api$path" -H "Content-Type: application/json" --data-binary "@$bodyFile"
    Remove-Item $bodyFile -ErrorAction SilentlyContinue
    return $out
}

Section "1. Health"
curl.exe -s "$api/health"
Write-Host ""

Section "2. Direct check: fødselsnummer (expect BLOCK)"
$prompt = "My customer's fødselsnummer is 01019010046. Can you analyse this customer? Mail kari@example.no"
$json = @{ prompt = $prompt } | ConvertTo-Json -Compress
PostJson "/api/check" $json

Section "3. Direct check: clean prompt (expect ALLOW)"
$json = @{ prompt = "Summarise this meeting" } | ConvertTo-Json -Compress
PostJson "/api/check" $json

Section "4. Change rule: email -> block, then recheck the email prompt"
[IO.File]::WriteAllText($bodyFile, '{"finding_type":"email","action":"block"}', [Text.UTF8Encoding]::new($false))
curl.exe -s -X PUT "$api/api/policies" -H "Content-Type: application/json" --data-binary "@$bodyFile"
Remove-Item $bodyFile -ErrorAction SilentlyContinue
Write-Host ""
$json = @{ prompt = "Write to kari@example.no" } | ConvertTo-Json -Compress
PostJson "/api/check" $json

Section "5. Put the email rule back to warn"
[IO.File]::WriteAllText($bodyFile, '{"finding_type":"email","action":"warn"}', [Text.UTF8Encoding]::new($false))
curl.exe -s -X PUT "$api/api/policies" -H "Content-Type: application/json" --data-binary "@$bodyFile"
Remove-Item $bodyFile -ErrorAction SilentlyContinue
Write-Host ""

Section "6. Gateway: fødselsnummer to /v1/chat/completions (expect 403, model not called)"
$chat = @{
    model = $model
    messages = @(@{ role = "user"; content = "My customer's fødselsnummer is 01019010046. Can you analyse this customer?" })
} | ConvertTo-Json -Depth 5 -Compress
PostJson "/v1/chat/completions" $chat

Section "7. Gateway: email-only prompt (expect 200, X-Norguard-Decision: warn, [EMAIL] forwarded)"
$chat = @{
    model = $model
    messages = @(@{ role = "user"; content = "Say hello in one sentence to kari@example.no" })
} | ConvertTo-Json -Depth 5 -Compress
PostJson "/v1/chat/completions" $chat

Section "8. Stats"
curl.exe -s "$api/api/stats"
Write-Host ""

Section "9. Prove the real number was never stored"
Write-Host "Run this manually: docker exec -it norguard-db psql -U norguard -d norguard -c `"SELECT COUNT(*) FROM events WHERE redacted_prompt LIKE '%01019010046%';`""
Write-Host "Expected: 0"
