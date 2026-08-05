# Distributed Video Streaming Platform (HTTP/3 & GoFr Microservices)

Welcome to **StreamPulse**, an event-driven, microservice-based distributed video streaming platform built in Go.

Evolved from a custom low-level TCP/HTTP server, this repository features **5 specialized microservices**, **HTTP/3 (QUIC) transport**, **multi-bitrate HLS adaptive streaming**, **automated FFmpeg background transcoding**, **RAM manifest caching**, **telemetry analytics**, **Prometheus observability**, and a **Netflix-Style Web Application UI**.

---

## 🚀 Key Features

*   **HTTP/3 (QUIC) API Gateway (`backend/cmd/gateway/`):** Dual HTTP/3 (UDP `8443`) and HTTP (`8000`) listener with automatic `Alt-Svc: h3=":8443"` protocol advertisement and unified reverse proxy routing.
*   **Token Bucket Rate Limiter (`backend/internal/ratelimit/`):** In-memory Token Bucket middleware enforcing per-IP burst limits with $O(1)$ timestamp tracking and automatic background cleanup.
*   **Streaming REST Video Upload (`backend/cmd/upload_service/`):** `POST /api/videos/upload` handling file uploads up to 500MB directly to disk (`assets/raw/`) without RAM saturation.
*   **Background Transcoding Worker (`backend/cmd/transcoder_worker/`):** Asynchronous event-driven worker consuming `video.upload.queued` jobs and invoking FFmpeg to extract poster thumbnails (`assets/thumbnails/`) and generate 1080p, 720p, 480p HLS segments + `master.m3u8` manifests (`assets/hls/`).
*   **HLS Adaptive Streaming & Caching (`backend/cmd/stream_service/`):** Serves master/variant playlists and `.ts` media segments with **HTTP Byte-Range seeking** (`206 Partial Content`), CORS support, and low-latency in-memory/Redis TTL manifest caching (`backend/internal/cache/`).
*   **Analytics & Recommendations (`backend/cmd/analytics_service/`):** Database datastore (`backend/internal/db/`) recording user watch telemetry heartbeats (`POST /api/analytics/watch-progress`) and serving top recommended stream rankings (`GET /api/recommendations`).
*   **Prometheus Observability (`backend/internal/metrics/`):** Standard OpenMetrics / Prometheus exposition on `/metrics` scraped by Prometheus on port `:9090`.
*   **Netflix-Style Web Application UI (`frontend/`):** Dark-mode Single Page Application with hero title banner, HLS player modal, adaptive quality selector, and quick `vim.mp4` video ingestion.
*   **Centralized Test Suite (`backend/tests/`):** Comprehensive unit and integration test suites built with **Testify** (`github.com/stretchr/testify`) covering all 10 package modules with 100% test pass rates.

---

## 🏗️ Repository Layout

```text
httpfromtcp/
├── backend/                # Go Microservices & Engine
│   ├── cmd/
│   │   ├── gateway/        # 1. API Gateway & HTTP/3 Engine (:8000 / UDP :8443)
│   │   ├── upload_service/ # 2. REST Video Ingestion Service (:8081)
│   │   ├── transcoder_worker/ # 3. Background FFmpeg Worker (:8082)
│   │   ├── stream_service/ # 4. HLS Adaptive Streaming Service (:8083)
│   │   └── analytics_service/ # 5. Telemetry & Recommendation Service (:8084)
│   ├── internal/           # Shared core packages (cert, ratelimit, pubsub, storage, ffmpeg, cache, db, metrics)
│   ├── tests/              # Centralized Testify Test Suites
│   ├── config/             # TLS certificates & Prometheus config (prometheus.yml)
│   ├── Dockerfile          # Multi-stage production container build definition
│   ├── go.mod              # Go module definition
│   └── go.sum
├── frontend/               # Netflix-Style Web Application UI
│   ├── index.html          # Netflix single page application shell
│   ├── css/styles.css      # Netflix design system & glassmorphism theme
│   └── js/                 # Client API, HLS.js player controller, & App logic
├── assets/                 # Shared media assets (raw, hls, thumbnails)
├── documents/              # Architecture design docs & task checklists
├── docker-compose.yml      # Multi-container stack (Microservices + Postgres + Prometheus)
└── README.md
```

---

## 🛠️ Quick Start

### Method 1: Container Stack (Podman / Docker Compose)
To launch all 5 microservices + PostgreSQL + Prometheus simultaneously:
```bash
podman compose up --build
```
*(Or `docker-compose up --build`)*

Access the **Netflix Web UI** in your browser at:
👉 **`http://localhost:8000/`**

Access the **Prometheus Observability UI** at:
👉 **`http://localhost:9090/`**

### Method 2: Running Backend Microservices Locally
Start each microservice in separate terminal windows from the `backend/` directory:
```bash
cd backend

# 1. API Gateway (Port 8000 & 8443)
go run cmd/gateway/main.go

# 2. Upload Service (Port 8081)
go run cmd/upload_service/main.go

# 3. Transcoder Worker (Port 8082)
go run cmd/transcoder_worker/main.go

# 4. Streaming Service (Port 8083)
go run cmd/stream_service/main.go

# 5. Analytics Service (Port 8084)
go run cmd/analytics_service/main.go
```

---

## 🧪 Testing & Verification

### 1. Automated Unit & Integration Tests
Execute the full Go test suite across all 10 package modules:
```bash
cd backend && go test -count=1 ./tests/...
```

### 2. End-to-End `curl` Container Health Check
Once your containers are running, execute the automated `curl` health check test script:
```bash
bash backend/tests/e2e_healthcheck.sh
```
