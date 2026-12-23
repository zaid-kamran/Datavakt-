# NORGUARD

A small security layer that checks an AI request before it reaches an AI model.

Employee writes a prompt → NORGUARD checks it → **ALLOW / WARN / BLOCK** → decision is saved → dashboard shows why.

Example: `"My customer's fødselsnummer is 01019010046. Can you analyse this customer?"`
NORGUARD finds the ID number, the rule says block, and the prompt never reaches the model.
What gets saved is the redacted version, `[FODSELSNUMMER]`, never the real number.

---

## What it does

- Detects **fødselsnummer** using the real rules (a valid date and two modulus-11 control digits), not just "11 digits".
- Detects **email addresses** and **confidentiality markers** ("konfidensielt", "fortrolig", etc.).
- Decides **allow / warn / block** from a rule table stored in PostgreSQL. Worst action wins.
- **Redacts** every finding before storage and before forwarding to a model.
- Exposes an **OpenAI-compatible gateway** (`POST /v1/chat/completions`) that blocks prompts before they reach Ollama and forwards allowed ones with sensitive values replaced.
- Shows a **dashboard** (Dashboard, Security, Policies, Incidents).

## What it does not do

This is a security tool, so the limits matter:

- It finds **known patterns only**. Names, addresses and free-text secrets are not detected.
- It supports security work. **It does not guarantee GDPR compliance.**
- It does **not defend against prompt injection**. That was FjordGuard's topic.
- It is a **local first** prototype. No authentication, no multi-tenant isolation.

---

## Design decisions (the "why")

| Decision | Why |
|---|---|
| Detection is plain Go code with no AI | Predictable and testable. You can prove why a request was blocked. |
| Fødselsnummer uses the real validation rules | Any 11-digit number would cause false alarms. |
| Rules are data (a table), not code | An administrator can change `email: warn` to `block` without a developer. |
| Worst action wins | If one thing says block and another says warn, the result is block. |
| No rule for a finding type means block | Default deny. If you forget a rule, the safe thing happens. |
| We never store the original prompt | A security tool that stores fødselsnummer becomes the leak. |
| Findings store type and position, never the value | Same reason. |
| Redaction applies to the model, not just storage | Even allowed prompts reach the model with `[EMAIL]`, not the address. |
| UTF-8 is validated before JSON decoding | Stage 5: invalid bytes must not become mojibake that slips past detection. |

---

## The request path

1. The frontend (or an app) sends the prompt to Go.
2. Go receives it.
3. `detect.Scan` finds sensitive data.
4. `policy.Evaluate` makes the decision using rules from PostgreSQL.
5. If the decision is `block`, nothing is forwarded.
6. Go saves the redacted event in PostgreSQL.
7. The frontend shows the decision and the reasons.

For the gateway path (`POST /v1/chat/completions`), steps 5–7 change slightly: on `allow`/`warn` the redacted prompt is forwarded to Ollama, and the model's answer is passed back; on `block` the server returns `403` with the reasons and never calls the model.

---

