```markdown
<div align="center">

# 🛡️ NORGUARD

### Multi-message AI gateway and policy enforcement with deterministic detection

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/Neon_Postgres-4169E1?style=for-the-badge&logo=postgresql&logoColor=white)
![Render](https://img.shields.io/badge/Render-46E3B7?style=for-the-badge&logo=render&logoColor=black)
![Next.js](https://img.shields.io/badge/Next.js-000000?style=for-the-badge&logo=nextdotjs&logoColor=white)

</div>

<br/>

A client sends multi-message prompts (`system`, `assistant`, `user`) through NORGUARD. **Go scans the messages and applies policy rules before anything is allowed or forwarded.** When `NORGUARD_ADMIN_TOKEN` is configured, rule updates and gateway inference require bearer authentication.

> A gateway should enforce policy and boundaries explicitly rather than relying on prompt instructions alone.

## Who is it for

Teams adopting AI assistants around **sensitive records and internal workflows** need a predictable inspection boundary and an audit trail of what was allowed, warned, or blocked.

| Who | Example | What they get |
|---|---|---|
| Security & compliance | Reviewing prompts touching Norwegian identifiers (`fødselsnummer`) | Deterministic checks and logged decisions |
| Platform engineers | Wrapping an OpenAI-compatible `/v1` chat flow | Multi-message scanning, 1 MiB body limits, upstream passthrough |
| Operators | Managing policy actions (`allow`, `warn`, `block`) | Bearer-protected mutations (`NORGUARD_ADMIN_TOKEN`) |
| Reviewers | Inspecting recent activity | Dashboard, Security, Policies, and Incidents views |

> NORGUARD is a rebuild of Datavakt merged into `main` (`fc7d1b1` / `211a873`). Treat production secrets and admin tokens carefully before exposing endpoints publicly.

## How it works

1. A client calls the Go API or `/v1` gateway with multi-message input (`system`, `assistant`, `user`).
2. Request size is bounded (1 MiB body limit) and protected routes check `NORGUARD_ADMIN_TOKEN` when set.
3. Detectors inspect the messages and policy rules determine the enforcement outcome.
4. Events and policy state persist in PostgreSQL (`sslmode=require`), and optional `/v1` calls forward upstream when configured.

```mermaid
flowchart LR
    U[👤 Browser / Client] --> FE[Next.js UI<br/>Vercel]
    U --> API
    subgraph API[⚙️ Go Backend :10000 / Render]
        direction TB
        A[Auth & 1 MiB limit<br/>NORGUARD_ADMIN_TOKEN]
        D[Multi-message scan<br/>system · assistant · user]
    end
    API --> DB[(🐘 Neon Postgres<br/>sslmode=require)]
    API --> UP[🧠 Upstream /v1<br/>optional]

```

## What is verified

| Check | Status |
| --- | --- |
| Go unit & store tests (`DATABASE_URL` set) | Passing with zero skips |
| `scripts/demo.ps1` | Passing across all 9 sections |
| DB privacy check (`fødselsnummer`) | `0` matching test records |
| Unauthenticated `PUT /api/policies` (with token set) | `401` |

## Architecture & layout

| Area | Path | Role |
| --- | --- | --- |
| Backend entrypoints | `backend/cmd/server`, `backend/cmd/check`, `backend/cmd/events`, `backend/cmd/rule` | HTTP server (`./server`) and CLI utilities |
| Core packages | `backend/internal/api`, `detect`, `policy`, `store` | Gateway, scanning, policy rules, Postgres store |
| Frontend | `frontend/` | Next.js dashboard (`Dashboard`, `Security`, `Policies`, `Incidents`) |
| Demo script | `scripts/demo.ps1` | End-to-end local verification flow |

## Endpoints

| Method | Path | Notes |
| --- | --- | --- |
| `GET` | `/health` | Service health check |
| `GET` | `/api/policies` | Read policy rules |
| `PUT` | `/api/policies` | Update policy rule (protected when `NORGUARD_ADMIN_TOKEN` is set) |
| `GET` | `/api/stats` | Aggregated dashboard stats |
| `GET` | `/api/events` | Recent gateway/scan events |
| `POST` | `/v1/chat/completions` | Multi-message scan + upstream passthrough (requires upstream config; returns `502` when offline) |

## Deployment (Neon → Render → Vercel)

1. **Neon:** Provision Postgres and copy the connection string with `?sslmode=require`. Keep `.env` untracked.
2. **Render (`datavakt.onrender.com`):** Set Root Directory to `backend`, Build Command to `go build -o server ./cmd/server`, Start Command to `./server`, and configure `DATABASE_URL` + `NORGUARD_ADMIN_TOKEN` (plus optional upstream settings).
3. **Vercel (`norguard.vercel.app`):** Set Root Directory to `frontend`, set `NEXT_PUBLIC_API_URL=https://datavakt.onrender.com` (no trailing slash) for Production, and redeploy with the build cache cleared.

## Quick start (local)

**Needs:** Go, PostgreSQL (`DATABASE_URL` with `sslmode=require`), Node.js.

```powershell
cd C:\Users\zaidk\Projects\datavakt\backend
go test ./...

go run ./cmd/server

```

```powershell
cd C:\Users\zaidk\Projects\datavakt\frontend
$env:NEXT_PUBLIC_API_URL = "http://localhost:8081"
npm install
npm run dev

```

## Limitations & current status

* **Stale frontend bundles:** If `/dashboard` logs `ERR_CONNECTION_REFUSED` to `localhost:8081`, confirm `NEXT_PUBLIC_API_URL` is set on the target Vercel project and trigger a cache-cleared redeploy.
* **Free-tier cold starts:** Render free instances can take ~50–60 seconds to wake after inactivity.
* **Upstream dependency:** `/v1` forwarding depends on reachable upstream configuration and returns `502` when offline.
* **Auth posture:** Always set `NORGUARD_ADMIN_TOKEN` in hosted environments so rule mutations are not open.

**Zaid Kamran** · Data Technology student at the University of Stavanger
