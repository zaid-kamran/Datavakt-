cd C:\Users\zaidk\Projects\datavakt

$readme = @'
<div align="center">

# 🛡️ NORGUARD

### An AI security gateway that checks every prompt for Norwegian personal data before it reaches a model

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-Neon-4169E1?style=for-the-badge&logo=postgresql&logoColor=white)
![Next.js](https://img.shields.io/badge/Next.js-000000?style=for-the-badge&logo=nextdotjs&logoColor=white)
![Ollama](https://img.shields.io/badge/Ollama-000000?style=for-the-badge&logo=ollama&logoColor=white)
![Render](https://img.shields.io/badge/Render-46E3B7?style=for-the-badge&logo=render&logoColor=black)
![Vercel](https://img.shields.io/badge/Vercel-000000?style=for-the-badge&logo=vercel&logoColor=white)

[![CI](https://github.com/zaid-kamran/Datavakt-/actions/workflows/ci.yml/badge.svg)](https://github.com/zaid-kamran/Datavakt-/actions/workflows/ci.yml)
![Made in Norway](https://img.shields.io/badge/made%20in-Norway%20🇳🇴-ef4444?style=flat-square)

[**Live demo**](https://norguard.vercel.app) &nbsp;•&nbsp; [**Quick start**](#quick-start) &nbsp;•&nbsp; [**API**](#api) &nbsp;•&nbsp; [**Security and privacy**](#security-and-privacy) &nbsp;•&nbsp; [**Testing**](#testing)

</div>

<br/>

NORGUARD sits between an application and an AI model. Every prompt is scanned with **plain, deterministic Go code** (no AI is used to decide), a policy turns what was found into **allow, warn or block**, and the decision is saved with the prompt **already redacted**. A blocked prompt never reaches the model.

<!-- Add a screenshot: save it as docs/dashboard.png, then remove these comment marks.
![NORGUARD dashboard](docs/dashboard.png)
-->

## Why

Employees paste customer data into AI assistants. In Norway that often includes a **fødselsnummer**, which is personal data that should not be sent to an external provider by accident. NORGUARD makes that boundary explicit, testable and auditable instead of trusting the model or the user to behave.

## Features

- **Real fødselsnummer validation.** Not "any 11 digits": the date must exist (including D-numbers and H-numbers) and both modulus-11 control digits must be correct. Numbers that look right but fail a check are flagged separately as a warning.
- **More detectors:** email addresses and confidentiality markers such as *konfidensielt*, *fortrolig* and *taushetsplikt*.
- **Rules are data.** Each finding type maps to `allow`, `warn` or `block` in the database and can be changed without redeploying.
- **Worst action wins.** One blocked finding blocks the whole request. A finding type with no rule is blocked.
- **OpenAI-compatible gateway** (`POST /v1/chat/completions`) that scans **every message**, including `system` and earlier turns, redacts them, and only then forwards to a local or hosted model.
- **Audit trail without the secrets.** Events store the decision, the finding types with positions, the reasons and the *redacted* prompt. The original prompt is never stored.
- **Dashboard** with four views: Dashboard, Security, Policies and Incidents.
- **Optional admin token** that protects rule changes and gateway use on a public server.

## How it works

~~~mermaid
flowchart LR
    C[👤 Client or app] --> GW
    B[🖥️ Next.js dashboard<br/>Vercel] --> GW
    subgraph GW[⚙️ Go API · Render]
        direction TB
        T[Token and size checks]
        D[Detect<br/>fødselsnummer · email · markers]
        P[Policy<br/>allow · warn · block]
    end
    GW --> DB[(🐘 PostgreSQL · Neon<br/>rules and redacted events)]
    GW -. allowed or warned, redacted .-> M[🧠 Model<br/>Ollama or any /v1 API]
~~~

1. A request arrives, either a single prompt (`/api/check`) or a chat (`/v1/chat/completions`).
2. The body size and UTF-8 are validated, and protected routes check the admin token if one is configured.
3. Every message is scanned. One policy decision is made for the whole conversation.
4. The event is saved with the **redacted** text.
5. **Block:** return `403` with the reasons, and the model is never called. **Allow or warn:** every message is redacted and then forwarded.

### Detection and default rules

| Finding | What it matches | Default |
|---|---|---|
| `fodselsnummer` | 11 digits, valid date (incl. D- and H-numbers), both control digits correct | **block** |
| `possible_fodselsnummer` | 11 digits that look like one but fail a check | warn |
| `email` | email addresses | warn |
| `confidential_marker` | konfidensielt, fortrolig, taushetsplikt, confidential, internal use only | **block** |

## Live demo

**https://norguard.vercel.app**

- The dashboard talks to the API on Render and the database on Neon.
- **Demo data is shared.** Never paste real personal data. Use made-up numbers such as `01019010046`.
- Changing rules needs the admin token, so the hosted Policies page is for viewing.
- The first load after idle can take about a minute (free hosting spins down).
- The gateway needs a reachable model. Without one it returns `502`. The model is not hosted by this project.

## API

| Method | Path | Auth | Description |
|:---:|---|:---:|---|
| `GET` | `/health` | open | Service and database status. `503` if the database is down |
| `POST` | `/api/check` | open | `{ "prompt": "..." }` returns the decision, reasons, findings and redacted prompt, and saves the event |
| `GET` | `/api/events?limit=10&decision=block` | open | Recent events, newest first |
| `GET` | `/api/stats` | open | Counts: total, allowed, warned, blocked |
| `GET` | `/api/policies` | open | The current rules |
| `PUT` | `/api/policies` | token | `{ "finding_type": "email", "action": "block" }` |
| `POST` | `/v1/chat/completions` | token | OpenAI-compatible gateway (no streaming) |

"token" means `Authorization: Bearer <NORGUARD_ADMIN_TOKEN>` is required **when that variable is set**. Without the variable, everything is open, which is meant for local development only. The server logs a warning in that case.

Example (PowerShell):

~~~powershell
$api = "http://localhost:8080"
$body = @{ prompt = "Customer 01019010046 wrote to kari@example.no" } | ConvertTo-Json
Invoke-RestMethod -Uri "$api/api/check" -Method Post -ContentType "application/json" -Body $body
~~~

Response:

~~~json
{
  "id": 47,
  "decision": "block",
  "reasons": [
    "Found a Norwegian national ID number (fødselsnummer) (rule: block).",
    "Found an email address (rule: warn)."
  ],
  "findings": [
    { "type": "fodselsnummer", "start": 9, "end": 20 },
    { "type": "email", "start": 31, "end": 46 }
  ],
  "redacted_prompt": "Customer [FODSELSNUMMER] wrote to [EMAIL]"
}
~~~

Gateway (bash):

~~~bash
curl -X POST "$API/v1/chat/completions" \
  -H "Authorization: Bearer $NORGUARD_ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"model":"qwen2.5:1.5b","messages":[{"role":"user","content":"Summarise this meeting"}]}'
~~~

| Status | Meaning |
|:---:|---|
| `400` | Invalid JSON or UTF-8, body over 1 MiB, no messages, no `user` message, non-text content, or `stream: true` |
| `401` | Missing or wrong admin token |
| `403` | Blocked by policy, with the reasons. The model was not called |
| `502` | The model could not be reached |

Fields such as `temperature` and `max_tokens` are passed through untouched. The `X-Norguard-Decision` response header shows `allow` or `warn`.

## Quick start

**Needs:** Go, Docker Desktop, Node.js 20+, and optionally [Ollama](https://ollama.com/) for the gateway.

~~~powershell
git clone https://github.com/zaid-kamran/Datavakt-.git
cd Datavakt-
docker compose up -d
~~~

Backend (use the port from `docker-compose.yml` in the URL):

~~~powershell
cd backend
$env:DATABASE_URL = "postgres://norguard:norguard_dev@localhost:5435/norguard?sslmode=disable"
go run ./cmd/server
~~~

Frontend, in a new terminal:

~~~powershell
cd frontend
$env:NEXT_PUBLIC_API_URL = "http://localhost:8080"
npm install
npm run dev
~~~

Open http://localhost:3000. For the gateway, run `ollama pull qwen2.5:1.5b`.

The database password above is for local development only.

### Configuration

| Variable | Used by | Purpose |
|---|---|---|
| `DATABASE_URL` | backend | PostgreSQL connection string. Use `sslmode=require` for hosted databases |
| `NORGUARD_ADDR` / `PORT` | backend | Listen address. `PORT` is used on Render. Default `:8080` |
| `NORGUARD_ADMIN_TOKEN` | backend | Protects `PUT /api/policies` and `/v1/chat/completions` when set |
| `OLLAMA_URL` | backend | Model base URL. Works with `http://host:11434` and with `.../v1` URLs |
| `OLLAMA_MODEL` | backend | Default model name |
| `OLLAMA_API_KEY` | backend | Sent as a bearer token to a hosted model provider |
| `NEXT_PUBLIC_API_URL` | frontend | Backend base URL, **baked in at build time**. Redeploy after changing it |

## Testing

~~~powershell
cd backend
go vet ./...
go test ./... -count=1
~~~

- Unit tests cover detection (valid and invalid numbers, D- and H-numbers, leap days, redaction), policy decisions, the store and the HTTP API.
- Database tests run in a temporary schema and **skip when `DATABASE_URL` is not set**. CI runs them against a real PostgreSQL service and fails if any are skipped.
- Failure tests cover malformed JSON, trailing garbage, unknown fields, invalid UTF-8, oversized bodies, wrong content type and an unreachable model.
- `scripts/demo.ps1` runs an end-to-end walkthrough against a running server (set `$env:NORGUARD_API_URL` if it is not on the default port).

Checked by hand against a running server:

- A fødselsnummer in an **earlier** message, with a clean last message, is blocked by the gateway with `403`.
- A blocked prompt never reaches the model.
- The original number is not in the `events` table, and not in the API output.
- With the database stopped, `/health` returns `503` and other endpoints `500`. The server stays up and recovers when the database returns.

## Deployment

| Part | Where | Settings |
|---|---|---|
| Database | Neon | Connection string with `sslmode=require` |
| Backend | Render web service | Root directory `backend`, build `go build -o server ./cmd/server`, start `./server`, env `DATABASE_URL` and `NORGUARD_ADMIN_TOKEN` |
| Frontend | Vercel | Root directory `frontend`, env `NEXT_PUBLIC_API_URL` set for **Production**, then redeploy |

## Security and privacy

- **The original prompt is never stored.** Events keep the decision, finding types with positions, reasons and the redacted prompt.
- **No AI decides.** Detection and policy are deterministic, so a decision can be explained and tested.
- **Default deny.** A finding type without a rule is blocked, and an empty request is blocked.
- **Constant-time token check** for the admin token. Keep the token and the database URL in environment variables, never in the repository.
- Public demo data is shared between visitors, so it must be treated as public.

## Limitations

- Detection is pattern-based. It finds fødselsnummer, email addresses and a fixed list of confidentiality words. **Names, addresses, phone numbers and free-text secrets are not detected.**
- It supports security and governance work. It is **not** a guarantee of GDPR compliance.
- It does not defend against prompt injection. It controls what leaves your boundary, not what the model does with it.
- Text messages only. Streaming and non-text content are rejected.
- No dashboard login and no rate limiting. The admin token protects only rule changes and the gateway.
- The hosted demo runs on free tiers: cold starts of about a minute, and the gateway needs a model that you run yourself.

## Repository layout

~~~
backend/
  cmd/server/        HTTP server (auth middleware in auth.go)
  cmd/check/         command-line check
  cmd/events/        list saved events
  cmd/rule/          change a rule
  internal/detect/   detectors and redaction
  internal/policy/   rules and decisions
  internal/store/    PostgreSQL access (the only SQL in the project)
  internal/api/      HTTP handlers and the gateway
frontend/            Next.js dashboard
scripts/demo.ps1     end-to-end demo
docker-compose.yml   local PostgreSQL
~~~

## History

NORGUARD is a rebuild of an earlier project, DataVakt, with a smaller scope and a tested core. The old code is preserved at the git tag `datavakt-v1`.

## License

See [LICENSE](LICENSE).

<div align="center">

**Zaid Kamran** · Data Technology student at the University of Stavanger

[![GitHub](https://img.shields.io/badge/GitHub-zaid--kamran-181717?style=for-the-badge&logo=github)](https://github.com/zaid-kamran)

</div>
'@

[IO.File]::WriteAllText("$PWD\README.md", $readme, [Text.UTF8Encoding]::new($false))
Get-Content .\README.md -TotalCount 3
