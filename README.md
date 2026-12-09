

🛡️ DataVakt

Norwegian Data Quality & API Monitoring Platform

An API can be online and still be broken. DataVakt detects the difference.

DataVakt is a full-stack API monitoring and data-quality platform built to identify reliability problems and silent failures in external APIs.

Traditional uptime monitoring checks whether an endpoint responds. DataVakt aims to go further by examining the data returned by an endpoint.

For example, an API might return HTTP 200 OK while an important JSON field has disappeared, changed type, or stopped receiving updated information. These problems can break applications without causing an obvious server outage.

DataVakt is designed to detect and track these issues.

✨ Core Features

Automated API Monitoring — Periodically checks configured endpoints.

Schema Change Detection — Identifies unexpected changes to JSON response structures.

Incident Management — Tracks monitoring failures and recovery.

Response Time Tracking — Measures endpoint latency and records historical performance.

Monitoring History — Stores results to make changes and reliability trends easier to investigate.

Dashboard — Provides a central interface for viewing monitored APIs and incidents.

The exact availability of each feature depends on the current deployed version.

🏗️ System Architecture

DataVakt separates the user interface, monitoring logic, and data storage into distinct components.

flowchart TD
    A[External APIs] --> B[Go Monitoring Engine]
    B --> C[Response Validation]
    C --> D[Failure and Schema Detection]
    D --> E[(PostgreSQL Database)]
    F[User Browser] --> G[Next.js Dashboard]
    G --> H[Go REST API]
    H --> E
    E --> H
    H --> G

How the system works

Collect: The Go monitoring engine sends HTTP requests to configured external APIs.

Measure: It records response status, latency, and relevant response information.

Validate: The response is checked for expected JSON structure and data.

Detect: Unexpected failures or changes can be identified.

Store: Monitoring results and incidents are saved in PostgreSQL.

Display: The Next.js dashboard retrieves the information through the Go REST API.

☁️ Cloud Infrastructure

Component

Technology

Responsibility

Frontend

Next.js / Vercel

Dashboard and user interface

Backend

Go / Render

REST API and monitoring logic

Database

PostgreSQL / Neon

Monitoring history and incident storage

Containerization

Docker

Consistent local development environment

Version control

Git / GitHub

Source control and deployment workflow

Deployment providers and architecture should reflect the services currently configured in the project.

⚙️ Engineering & DevOps

A major part of DataVakt is understanding how an application behaves outside a local development environment.

The following are important deployment concerns addressed or to be verified in the deployed implementation.

1. Dynamic Port Binding

Cloud hosting platforms can assign ports dynamically.

The Go server should read the assigned PORT environment variable and listen on 0.0.0.0, rather than assuming that port 8080 is always available.

Example:

port := os.Getenv("PORT")
if port == "" {
    port = "8080"
}

addr := "0.0.0.0:" + port

log.Fatal(http.ListenAndServe(addr, router))

2. Cold Starts and Retry Handling

Free hosting environments may suspend inactive services.

This means the first request after inactivity can take longer than normal or fail temporarily.

A robust frontend should handle this through:

Request timeouts.

Retry logic.

Exponential backoff.

Clear loading and error states.

3. Cross-Origin Resource Sharing

When the frontend and backend use different domains, browser requests are subject to CORS restrictions.

The Go backend must explicitly allow the intended frontend origin and required HTTP methods and headers.

4. Environment Configuration

Secrets and service URLs should be configured through environment variables rather than hardcoded into source code.

Example:

DATABASE_URL=your_database_connection_string
PORT=8080

Never commit real credentials or production secrets to GitHub.

🔌 REST API

The backend exposes HTTP endpoints for the frontend and other clients.

Method

Endpoint

Purpose

GET

/health

Check backend availability

GET

/api/sources

Retrieve monitored APIs

POST

/api/sources

Register an API

GET

/api/incidents

Retrieve incident history

GET

/api/history

Retrieve monitoring history

Verify the implemented routes before treating this table as the definitive API specification.

Example: Health Check

Request

GET /health

Example response

{
  "status": "DataVakt API is running"
}

Example: Register an API

Request

POST /api/sources
Content-Type: application/json

Example request body

{
  "name": "GitHub API",
  "url": "https://api.github.com"
}

The actual response format, validation rules, and status codes should be documented once confirmed in the backend implementation.

💻 Running Locally

Prerequisites

Go

Node.js

Docker Desktop

Git

1. Clone the repository

git clone https://github.com/zaid-kamran/Datavakt-.git
cd Datavakt-

2. Start PostgreSQL

docker compose up -d

Check that the database container is running:

docker compose ps

3. Configure environment variables

Create the required .env file using the project's environment configuration.

Example local database URL:

DATABASE_URL=postgres://datavakt:datavakt_dev_password@localhost:5432/datavakt

Do not use local development credentials in production.

4. Start the Go backend

cd backend
go mod tidy
go run ./cmd/api

Use the actual entry-point path in the repository if it differs.

5. Start the frontend

Open a second terminal:

cd frontend
npm install
npm run dev

6. Open the application

Visit:

Frontend: http://localhost:3000

Backend health check: http://localhost:8080/health

The backend address may differ depending on your configuration.

🧪 Testing

Testing is important because monitoring software must be able to distinguish between a healthy API and one that is returning incorrect data.

Useful test cases include:

Scenario

Expected behaviour

API returns HTTP 200

Successful response is recorded

API returns HTTP 500

Request failure is recorded

API times out

Timeout is detected

JSON field disappears

Schema difference is detected

JSON field changes type

Validation identifies the change

API recovers

Recovery is recorded

Run Go tests:

cd backend
go test ./...

📸 Screenshots

Add screenshots of the actual deployed dashboard here.

Recommended screenshots:

Main dashboard showing API health.

API details and response history.

Incident list showing a detected failure.

Schema change detection example.

🗺️ Roadmap

User authentication and private monitoring dashboards.

Slack and Discord incident notifications.

Advanced anomaly detection.

Configurable monitoring intervals.

JSON schema version history.

Exportable monitoring reports.

Desktop application using Tauri.

Improved automated testing and CI/CD.

👨‍💻 Author

Zaid Kamran

GitHub: @zaid-kamran

Built as a practical deep dive into backend engineering, Go concurrency, REST APIs, PostgreSQL, data validation, cloud deployment, and full-stack application development.

Repository: https://github.com/zaid-kamran/Datavakt-