## Layout
datavakt/
├── backend/ Go: detect, policy, store, api, gateway, cmd/*
│ ├── cmd/check/ CLI: check one prompt
│ ├── cmd/events/ CLI: list saved events and counts
│ ├── cmd/rule/ CLI: change a rule
│ ├── cmd/server/ The HTTP API + gateway
│ └── internal/
│ ├── detect/ Finds sensitive data (fødselsnummer, email, markers)
│ ├── policy/ Turns findings into allow/warn/block
│ ├── store/ The only code that talks to PostgreSQL
│ └── api/ HTTP handlers and the Ollama gateway
├── frontend/ Next.js dashboard
│ └── app/ Dashboard, Security, Policies, Incidents
├── docker-compose.yml PostgreSQL 17 on port 5435
└── scripts/demo.ps1 End-to-end demo in one command

text

---

## Run it locally

Requirements: Go 1.22+, Node 20+, Docker Desktop, Ollama (for the gateway).

**1. Database**

```powershell
docker compose up -d
docker compose ps          # wait for norguard-db to be (healthy)
2. Backend API

powershell
cd backend
go mod tidy
$env:DATABASE_URL = "postgres://norguard:norguard_dev@localhost:5435/norguard?sslmode=disable"
$env:NORGUARD_ADDR = ":8081"
$env:OLLAMA_URL = "http://localhost:11434"
$env:OLLAMA_MODEL = "qwen2.5:1.5b"
go run ./cmd/server
Port 8081 is used because the old datavakt-backend container holds 8080. Change NORGUARD_ADDR if you like.

3. Frontend

In a second terminal:

powershell
cd frontend
npm install
npm run dev
Open http://localhost:3000. The dashboard calls the API at the URL in frontend/.env.local:

text
NEXT_PUBLIC_API_URL=http://localhost:8081
Tests
powershell
cd backend
$env:DATABASE_URL = "postgres://norguard:norguard_dev@localhost:5435/norguard?sslmode=disable"
go test ./...
The store and API tests create a temporary schema and drop it afterwards, so they never touch real data. Without DATABASE_URL they skip cleanly.

API
Method    Path    Does
GET    /health    Is the server and database up? (503 if the database is down)
POST    /api/check    Takes {prompt}, returns decision, reasons and redacted prompt, saves the event
GET    /api/events    Lists events. ?filter=incidents (or allow, warn, block), ?limit=N
GET    /api/stats    Counts: total, allowed, warned, blocked
GET    /api/policies    Reads the rules
PUT    /api/policies    Changes one rule: {"finding_type":"email","action":"block"}
POST    /v1/chat/completions    OpenAI-compatible gateway to Ollama. Blocked prompts get 403 with reasons
Error behaviour
Bad JSON, unknown fields, trailing data, invalid UTF-8, bodies over 100 KB → 400 with {"error":"..."}.

Database down → /health returns 503, the other endpoints return 500 with a clear message. The server stays up and reconnects when the database returns.

Model down → the gateway returns 502 with the reason.

Demo in five minutes
Run the one-command demo from the repository root (the database and Ollama must be running):

powershell
.\scripts\demo.ps1
Or do it by hand:

Security page (http://localhost:3000/security): paste the fødselsnummer prompt → BLOCK with two reasons and [FODSELSNUMMER].

Policies page: change email from warn to block, go back to Security and check Write to kari@example.no → now BLOCK. Set it back to warn.

Incidents page: see only warned and blocked events, with reasons.

Gateway: POST /v1/chat/completions with the fødselsnummer prompt → 403, the model is never called. With an email-only prompt → 200 and the model's answer shows [EMAIL].

Proof: docker exec -it norguard-db psql -U norguard -d norguard -c "SELECT COUNT(*) FROM events WHERE redacted_prompt LIKE '%01019010046%';" → 0.

Deployment (future)
The code is local first, but it is deployment-ready in shape:

Backend: Render / Fly / a small VM. It needs DATABASE_URL, NORGUARD_ADDR (or PORT), OLLAMA_URL, OLLAMA_MODEL.

Database: Render PostgreSQL or similar. Run the same schema (it is created automatically on startup).

Frontend: Vercel. Set NEXT_PUBLIC_API_URL to the deployed backend URL.

Nothing in the code is hardcoded to localhost; all URLs come from environment variables.

Credits and context
NORGUARD is a rebuild of the DataVakt prototype. FjordGuard, a separate earlier project, covered prompt injection — NORGUARD deliberately does not.

## Demo Notes & Disclosures
- Demo data is shared. Never paste real personal data.
- Read-only online policies (PUT /api/policies and POST /v1/chat/completions require NORGUARD_ADMIN_TOKEN).
- First load takes about a minute on free hosting tiers.
- The model runs on the author's machine, so gateway answers only work while it is online.

## Known Limitations
- No rate limiting.
- No dashboard login.
