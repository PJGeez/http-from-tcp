# Distributed Video Streaming Platform (HTTP/3 & GoFr Microservices)

Welcome to **StreamPulse**, an event-driven, microservice-based distributed video streaming platform built in Go.

Evolved from a custom low-level TCP/HTTP server, this repository features **5 specialized microservices**, **HTTP/3 (QUIC) transport**, **multi-bitrate HLS adaptive streaming**, **automated FFmpeg background transcoding**, **RAM manifest caching**, **telemetry analytics**, and an interactive **HTML5 HLS Video Player Web Dashboard**.

---

## 🚀 Key Features

*   **HTTP/3 (QUIC) API Gateway (`cmd/gateway/`):** Dual HTTP/3 (UDP `8443`) and HTTP (`8000`) listener with automatic `Alt-Svc: h3=":8443"` protocol advertisement.
*   **Token Bucket Rate Limiter (`internal/ratelimit/`):** In-memory Token Bucket middleware enforcing per-IP burst limits with $O(1)$ timestamp tracking and automatic background cleanup.
*   **Streaming REST Video Upload (`cmd/upload_service/`):** `POST /api/videos/upload` handling file uploads up to 500MB directly to disk (`assets/raw/`) without RAM saturation.
*   **Background Transcoding Worker (`cmd/transcoder_worker/`):** Asynchronous event-driven worker consuming `video.upload.queued` jobs and invoking FFmpeg to extract poster thumbnails (`assets/thumbnails/`) and generate 1080p, 720p, 480p HLS segments + `master.m3u8` manifests (`assets/hls/`).
*   **HLS Adaptive Streaming & Caching (`cmd/stream_service/`):** Serves master/variant playlists and `.ts` media segments with **HTTP Byte-Range seeking** (`206 Partial Content`), CORS support, and low-latency in-memory/Redis TTL manifest caching (`internal/cache/`).
*   **Analytics & Recommendations (`cmd/analytics_service/`):** Database datastore (`internal/db/`) recording user watch telemetry heartbeats (`POST /api/analytics/watch-progress`) and serving top recommended stream rankings (`GET /api/recommendations`).
*   **Interactive HLS Web Player Dashboard (`cmd/gateway/static/index.html`):** Dark-mode HTML5 video player with adaptive quality selection, connection protocol telemetry, and rate-limit monitoring.
*   **Centralized Test Suite (`tests/`):** Comprehensive unit and integration test suites built with **Testify** (`github.com/stretchr/testify`) covering all 10 package modules with 100% test pass rates.

---

## 🏗️ Platform Architecture

```mermaid
graph TD
    Client[Client / HLS Web Player UI] -->|HTTP/3 QUIC / TLS 1.3| Gateway[1. API Gateway - cmd/gateway :8000 / :8443]
    
    Gateway -->|Rate Limiting & Auth| Router{GoFr Microservice Router}
    
    Router -->|POST /api/videos/upload| UploadSvc[2. Upload Service - cmd/upload_service :8081]
    UploadSvc -->|Save Raw MP4| RawStorage[(assets/raw/)]
    UploadSvc -->|Publish video.upload.queued| EventBus{Event Bus / PubSub}
    
    EventBus -->|Consume Ingestion Job| Worker[3. Transcoder Worker - cmd/transcoder_worker :8082]
    Worker -->|Subprocess Transcode| FFmpeg[FFmpeg Engine]
    FFmpeg -->|HLS Manifests & .ts Chunks| StreamStorage[(assets/hls/ & assets/thumbnails/)]
    Worker -->|Publish video.transcoded.success| EventBus
    
    Router -->|GET /stream/...| StreamSvc[4. Streaming Service - cmd/stream_service :8083]
    StreamSvc -->|Cached Playlists| Cache[(RAM / Redis Cache)]
    Cache -->|Cache Miss| StreamStorage
    
    Router -->|POST /api/analytics/watch-progress| AnalyticsSvc[5. Analytics Service - cmd/analytics_service :8084]
    AnalyticsSvc -->|Store Telemetry & Query Recs| DB[(Database Store)]
```

---

## 🔗 Comprehensive API Endpoints Reference

### 1. API Gateway & HLS Web Player (`http://localhost:8000` / `UDP 8443`)
* **`GET /`** — Interactive HTML5 HLS Video Player Web Dashboard.
* **`GET /api/gateway/health`** — Gateway health check & protocol metadata.
  ```bash
  curl -i http://localhost:8000/api/gateway/health
  ```

### 2. Video Upload Service (`http://localhost:8081`)
* **`POST /api/videos/upload`** — Ingest `multipart/form-data` MP4 video stream directly to disk and emit `video.upload.queued` event.
  ```bash
  curl -i -X POST -F "file=@sample.mp4" http://localhost:8081/api/videos/upload
  ```
* **`GET /health`** — Upload service health check.

### 3. Transcoder Worker (`http://localhost:8082`)
* **`GET /health`** — Transcoder worker health check.
  ```bash
  curl -i http://localhost:8082/health
  ```

### 4. HLS Adaptive Streaming Service (`http://localhost:8083`)
* **`GET /stream/{id}/master.m3u8`** — Serves HLS master playlist.
  ```bash
  curl -i http://localhost:8083/stream/sample_demo/master.m3u8
  ```
* **`GET /stream/{id}/{res}/index.m3u8`** — Serves variant playlist (`1080p`, `720p`, `480p`).
  ```bash
  curl -i http://localhost:8083/stream/sample_demo/1080p/index.m3u8
  ```
* **`GET /stream/{id}/{res}/{segment}`** — Serves `.ts` video chunk with **HTTP Range byte seeking**.
  ```bash
  curl -i -H "Range: bytes=0-1024" http://localhost:8083/stream/sample_demo/1080p/segment_000.ts
  ```
* **`GET /health`** — Streaming service health check.

### 5. Analytics & Recommendations Service (`http://localhost:8084`)
* **`POST /api/analytics/watch-progress`** — Ingests client watch telemetry heartbeat.
  ```bash
  curl -i -X POST -H "Content-Type: application/json" \
    -d '{"video_id":"sample_demo","user_id":"user_123","watch_time_seconds":120.5,"duration_seconds":300.0}' \
    http://localhost:8084/api/analytics/watch-progress
  ```
* **`GET /api/recommendations`** — Queries top ranked video recommendations based on views and engagement score.
  ```bash
  curl -i http://localhost:8084/api/recommendations
  ```
* **`GET /api/videos`** — Queries catalog of indexed video assets.
* **`GET /health`** — Analytics service health check.

---

## 🛠️ Quick Start

### Method 1: Container Stack (Podman / Docker Compose)
To launch all 5 microservices + PostgreSQL simultaneously:
```bash
podman compose up --build
```
*(Or `docker-compose up --build`)*

### Method 2: Running Microservices Locally
Start each microservice in separate terminal windows:
```bash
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

Access the HLS Web Player Dashboard in your browser at:
👉 **`http://localhost:8000/`**

---

## 🧪 Testing & Verification

### 1. Automated Unit & Integration Tests
Execute the full Go test suite across all 10 package modules:
```bash
go test -count=1 ./tests/...
```

### 2. End-to-End `curl` Container Health Check
Once your containers are running, execute the automated `curl` health check test script:
```bash
bash tests/e2e_healthcheck.sh
```

---

## 📄 Documentation & Roadmap

For detailed step-by-step progress logs and architecture designs, refer to:
- [Implementation Plan](documents/implementation_plan.md)
- [Task Tracker](documents/tasks.md)
- [Milestone Progress Log](documents/progress.md)
