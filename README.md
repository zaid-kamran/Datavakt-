<div align="center">

<img src="https://capsule-render.vercel.app/api?type=waving&color=0:0ea5e9,100:6366f1&height=200&section=header&text=DataVakt&fontSize=70&fontColor=ffffff&fontAlignY=38&desc=Norwegian%20Data%20Quality%20%26%20API%20Monitoring%20Platform&descAlignY=60&descSize=18" alt="DataVakt banner"/>

<a href="https://github.com/zaid-kamran/Datavakt-">
  <img src="https://readme-typing-svg.demolab.com?font=Fira+Code&weight=600&size=22&pause=1200&color=6366F1&center=true&vCenter=true&width=700&lines=An+API+can+be+online+and+still+be+broken.;DataVakt+detects+the+difference.;Monitor+status.+Validate+data.+Catch+silent+failures." alt="Typing animation"/>
</a>

<br/>

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Next.js](https://img.shields.io/badge/Next.js-000000?style=for-the-badge&logo=nextdotjs&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-4169E1?style=for-the-badge&logo=postgresql&logoColor=white)
![Ollama](https://img.shields.io/badge/Ollama-000000?style=for-the-badge&logo=ollama&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-2496ED?style=for-the-badge&logo=docker&logoColor=white)
![Vercel](https://img.shields.io/badge/Vercel-000000?style=for-the-badge&logo=vercel&logoColor=white)
![Render](https://img.shields.io/badge/Render-46E3B7?style=for-the-badge&logo=render&logoColor=black)

![Status](https://img.shields.io/badge/status-active-success?style=flat-square)
![Made in Norway](https://img.shields.io/badge/made%20in-Norway%20🇳🇴-ef4444?style=flat-square)
![Last commit](https://img.shields.io/github/last-commit/zaid-kamran/Datavakt-?style=flat-square&color=6366f1)
![Stars](https://img.shields.io/github/stars/zaid-kamran/Datavakt-?style=flat-square&color=eab308)

[**🌐 Live Demo**](https://datavakt-zbip.vercel.app) &nbsp;•&nbsp; [**🚀 Quick Start**](#-quick-start) &nbsp;•&nbsp; [**🔌 API**](#-rest-api) &nbsp;•&nbsp; [**🗺️ Roadmap**](#%EF%B8%8F-roadmap)

</div>

<br/>

## 🎯 Why DataVakt?

> [!IMPORTANT]
> **Uptime ≠ working.** An API can answer `200 OK` while the data inside is wrong, missing or outdated.

| | Traditional uptime monitor | 🛡️ **DataVakt** |
|---|:---:|:---:|
| Is the server responding? | ✅ | ✅ |
| Measures response time | ✅ | ✅ |
| Detects a **missing JSON field** | ❌ | ✅ |
| Detects a **field type change** | ❌ | ✅ |
| **AI root-cause analysis** | ❌ | ✅ |
| Tracks incidents and recovery | ⚠️ | ✅ |

**Example of a silent failure:**

```diff
  GET /api/products/1   →   200 OK
  {
    "id": 1,
-   "price": 99,
+   "price": "99",          ← type changed, your app now breaks
-   "stock": 14             ← field disappeared
  }
```

DataVakt catches this. A normal uptime monitor shows **all green**.

<br/>

## ✨ Features

| | Feature | What it does |
|:---:|---|---|
| 📡 | **Automated Monitoring** | Periodically checks every configured endpoint |
| 🧬 | **Schema Change Detection** | Finds missing fields and type changes in JSON |
| 🚨 | **Incident Management** | Tracks failures and records recovery |
| 🤖 | **Local AI Investigator** | Analyzes incidents with an open-source LLM (Ollama), running fully on your own machine |
| ⚡ | **Response Time Tracking** | Measures latency and stores performance history |
| 📈 | **Monitoring History** | Makes reliability trends easy to investigate |
| 🖥️ | **Dashboard** | One place to see monitored APIs and incidents |

> [!NOTE]
> The AI Investigator runs **locally only**. On the live demo it is disabled and the dashboard shows a message instead. To try it, follow the [Quick Start](#-quick-start).

<br/>

## 🏗️ Hybrid Architecture (Cloud + Local AI)

The cloud handles 24/7 monitoring and data storage. AI inference runs locally, which keeps hosting costs at zero and keeps your data private.

```mermaid
flowchart TD
    A[🌍 External APIs] --> B[⚙️ Go Monitoring Engine]
    B --> C[✅ Validation]
    C --> D[🔎 Failure and Schema Detection]
    D --> E[(🗄️ PostgreSQL / Neon)]

    F[👤 User] --> G[🖥️ Next.js Dashboard / Vercel]
    G <-->|REST API| H[🔌 Go Backend / Render]
    H <--> E

    G -.->|Local only| I[🧠 Ollama / Qwen 2.5]
    I -.->|AI report| G
```

<table>
<tr>
<td align="center" width="16%"><b>1</b><br/>📥<br/><b>Collect</b><br/><sub>Send requests to APIs</sub></td>
<td align="center" width="16%"><b>2</b><br/>⏱️<br/><b>Measure</b><br/><sub>Status and latency</sub></td>
<td align="center" width="16%"><b>3</b><br/>✅<br/><b>Validate</b><br/><sub>Check JSON structure</sub></td>
<td align="center" width="16%"><b>4</b><br/>🔎<br/><b>Detect</b><br/><sub>Failures and changes</sub></td>
<td align="center" width="16%"><b>5</b><br/>💾<br/><b>Store</b><br/><sub>Save to PostgreSQL</sub></td>
<td align="center" width="16%"><b>6</b><br/>🤖<br/><b>Investigate</b><br/><sub>Local AI analysis</sub></td>
</tr>
</table>

<br/>

## 🧰 Tech Stack

| Layer | Technology | Hosted on | Responsibility |
|---|---|---|---|
| 🎨 **Frontend** | ![Next.js](https://img.shields.io/badge/Next.js-000?style=flat-square&logo=nextdotjs) | **Vercel** | Dashboard and user interface |
| ⚙️ **Backend** | ![Go](https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white) | **Render** | REST API and monitoring logic |
| 🗄️ **Database** | ![PostgreSQL](https://img.shields.io/badge/PostgreSQL-4169E1?style=flat-square&logo=postgresql&logoColor=white) | **Neon** | History and incident storage |
| 🧠 **AI** | ![Ollama](https://img.shields.io/badge/Ollama-000?style=flat-square&logo=ollama) | **Local** | Incident investigation (Qwen 2.5) |
| 🐳 **Containers** | ![Docker](https://img.shields.io/badge/Docker-2496ED?style=flat-square&logo=docker&logoColor=white) | **Local** | Consistent development environment |
| 🌿 **Version control** | ![Git](https://img.shields.io/badge/Git-F05032?style=flat-square&logo=git&logoColor=white) | **GitHub** | Source control and deployment |

<br/>

## 🚀 Quick Start

> [!TIP]
> **Prerequisites:** Go · Node.js · Docker Desktop · Git · [Ollama](https://ollama.com/) *(only for the AI feature)*

### 1️⃣ Clone

```bash
git clone https://github.com/zaid-kamran/Datavakt-.git
cd Datavakt-
```

### 2️⃣ Start the database

```bash
docker compose up -d
docker compose ps
```

### 3️⃣ Configure environment

Create a `.env` file in the project root:

```env
DATABASE_URL=postgres://datavakt:datavakt_dev_password@localhost:5432/datavakt
PORT=8080
```

> [!WARNING]
> These are local development credentials only. Never commit `.env` and never reuse this password in production.

### 4️⃣ Run the backend

```bash
go mod tidy
go run main.go
```

### 5️⃣ Run the frontend *(second terminal)*

```bash
cd frontend
npm install
npm run dev
```

### 6️⃣ Start the local AI *(optional)*

```bash
ollama run qwen2.5:1.5b
```

### 7️⃣ Open the app

| Service | URL |
|---|---|
| 🖥️ Frontend | http://localhost:3000 |
| 🔌 Backend API | http://localhost:8080/api/sources |

<br/>

## 🔌 REST API

| Method | Endpoint | Description |
|:---:|---|---|
| ![GET](https://img.shields.io/badge/GET-22c55e?style=flat-square) | `/api/sources` | List monitored APIs |
| ![POST](https://img.shields.io/badge/POST-3b82f6?style=flat-square) | `/api/sources` | Register a new API |
| ![GET](https://img.shields.io/badge/GET-22c55e?style=flat-square) | `/api/incidents` | Retrieve incident history |
| ![GET](https://img.shields.io/badge/GET-22c55e?style=flat-square) | `/api/history` | Retrieve monitoring history |
| ![GET](https://img.shields.io/badge/GET-22c55e?style=flat-square) | `/api/investigate?id={id}` | Run local AI root-cause analysis |

<details>
<summary><b>📘 Example: Register an API</b></summary>

```bash
curl -X POST http://localhost:8080/api/sources \
  -H "Content-Type: application/json" \
  -d '{"name": "GitHub API", "url": "https://api.github.com"}'
```

</details>

<br/>

## ☁️ Production Engineering

> [!NOTE]
> Running in the cloud is very different from `localhost`. These are the real-world problems DataVakt is built around.

<details>
<summary><b>🔌 Dynamic port binding</b></summary>

Cloud platforms assign the port at runtime, so the server reads `PORT` and listens on `0.0.0.0`:

```go
port := os.Getenv("PORT")
if port == "" {
    port = "8080"
}

addr := "0.0.0.0:" + port
log.Fatal(http.ListenAndServe(addr, nil))
```

</details>

<details>
<summary><b>❄️ Cold starts and retries</b></summary>

Free hosting on Render suspends inactive services, so the first request can be slow or fail. The frontend handles this with request timeouts, retry logic and clear loading states.

</details>

<details>
<summary><b>🧠 Hybrid AI routing</b></summary>

The Next.js frontend checks `window.location.hostname` to see whether it runs locally or in the cloud. Locally, AI requests go to the Go backend and Ollama. In the cloud, the dashboard tells the user that AI analysis is a local-only feature.

</details>

<br/>

## 📸 Screenshots

<!-- Upload a screenshot to a docs/ folder in the repo, then replace this comment with: ![Dashboard](docs/dashboard.png) -->

<img width="1487" height="915" alt="image" src="https://github.com/user-attachments/assets/25e9aa9b-999c-4fb4-b446-f144e86ca938" />


<br/>

## 🗺️ Roadmap

- [ ] 🔑 User authentication and private dashboards
- [ ] 💬 Slack and Discord incident notifications
- [ ] 🤖 Cloud-hosted AI option
- [ ] ⏰ Configurable monitoring intervals
- [ ] 🕓 JSON schema version history
- [ ] 📄 Exportable monitoring reports
- [ ] 🔄 Automated testing and CI/CD

<br/>

<div align="center">

## 👨‍💻 Author

**Zaid Kamran**

[![GitHub](https://img.shields.io/badge/GitHub-zaid--kamran-181717?style=for-the-badge&logo=github)](https://github.com/zaid-kamran)

*Built as a deep dive into backend engineering, Go concurrency, REST APIs, PostgreSQL, local AI inference and cloud deployment.*

<br/>

⭐ **If you like this project, give it a star!** ⭐

</div>
